package screenshot

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

type FigmaConfig struct {
	FileKey   string               `json:"fileKey"`
	FileURL   string               `json:"fileUrl,omitempty"`
	ProjectID string               `json:"projectId,omitempty"`
	Frames    map[string]SlotFrame `json:"frames"`
}

type SlotFrame struct {
	FrameID      string `json:"frameId"`
	ScreenshotID string `json:"screenshotId"`
}

func communityTemplateFileKey() string {
	return strings.TrimSpace(os.Getenv("MAINPATH_FIGMA_COMMUNITY_FILE_KEY"))
}

func communityTemplateURL() string {
	if url := strings.TrimSpace(os.Getenv("MAINPATH_FIGMA_COMMUNITY_URL")); url != "" {
		return url
	}
	return "https://www.figma.com/design/" + communityTemplateFileKey()
}

func legacyGrayFigmaFileKey() string {
	return strings.TrimSpace(os.Getenv("MAINPATH_FIGMA_LEGACY_FILE_KEY"))
}

func FrameFigma(opts Options) error {
	if err := opts.Validate(); err != nil {
		return err
	}
	localCount, err := FrameFigmaLocal(opts)
	if err != nil {
		return err
	}
	if localCount == 0 {
		return fmt.Errorf("keine lokalen Figma-Frames erzeugt")
	}
	output.OK("Lokale Figma-Frames: %d Dateien", localCount)

	cfg, err := ensureCommunityWorkingFile(opts)
	if err != nil {
		output.Warn("Community-Template nicht geklont: %v — Compositor-Export bleibt maßgeblich", err)
		return nil
	}
	if err := fillCommunityPages(opts, cfg); err != nil {
		return fmt.Errorf("Figma-Template befüllen: %w", err)
	}
	output.OK("Figma-Datei: %s", cfg.FileURL)
	return nil
}

func CheckFigma(opts Options) error {
	if err := opts.Validate(); err != nil {
		return err
	}
	cfg, err := readFigmaConfig(opts.Root)
	if err != nil {
		return err
	}
	if cfg.FileKey == "" || cfg.FileKey == communityTemplateFileKey() || cfg.FileKey == legacyGrayFigmaFileKey() {
		return fmt.Errorf("kein geklontes Community-Template in %s (Community-Datei ist read-only)", FigmaConfigPath(opts.Root))
	}
	client, err := newFigmaMCP()
	if err != nil {
		return err
	}
	meta, err := client.callTool("get_metadata", map[string]any{"fileKey": cfg.FileKey})
	if err != nil {
		return err
	}
	text := mcpText(meta)
	if !strings.Contains(strings.ToLower(text), "_template") && !strings.Contains(strings.ToLower(text), "template") {
		return fmt.Errorf("Figma-Datei %s hat keine _template-Seite", cfg.FileKey)
	}
	locales := localeDirs(opts)
	if len(locales) == 0 {
		locales = []string{"de-DE"}
	}
	var missing []string
	for _, loc := range locales {
		name := variantPageName(opts.Variant, loc)
		if !strings.Contains(text, name) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("Figma-Seiten fehlen: %s", strings.Join(missing, ", "))
	}
	output.OK("Figma-Check: %s (%s)", cfg.FileURL, strings.Join(locales, ", "))
	return nil
}

