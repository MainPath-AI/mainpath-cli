package stackdetect

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

type Repo struct {
	Path      string `json:"path"`
	RelPath   string `json:"relPath"`
	Type      string `json:"type"`
	TechStack string `json:"techStack"`
	Name      string `json:"name"`
}

var skipScanNames = map[string]struct{}{
	".git": {}, "node_modules": {}, ".dart_tool": {}, ".next": {}, ".nuxt": {},
	".expo": {}, "dist": {}, "build": {}, "__pycache__": {}, ".gradle": {},
	"deriveddata": {}, "pods": {}, "vendor": {}, ".terraform": {}, "coverage": {},
	".idea": {}, ".vscode": {}, "xcuserdata": {}, "local-configuration": {},
	"gitops-configuration": {}, "k6-tests": {}, ".application-platform": {}, ".mainpath": {},
}

// Detect inspects root. If the directory itself is a supported stack, that
// single repo is returned. Otherwise immediate children (and apps/packages/
// services one level down) are scanned. Unsupported trees fail with the
// allowed stack list.
func Detect(root string) ([]Repo, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, UnsupportedError([]string{abs})
	}

	if repo, ok := detectDir(abs, abs); ok {
		return []Repo{repo}, nil
	}

	hits, unknown, err := scanChildren(abs, abs)
	if err != nil {
		return nil, err
	}
	if len(unknown) > 0 {
		return nil, UnsupportedError(unknown)
	}
	if len(hits) == 0 {
		return nil, UnsupportedError([]string{filepath.Base(abs)})
	}
	return hits, nil
}

// DetectOne classifies a single directory. It does not scan children.
func DetectOne(dir, root string) (Repo, bool) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return Repo{}, false
	}
	if root == "" {
		root = abs
	} else if r, err := filepath.Abs(root); err == nil {
		root = r
	}
	return detectDir(abs, root)
}

func scanChildren(dir, root string) ([]Repo, []string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	var hits []Repo
	var unknown []string
	for _, entry := range entries {
		if !entry.IsDir() || shouldSkipScan(entry.Name()) {
			continue
		}
		child := filepath.Join(dir, entry.Name())
		if repo, ok := detectDir(child, root); ok {
			hits = append(hits, repo)
			continue
		}
		switch strings.ToLower(entry.Name()) {
		case "apps", "packages", "services", "repos", "repositories":
			nested, nestedUnknown, err := scanChildren(child, root)
			if err != nil {
				return nil, nil, err
			}
			hits = append(hits, nested...)
			unknown = append(unknown, nestedUnknown...)
			continue
		}
		if looksLikeProject(child) {
			rel := relPath(root, child)
			unknown = append(unknown, rel)
		}
	}
	return hits, unknown, nil
}

func detectDir(dir, root string) (Repo, bool) {
	typ, stack, ok := classify(dir)
	if !ok {
		return Repo{}, false
	}
	rel := relPath(root, dir)
	name := displayName(dir, rel)
	return Repo{
		Path:      dir,
		RelPath:   rel,
		Type:      typ,
		TechStack: stack,
		Name:      name,
	}, true
}

func classify(dir string) (repoType, techStack string, ok bool) {
	pkg, hasPkg := readPackageJSON(dir)

	if hasPubspec(dir) {
		if pubspecHasFlutter(dir) {
			return TypeApp, "flutter", true
		}
		return TypePackage, "dart-package", true
	}
	if hasPkg && pkg.hasDep("expo") {
		return TypeApp, "react-native-expo", true
	}
	if fileExists(dir, "app.json") || fileExists(dir, "app.config.js") || fileExists(dir, "app.config.ts") {
		if looksLikeExpoConfig(dir) {
			return TypeApp, "react-native-expo", true
		}
	}
	if hasPkg && pkg.hasDep("next") {
		return TypeApp, "nextjs", true
	}
	if hasAnyFile(dir, "next.config.js", "next.config.mjs", "next.config.ts", "next.config.mts") {
		return TypeApp, "nextjs", true
	}
	if hasPkg && pkg.hasDep("@nestjs/core") {
		return TypeBackend, "nestjs", true
	}
	if fileExists(dir, "nest-cli.json") {
		return TypeBackend, "nestjs", true
	}
	if hasPkg && pkg.hasDep("astro") {
		return TypeHomepage, "astro", true
	}
	if hasAnyFile(dir, "astro.config.js", "astro.config.mjs", "astro.config.ts") {
		return TypeHomepage, "astro", true
	}
	if hasPkg && pkg.engine("vscode") != "" {
		return TypePackage, "vscode-plugin", true
	}
	if fileExists(dir, "artisan") && composerHas(dir, "laravel/framework") {
		return TypeBackend, "laravel", true
	}
	if isHugo(dir) {
		return TypeHomepage, "hugo", true
	}
	if isFastAPI(dir) {
		return TypeBackend, "fastapi", true
	}
	if fileExists(dir, ".native-macos") {
		return TypeApp, "native-macos", true
	}
	if fileExists(dir, ".native-windows") {
		return TypeApp, "native-windows", true
	}
	if isNativeIOS(dir) {
		return TypeApp, "native-ios", true
	}
	if isNativeAndroid(dir) {
		return TypeApp, "native-android", true
	}
	if isTerraformProvider(dir) {
		return TypePackage, "terraform-provider", true
	}
	if hasGlob(dir, "*.tf") {
		return TypePackage, "terraform-module", true
	}
	if fileExists(dir, "go.mod") {
		return TypePackage, "go", true
	}
	if isPyPI(dir) {
		return TypePackage, "pypi", true
	}
	if isKotlinPackage(dir) {
		return TypePackage, "kotlin", true
	}
	if hasAnyFile(dir, "Dockerfile", "dockerfile") {
		return TypePackage, "docker-image", true
	}
	if hasPkg && pkg.isNPMLibrary() && !pkg.hasWorkspaces() {
		return TypePackage, "npm", true
	}
	return "", "", false
}

