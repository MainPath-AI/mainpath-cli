package secrets

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var gitopsSecretKeyPattern = regexp.MustCompile(`(?i)^(.*password.*|.*secret.*|.*_token|.*_private_key|jwt_secret|image_registry_password)$`)

type extractedSecret struct {
	path  []string
	value string
	tag   string
}

// FixPlaintextSecretsFile rebuilds SOPS encryption when a file already contains a sops
// metadata block but some secret fields were left as plaintext (e.g. after Terraform patch).
func FixPlaintextSecretsFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return fmt.Errorf("parse %s: %w", filepath.Base(path), err)
	}
	if len(root.Content) == 0 {
		return fmt.Errorf("empty yaml in %s", filepath.Base(path))
	}

	sopsMeta := cloneSopsMetadataNode(root.Content[0])
	var extracted []extractedSecret
	removeAllSecretFields(root.Content[0], nil, &extracted)
	if len(extracted) == 0 {
		if sopsMeta != nil {
			return RepairSopsFile(path)
		}
		return EncryptInPlace(path)
	}

	gitopsRoot, err := FindGitopsSopsRoot(path)
	if err != nil {
		return err
	}
	for index, field := range extracted {
		for _, part := range field.path {
			if strings.HasPrefix(part, "[") {
				return fmt.Errorf("sequence secret repair requires a full-document decrypt")
			}
		}
		if field.tag != "" && field.tag != "!!str" {
			return fmt.Errorf("non-string secret repair requires an explicit typed edit")
		}
		if !strings.HasPrefix(field.value, "ENC[") {
			continue
		}
		plain, err := decryptENCValue(gitopsRoot, field.path, field.value, sopsMeta)
		if err != nil {
			return fmt.Errorf("decrypt %s: %w", strings.Join(field.path, "."), err)
		}
		extracted[index].value = plain
	}

	stripSopsMetadata(root.Content[0])
	mergePlaintextSecrets(root.Content[0], extracted)

	final, err := yaml.Marshal(&root)
	if err != nil {
		return fmt.Errorf("marshal plain %s: %w", filepath.Base(path), err)
	}
	return encryptSopsReplacement(path, final)
}

func removeAllSecretFields(node *yaml.Node, path []string, extracted *[]extractedSecret) {
	if node == nil {
		return
	}
	switch node.Kind {
	case yaml.DocumentNode:
		for _, child := range node.Content {
			removeAllSecretFields(child, path, extracted)
		}
	case yaml.MappingNode:
		filtered := make([]*yaml.Node, 0, len(node.Content))
		for i := 0; i+1 < len(node.Content); i += 2 {
			keyNode := node.Content[i]
			valNode := node.Content[i+1]
			keyPath := append(path, keyNode.Value)
			if valNode.Kind == yaml.ScalarNode && gitopsSecretKeyPattern.MatchString(keyNode.Value) {
				*extracted = append(*extracted, extractedSecret{path: append([]string(nil), keyPath...), value: valNode.Value, tag: valNode.Tag})
				continue
			}
			removeAllSecretFields(valNode, keyPath, extracted)
			filtered = append(filtered, keyNode, valNode)
		}
		node.Content = filtered
	case yaml.SequenceNode:
		for idx, child := range node.Content {
			childPath := append(path, fmt.Sprintf("[%d]", idx))
			removeAllSecretFields(child, childPath, extracted)
		}
	}
}

func cloneSopsMetadataNode(root *yaml.Node) *yaml.Node {
	if root == nil || root.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value != "sops" {
			continue
		}
		var cloned yaml.Node
		raw, err := yaml.Marshal(root.Content[i+1])
		if err != nil {
			return nil
		}
		if err := yaml.Unmarshal(raw, &cloned); err != nil {
			return nil
		}
		return &cloned
	}
	return nil
}

func decryptENCValue(gitopsRoot string, parts []string, encValue string, sopsMeta *yaml.Node) (string, error) {
	if sopsMeta == nil {
		return "", fmt.Errorf("missing sops metadata")
	}
	workDir, err := os.MkdirTemp(gitopsRoot, ".ap-sops-decrypt-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(workDir)

	var sopsData any
	rawMeta, err := yaml.Marshal(sopsMeta)
	if err != nil {
		return "", err
	}
	if err := yaml.Unmarshal(rawMeta, &sopsData); err != nil {
		return "", err
	}
	// SOPS selects encrypted values by key and authenticates their full YAML
	// path as AES-GCM AAD. Renaming ciphertext to ap_sops_probe either skips
	// decryption under encrypted_regex or invalidates its authentication tag.
	probeDoc := map[string]any{"sops": sopsData}
	parent := probeDoc
	for _, part := range parts[:len(parts)-1] {
		if strings.HasPrefix(part, "[") {
			return "", fmt.Errorf("sequence secret repair requires a full-document decrypt")
		}
		child := map[string]any{}
		parent[part] = child
		parent = child
	}
	parent[parts[len(parts)-1]] = encValue
	out, err := yaml.Marshal(probeDoc)
	if err != nil {
		return "", err
	}
	plainPath := filepath.Join(workDir, "probe.yaml")
	if err := os.WriteFile(plainPath, out, 0o600); err != nil {
		return "", err
	}

	decrypted, err := runSopsOutput(plainPath, "--decrypt", "--ignore-mac")
	if err != nil {
		return "", err
	}
	var probe map[string]any
	if err := yaml.Unmarshal(decrypted, &probe); err != nil {
		return "", err
	}
	current := any(probe)
	for _, part := range parts {
		mapping, ok := current.(map[string]any)
		if !ok {
			return "", fmt.Errorf("secret path missing after decrypt")
		}
		current = mapping[part]
	}
	value, ok := current.(string)
	if !ok || strings.HasPrefix(value, "ENC[") {
		return "", fmt.Errorf("secret was not decrypted; refusing to encrypt ciphertext again")
	}
	return value, nil
}

func mergePlaintextSecrets(root *yaml.Node, extracted []extractedSecret) {
	for _, field := range extracted {
		setYAMLPath(root, field.path, field.value)
	}
}

func setYAMLPath(root *yaml.Node, parts []string, value string) {
	if root == nil || len(parts) == 0 {
		return
	}
	node := root
	if node.Kind == yaml.DocumentNode {
		if len(node.Content) == 0 {
			return
		}
		node = node.Content[0]
	}
	for _, part := range parts[:len(parts)-1] {
		node = ensureMappingChild(node, part)
		if node == nil {
			return
		}
	}
	setMappingValue(node, parts[len(parts)-1], value)
}

func ensureMappingChild(node *yaml.Node, key string) *yaml.Node {
	if node == nil {
		return nil
	}
	if node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	child := &yaml.Node{Kind: yaml.MappingNode}
	node.Content = append(node.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: key},
		child,
	)
	return child
}

func setMappingValue(node *yaml.Node, key, value string) {
	if node == nil || node.Kind != yaml.MappingNode {
		return
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			node.Content[i+1].Kind = yaml.ScalarNode
			node.Content[i+1].Value = value
			return
		}
	}
	node.Content = append(node.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Value: value},
	)
}

func stripSopsMetadata(node *yaml.Node) {
	if node == nil || node.Kind != yaml.MappingNode {
		return
	}
	filtered := make([]*yaml.Node, 0, len(node.Content))
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == "sops" {
			continue
		}
		filtered = append(filtered, node.Content[i], node.Content[i+1])
	}
	node.Content = filtered
}