func loadOrInitFigmaConfig(opts Options) (*FigmaConfig, error) {
	cfg, err := readFigmaConfig(opts.Root)
	if err != nil {
		return nil, err
	}
	if opts.FigmaFile != "" {
		cfg.FileKey = opts.FigmaFile
	}
	if opts.FigmaProjectID != "" {
		cfg.ProjectID = opts.FigmaProjectID
	}
	if cfg.FileKey == "" && opts.FigmaFile == "" {
		created, err := createToiletFigmaFile(opts)
		if created != nil && created.FileKey != "" {
			cfg = created
		}
		if err != nil {
			_ = writeFigmaConfig(opts.Root, cfg)
			return cfg, err
		}
	} else if len(cfg.Frames) == 0 {
		if err := ensureFigmaFrames(cfg); err != nil {
			return nil, err
		}
	}
	if err := writeFigmaConfig(opts.Root, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func readFigmaConfig(root string) (*FigmaConfig, error) {
	path := FigmaConfigPath(root)
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &FigmaConfig{Frames: map[string]SlotFrame{}}, nil
		}
		return nil, err
	}
	var cfg FigmaConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	if cfg.Frames == nil {
		cfg.Frames = map[string]SlotFrame{}
	}
	if cfg.FileKey == "" && cfg.FileURL != "" {
		cfg.FileKey = fileKeyFromURL(cfg.FileURL)
	}
	return &cfg, nil
}

func writeFigmaConfig(root string, cfg *FigmaConfig) error {
	if err := writeFigmaConfigFile(filepath.Join(root, figmaConfigRel), cfg); err != nil {
		return err
	}
	for _, sib := range siblingAppRoots(root) {
		_ = writeFigmaConfigFile(filepath.Join(sib, figmaConfigRel), cfg)
	}
	return nil
}