func looksLikeProject(dir string) bool {
	if _, _, ok := classify(dir); ok {
		return true
	}
	return hasAnyFile(dir,
		"package.json", "pubspec.yaml", "go.mod", "composer.json",
		"pyproject.toml", "requirements.txt", "Pipfile", "setup.py",
		"Cargo.toml", "Gemfile", "Dockerfile", "settings.gradle",
		"settings.gradle.kts", "nest-cli.json", "hugo.toml", "hugo.yaml",
		"astro.config.mjs", "next.config.js",
	) || hasGlob(dir, "*.xcodeproj") || hasGlob(dir, "*.tf") || hasGlob(dir, "*.csproj") || hasGlob(dir, "*.sln")
}

func isHugo(dir string) bool {
	if hasAnyFile(dir, "hugo.toml", "hugo.yaml", "hugo.yml", "hugo.json") {
		return true
	}
	if hasAnyFile(dir, "config.toml", "config.yaml", "config.yml", "config.json") {
		return dirExists(dir, "content") || dirExists(dir, "layouts") || dirExists(dir, "themes")
	}
	return dirExists(dir, "config") && (dirExists(dir, "content") || dirExists(dir, "layouts"))
}

func isFastAPI(dir string) bool {
	if fileContainsAny(dir, "requirements.txt", "fastapi") {
		return true
	}
	if fileContainsAny(dir, "pyproject.toml", "fastapi") {
		return true
	}
	if fileContainsAny(dir, "Pipfile", "fastapi") {
		return true
	}
	for _, rel := range []string{"main.py", "app/main.py", "src/main.py"} {
		if fileContainsAny(dir, rel, "FastAPI", "from fastapi", "import fastapi") {
			return true
		}
	}
	return false
}

func isNativeIOS(dir string) bool {
	if fileExists(dir, ".native-ios") {
		return true
	}
	if hasGlob(dir, "*.xcodeproj") || hasGlob(dir, "*.xcworkspace") {
		return true
	}
	return false
}

func isNativeAndroid(dir string) bool {
	if fileExists(dir, ".native-android") {
		return true
	}
	if !hasAnyFile(dir, "settings.gradle", "settings.gradle.kts") {
		return false
	}
	return fileExists(dir, "app/src/main/AndroidManifest.xml") ||
		fileExists(dir, "AndroidManifest.xml")
}

func isTerraformProvider(dir string) bool {
	if fileContainsAny(dir, "go.mod", "terraform-provider") {
		return true
	}
	return hasGlob(dir, "terraform-provider-*")
}

func isPyPI(dir string) bool {
	if hasAnyFile(dir, "pyproject.toml", "setup.py", "setup.cfg") {
		return !isFastAPI(dir)
	}
	return false
}

func isKotlinPackage(dir string) bool {
	if isNativeAndroid(dir) {
		return false
	}
	return hasAnyFile(dir, "build.gradle.kts") && !hasAnyFile(dir, "settings.gradle", "settings.gradle.kts")
}

func hasPubspec(dir string) bool {
	return fileExists(dir, "pubspec.yaml") || fileExists(dir, "pubspec.yml")
}

func pubspecHasFlutter(dir string) bool {
	for _, name := range []string{"pubspec.yaml", "pubspec.yml"} {
		body, ok := readLimited(filepath.Join(dir, name))
		if !ok {
			continue
		}
		lower := strings.ToLower(body)
		if strings.Contains(lower, "\nflutter:") || strings.HasPrefix(lower, "flutter:") {
			return true
		}
		if strings.Contains(lower, "sdk: flutter") || strings.Contains(lower, "sdk:flutter") {
			return true
		}
	}
	return false
}