func writeFigmaConfigFile(path string, cfg *FigmaConfig) error {
	if cfg.FileURL == "" && cfg.FileKey != "" {
		cfg.FileURL = "https://www.figma.com/design/" + cfg.FileKey
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

func siblingAppRoots(root string) []string {
	parent := filepath.Dir(root)
	var out []string
	for _, name := range []string{"ios", "android"} {
		p := filepath.Join(parent, name)
		if p == root {
			continue
		}
		if _, err := os.Stat(filepath.Join(p, "test", "goldens")); err == nil {
			out = append(out, p)
		}
	}
	return out
}

func fileKeyFromURL(u string) string {
	re := regexp.MustCompile(`/(?:design|file|board)/([A-Za-z0-9]+)`)
	m := re.FindStringSubmatch(u)
	if len(m) == 2 {
		return m[1]
	}
	return ""
}

func frameKey(plat Platform, slot DeviceSlot, kind ShotKind) string {
	return string(plat) + "/" + string(slot) + "/" + string(kind)
}

func resolveFigmaPlanKey(client *mcpClient, explicit string) (string, error) {
	if strings.Contains(explicit, "::") {
		return explicit, nil
	}
	result, err := client.callTool("whoami", map[string]any{})
	if err != nil {
		return "", fmt.Errorf("figma whoami: %w", err)
	}
	text := mcpText(result)
	key := parseFigmaPlanKey(text)
	if key == "" {
		return "", fmt.Errorf("kein Figma-Plan in whoami: %s", truncate(text, 300))
	}
	output.Info("Figma-Plan: %s", key)
	return key, nil
}

func parseFigmaPlanKey(raw string) string {
	var payload struct {
		Plans []struct {
			Key string `json:"key"`
		} `json:"plans"`
	}
	if err := json.Unmarshal([]byte(extractJSONObject(raw)), &payload); err == nil {
		for _, p := range payload.Plans {
			if strings.Contains(p.Key, "::") {
				return p.Key
			}
		}
	}
	re := regexp.MustCompile(`(?:team|organization)::\d+`)
	return re.FindString(raw)
}

func createToiletFigmaFile(opts Options) (*FigmaConfig, error) {
	client, err := newFigmaMCP()
	if err != nil {
		return nil, err
	}
	planKey, err := resolveFigmaPlanKey(client, opts.FigmaProjectID)
	if err != nil {
		return nil, err
	}
	args := map[string]any{
		"fileName":   "Toiletten Apps Store Screenshots",
		"name":       "Toiletten Apps Store Screenshots",
		"planKey":    planKey,
		"editorType": "design",
	}
	if opts.FigmaProjectID != "" && !strings.Contains(opts.FigmaProjectID, "::") {
		args["projectId"] = opts.FigmaProjectID
	}
	result, err := client.callTool("create_new_file", args)
	if err != nil {
		return nil, err
	}
	text := mcpText(result)
	output.Info("Figma create_new_file: %s", truncate(text, 300))
	cfg := &FigmaConfig{
		FileKey:   extractFileKey(text + string(result)),
		FileURL:   extractFileURL(text + string(result)),
		ProjectID: opts.FigmaProjectID,
		Frames:    map[string]SlotFrame{},
	}
	if cfg.FileKey == "" && cfg.FileURL != "" {
		cfg.FileKey = fileKeyFromURL(cfg.FileURL)
	}
	if cfg.FileURL == "" && cfg.FileKey != "" {
		cfg.FileURL = "https://www.figma.com/design/" + cfg.FileKey + "/Toiletten-Apps-Store-Screenshots"
	}
	if cfg.FileKey == "" {
		return nil, fmt.Errorf("create_new_file lieferte keinen fileKey: %s", truncate(text, 400))
	}
	if err := writeFigmaConfig(opts.Root, cfg); err != nil {
		output.Warn("Figma-Config schreiben: %v", err)
	}
	if err := ensureFigmaFrames(cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func extractFileURL(s string) string {
	re := regexp.MustCompile(`https://(?:www\.)?figma\.com/(?:design|file)/[A-Za-z0-9]+[^\s"']*`)
	return re.FindString(s)
}

func extractFileKey(s string) string {
	if u := extractFileURL(s); u != "" {
		return fileKeyFromURL(u)
	}
	re := regexp.MustCompile(`"file(?:Key|_key)"\s*:\s*"([A-Za-z0-9]+)"`)
	m := re.FindStringSubmatch(s)
	if len(m) == 2 {
		return m[1]
	}
	return ""
}

func ensureFigmaFrames(cfg *FigmaConfig) error {
	return fmt.Errorf("graue Placeholder-Frames sind deaktiviert — Community-Template %s klonen", communityTemplateFileKey())
}

func toiletFrameScript() string {
	return `throw new Error("gray placeholder frames are disabled");`
}

func parseFrameMapping(raw string) map[string]SlotFrame {
	out := map[string]SlotFrame{}
	// JSON object of name -> {frameId,screenshotId}
	var asMap map[string]map[string]string
	if err := json.Unmarshal([]byte(extractJSONObject(raw)), &asMap); err == nil {
		for name, ids := range asMap {
			if ids["frameId"] != "" || ids["screenshotId"] != "" {
				out[name] = SlotFrame{FrameID: ids["frameId"], ScreenshotID: ids["screenshotId"]}
			}
		}
	}
	// XML/metadata style name="ios/iphone-69/01_map" id="1:23"
	nameRe := regexp.MustCompile(`name="((?:ios|android)/[a-z0-9-]+/0[123]_[a-z]+)"[^>]*id="([^"]+)"`)
	for _, m := range nameRe.FindAllStringSubmatch(raw, -1) {
		if _, ok := out[m[1]]; !ok {
			out[m[1]] = SlotFrame{FrameID: m[2]}
		}
	}
	idNameRe := regexp.MustCompile(`id="([^"]+)"[^>]*name="((?:ios|android)/[a-z0-9-]+/0[123]_[a-z]+)"`)
	for _, m := range idNameRe.FindAllStringSubmatch(raw, -1) {
		if _, ok := out[m[2]]; !ok {
			out[m[2]] = SlotFrame{FrameID: m[1]}
		}
	}
	return out
}

func extractJSONObject(s string) string {
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}

func syncScreenshotsToFigma(opts Options, cfg *FigmaConfig) error {
	client, err := newFigmaMCP()
	if err != nil {
		return err
	}
	locales := localeDirs(opts)
	prefer := "de-DE"
	src := GoldensScreenshotsDir(opts)
	uploaded := 0
	for _, loc := range []string{prefer, "en-US"} {
		for _, locDir := range []string{
			filepath.Join(src, localeHyphen(loc)),
			filepath.Join(src, localeUnderscore(loc)),
		} {
			imgs, _ := listImages(locDir)
			for _, img := range imgs {
				if strings.Contains(strings.ToLower(filepath.Base(img)), "framed") || strings.Contains(strings.ToLower(filepath.Base(img)), "_figma") {
					continue
				}
				slot, kind, ok := classifyScreenshot(img)
				if !ok {
					continue
				}
				key := frameKey(opts.Platform, slot, kind)
				node, ok := cfg.Frames[key]
				if !ok {
					continue
				}
				nodeID := node.ScreenshotID
				if nodeID == "" {
					nodeID = node.FrameID
				}
				if err := uploadAssetToNode(client, cfg.FileKey, nodeID, img); err != nil {
					return fmt.Errorf("%s: %w", key, err)
				}
				uploaded++
			}
		}
		if uploaded > 0 {
			break
		}
		_ = locales
	}
	if uploaded == 0 {
		return fmt.Errorf("keine passenden Frames für %s-Screenshots in der Figma-Datei", opts.Platform)
	}
	output.OK("Figma-Upload: %d Screenshots", uploaded)
	return nil
}

func uploadAssetToNode(client *mcpClient, fileKey, nodeID, pngPath string) error {
	result, err := client.callTool("upload_assets", map[string]any{
		"fileKey":   fileKey,
		"nodeId":    nodeID,
		"count":     1,
		"scaleMode": "FILL",
	})
	if err != nil {
		return err
	}
	text := mcpText(result) + string(result)
	submit := extractSubmitURL(text)
	if submit == "" {
		return fmt.Errorf("upload_assets ohne submitUrl: %s", truncate(text, 300))
	}
	data, err := os.ReadFile(pngPath)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, submit, strings.NewReader(string(data)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "image/png")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("asset POST %s", resp.Status)
	}
	return nil
}

func extractSubmitURL(s string) string {
	re := regexp.MustCompile(`https://[^\s"']+`)
	for _, u := range re.FindAllString(s, -1) {
		if strings.Contains(u, "upload") || strings.Contains(u, "figma") {
			return strings.TrimRight(u, ".,)")
		}
	}
	return ""
}

func exportFigmaFrames(opts Options, cfg *FigmaConfig) error {
	client, err := newFigmaMCP()
	if err != nil {
		return err
	}
	locales := localeDirs(opts)
	if len(locales) == 0 {
		locales = []string{"de-DE"}
	}
	exported := 0
	for key, node := range cfg.Frames {
		if !strings.HasPrefix(key, string(opts.Platform)+"/") {
			continue
		}
		id := node.FrameID
		if id == "" {
			id = node.ScreenshotID
		}
		result, err := client.callTool("download_assets", map[string]any{
			"fileKey":       cfg.FileKey,
			"nodeId":        id,
			"defaultFormat": "png",
			"defaultScale":  1,
		})
		if err != nil {
			return err
		}
		url := extractSubmitURL(mcpText(result) + string(result))
		if url == "" {
			continue
		}
		png, err := http.Get(url)
		if err != nil {
			return err
		}
		body, err := io.ReadAll(png.Body)
		png.Body.Close()
		if err != nil {
			return err
		}
		parts := strings.Split(key, "/")
		name := strings.ReplaceAll(key, "/", "-") + ".png"
		if len(parts) == 3 {
			name = parts[1] + "-" + parts[2] + "_figma.png"
		}
		for _, loc := range locales {
			dest := filepath.Join(framedFigmaDir(opts.Root, opts.Platform, opts.Variant, loc), name)
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(dest, body, 0o644); err != nil {
				return err
			}
			exported++
		}
	}
	if exported == 0 {
		return fmt.Errorf("kein Figma-Export")
	}
	output.OK("Figma-Export: %d Dateien", exported)
	return nil
}