func looksLikeExpoConfig(dir string) bool {
	for _, name := range []string{"app.json", "app.config.json"} {
		body, ok := readLimited(filepath.Join(dir, name))
		if ok && strings.Contains(body, `"expo"`) {
			return true
		}
	}
	return fileExists(dir, "app.config.js") || fileExists(dir, "app.config.ts")
}

type packageJSON struct {
	Name             string            `json:"name"`
	Private          bool              `json:"private"`
	Main             string            `json:"main"`
	Exports          json.RawMessage   `json:"exports"`
	Dependencies     map[string]string `json:"dependencies"`
	DevDependencies  map[string]string `json:"devDependencies"`
	PeerDependencies map[string]string `json:"peerDependencies"`
	Engines          map[string]string `json:"engines"`
	Scripts          map[string]string `json:"scripts"`
	Workspaces       json.RawMessage   `json:"workspaces"`
}

func readPackageJSON(dir string) (packageJSON, bool) {
	body, ok := readLimited(filepath.Join(dir, "package.json"))
	if !ok {
		return packageJSON{}, false
	}
	var pkg packageJSON
	if err := json.Unmarshal([]byte(body), &pkg); err != nil {
		return packageJSON{}, false
	}
	return pkg, true
}

func (p packageJSON) hasDep(name string) bool {
	if p.Dependencies[name] != "" || p.DevDependencies[name] != "" || p.PeerDependencies[name] != "" {
		return true
	}
	return false
}

func (p packageJSON) engine(name string) string {
	return p.Engines[name]
}

func (p packageJSON) hasWorkspaces() bool {
	raw := strings.TrimSpace(string(p.Workspaces))
	return raw != "" && raw != "null" && raw != "[]" && raw != "{}"
}

func (p packageJSON) isNPMLibrary() bool {
	if p.hasWorkspaces() {
		return false
	}
	if p.hasDep("next") || p.hasDep("expo") || p.hasDep("astro") || p.hasDep("@nestjs/core") {
		return false
	}
	raw := strings.TrimSpace(string(p.Exports))
	return raw != "" && raw != "null" && raw != "{}"
}

func composerHas(dir, pkg string) bool {
	body, ok := readLimited(filepath.Join(dir, "composer.json"))
	if !ok {
		return false
	}
	return strings.Contains(body, pkg)
}

func displayName(dir, rel string) string {
	base := filepath.Base(dir)
	if rel != "" && rel != "." {
		base = filepath.Base(rel)
	}
	base = strings.TrimSpace(base)
	if base == "" || base == "." || base == string(filepath.Separator) {
		base = filepath.Base(dir)
	}
	name := humanize(base)
	if len(name) > 32 {
		name = strings.TrimSpace(name[:32])
	}
	if name == "" {
		return "Project"
	}
	return name
}

func humanize(slug string) string {
	slug = strings.ReplaceAll(slug, "_", " ")
	slug = strings.ReplaceAll(slug, "-", " ")
	parts := strings.Fields(slug)
	for i, part := range parts {
		runes := []rune(strings.ToLower(part))
		if len(runes) == 0 {
			continue
		}
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}
	return strings.Join(parts, " ")
}

func relPath(root, dir string) string {
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return filepath.Base(dir)
	}
	rel = filepath.ToSlash(rel)
	if rel == "." {
		return "."
	}
	return rel
}

func shouldSkipScan(name string) bool {
	if name == "." || name == ".." || strings.HasPrefix(name, ".") {
		return true
	}
	_, skip := skipScanNames[strings.ToLower(name)]
	return skip
}

func fileExists(dir, rel string) bool {
	info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel)))
	return err == nil && !info.IsDir()
}

func dirExists(dir, rel string) bool {
	info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel)))
	return err == nil && info.IsDir()
}

func hasAnyFile(dir string, names ...string) bool {
	for _, name := range names {
		if fileExists(dir, name) {
			return true
		}
	}
	return false
}

func hasGlob(dir, pattern string) bool {
	matches, err := filepath.Glob(filepath.Join(dir, pattern))
	return err == nil && len(matches) > 0
}

func fileContainsAny(dir, rel string, needles ...string) bool {
	body, ok := readLimited(filepath.Join(dir, filepath.FromSlash(rel)))
	if !ok {
		return false
	}
	lower := strings.ToLower(body)
	for _, needle := range needles {
		if strings.Contains(lower, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

const maxRead = 1 << 20

func readLimited(path string) (string, bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer f.Close()
	buf := make([]byte, maxRead)
	n, err := f.Read(buf)
	if n == 0 && err != nil {
		return "", false
	}
	return string(buf[:n]), true
}
