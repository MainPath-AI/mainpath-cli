package screenshot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func variantPageName(variant, locale string) string {
	v := strings.TrimSpace(variant)
	if v == "" {
		v = "app"
	}
	return v + " / " + localeHyphen(locale)
}

func isWorkingFigmaKey(key string) bool {
	key = strings.TrimSpace(key)
	return key != "" && key != communityTemplateFileKey() && key != legacyGrayFigmaFileKey()
}

func ensureCommunityWorkingFile(opts Options) (*FigmaConfig, error) {
	cfg, err := readFigmaConfig(opts.Root)
	if err != nil {
		return nil, err
	}
	if opts.FigmaFile != "" {
		if opts.FigmaFile == communityTemplateFileKey() {
			return nil, fmt.Errorf("Community-Datei %s ist read-only — nicht überschreiben", communityTemplateFileKey())
		}
		cfg.FileKey = opts.FigmaFile
		cfg.FileURL = "https://www.figma.com/design/" + opts.FigmaFile
	}
	if opts.FigmaProjectID != "" {
		cfg.ProjectID = opts.FigmaProjectID
	}
	if isWorkingFigmaKey(cfg.FileKey) {
		if err := writeFigmaConfig(opts.Root, cfg); err != nil {
			return nil, err
		}
		return cfg, nil
	}
	cloned, err := cloneCommunityFile(opts)
	if err != nil {
		return nil, err
	}
	if err := writeFigmaConfig(opts.Root, cloned); err != nil {
		return nil, err
	}
	return cloned, nil
}

func cloneCommunityFile(opts Options) (*FigmaConfig, error) {
	if communityTemplateFileKey() == "" {
		return nil, fmt.Errorf("use --figma-file or set MAINPATH_FIGMA_COMMUNITY_FILE_KEY to copy a template")
	}
	client, err := newFigmaMCP()
	if err != nil {
		return nil, err
	}
	planKey, _ := resolveFigmaPlanKey(client, opts.FigmaProjectID)
	fileName := "Store Screenshots"
	if opts.Variant != "" {
		fileName = opts.Variant + " Store Screenshots"
	}
	for _, tool := range []string{"duplicate_file", "clone_file", "copy_file", "import_file"} {
		args := map[string]any{
			"fileKey":    communityTemplateFileKey(),
			"fileUrl":    communityTemplateURL(),
			"fileName":   fileName,
			"name":       fileName,
			"sourceFile": communityTemplateFileKey(),
		}
		if planKey != "" {
			args["planKey"] = planKey
		}
		if opts.FigmaProjectID != "" && !strings.Contains(opts.FigmaProjectID, "::") {
			args["projectId"] = opts.FigmaProjectID
		}
		result, callErr := client.callTool(tool, args)
		if callErr != nil {
			continue
		}
		text := mcpText(result)
		cfg := &FigmaConfig{
			FileKey:   extractFileKey(text + string(result)),
			FileURL:   extractFileURL(text + string(result)),
			ProjectID: opts.FigmaProjectID,
			Frames:    map[string]SlotFrame{},
		}
		if cfg.FileKey == "" && cfg.FileURL != "" {
			cfg.FileKey = fileKeyFromURL(cfg.FileURL)
		}
		if isWorkingFigmaKey(cfg.FileKey) {
			output.Info("Community-Template geklont via %s: %s", tool, cfg.FileKey)
			return cfg, nil
		}
	}
	if key, url, restErr := duplicateCommunityREST(fileName); restErr == nil && isWorkingFigmaKey(key) {
		output.Info("Community-Template geklont via REST")
		return &FigmaConfig{FileKey: key, FileURL: url, ProjectID: opts.FigmaProjectID, Frames: map[string]SlotFrame{}}, nil
	}
	return nil, fmt.Errorf("Community-Datei %s konnte nicht geklont werden (read-only)", communityTemplateFileKey())
}

func duplicateCommunityREST(name string) (fileKey, fileURL string, err error) {
	token := figmaAccessToken()
	if token == "" {
		return "", "", fmt.Errorf("kein Figma-Token")
	}
	body, _ := json.Marshal(map[string]string{"name": name, "title": name})
	endpoints := []string{
		"https://api.figma.com/v1/files/" + communityTemplateFileKey() + "/duplicate",
		"https://api.figma.com/v1/community_files/" + communityTemplateFileKey() + "/duplicate",
	}
	var last error
	for _, url := range endpoints {
		req, reqErr := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
		if reqErr != nil {
			last = reqErr
			continue
		}
		req.Header.Set("X-Figma-Token", token)
		req.Header.Set("Content-Type", "application/json")
		resp, doErr := http.DefaultClient.Do(req)
		if doErr != nil {
			last = doErr
			continue
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			last = fmt.Errorf("%s: %s", resp.Status, truncate(string(raw), 180))
			continue
		}
		key := extractFileKey(string(raw))
		u := extractFileURL(string(raw))
		if key == "" {
			var parsed struct {
				Key  string `json:"key"`
				File struct {
					Key string `json:"key"`
				} `json:"file"`
			}
			_ = json.Unmarshal(raw, &parsed)
			key = parsed.Key
			if key == "" {
				key = parsed.File.Key
			}
		}
		if !isWorkingFigmaKey(key) {
			last = fmt.Errorf("REST duplicate ohne fileKey")
			continue
		}
		if u == "" {
			u = "https://www.figma.com/design/" + key
		}
		return key, u, nil
	}
	if last == nil {
		last = fmt.Errorf("duplicate fehlgeschlagen")
	}
	return "", "", last
}

func fillCommunityPages(opts Options, cfg *FigmaConfig) error {
	client, err := newFigmaMCP()
	if err != nil {
		return err
	}
	theme := loadFrameTheme(opts)
	locales := localeDirs(opts)
	if len(locales) == 0 {
		locales = []string{"de-DE"}
	}
	titles := map[string]map[string]string{}
	for _, loc := range locales {
		titles[loc] = loadTitles(opts, loc)
		for k, v := range titles[loc] {
			titles[loc][k] = applyCityToTitle(v, theme.City, loc)
		}
	}
	script := communityPageScript(opts, theme, locales, titles)
	result, err := client.callTool("use_figma", map[string]any{
		"fileKey":     cfg.FileKey,
		"description": "Clone _template into variant/locale pages, recolor accent wave, set headlines; never edit _template",
		"code":        script,
	})
	if err != nil {
		return err
	}
	text := mcpText(result)
	parsed := parseFrameMapping(text)
	if len(parsed) == 0 {
		parsed = parseFrameMapping(string(result))
	}
	if len(parsed) > 0 {
		cfg.Frames = parsed
		_ = writeFigmaConfig(opts.Root, cfg)
	}
	if err := uploadCommunityScreenshots(opts, cfg, client); err != nil {
		return err
	}
	output.OK("Figma-Seiten aktualisiert (%s)", opts.Platform)
	return nil
}

func uploadCommunityScreenshots(opts Options, cfg *FigmaConfig, client *mcpClient) error {
	if len(cfg.Frames) == 0 {
		return fmt.Errorf("keine Screenshot-Slots in der geklonten Figma-Datei — _template nicht verändert")
	}
	src := GoldensScreenshotsDir(opts)
	locales := localeDirs(opts)
	if len(locales) == 0 {
		locales = []string{"de-DE"}
	}
	uploaded := 0
	for _, loc := range locales {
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
				keys := []string{
					frameKey(opts.Platform, slot, kind),
					opts.Variant + "/" + localeHyphen(loc) + "/" + string(slot) + "/" + string(kind),
					variantPageName(opts.Variant, loc) + "/" + string(slot) + "/" + string(kind),
				}
				var node SlotFrame
				found := false
				for _, key := range keys {
					if n, ok := cfg.Frames[key]; ok {
						node = n
						found = true
						break
					}
				}
				if !found {
					continue
				}
				nodeID := node.ScreenshotID
				if nodeID == "" {
					nodeID = node.FrameID
				}
				if err := uploadAssetToNode(client, cfg.FileKey, nodeID, img); err != nil {
					return fmt.Errorf("%s: %w", keys[0], err)
				}
				uploaded++
			}
		}
		if uploaded > 0 {
			break
		}
	}
	if uploaded == 0 {
		return fmt.Errorf("keine passenden Device-Slots für --platform %s", opts.Platform)
	}
	return nil
}

func communityPageScript(opts Options, theme frameTheme, locales []string, titles map[string]map[string]string) string {
	headlines := map[string][]string{}
	for _, loc := range locales {
		t := titles[loc]
		headlines[loc] = []string{
			applyCityToTitle(firstNonEmpty(t["01_map"], humanizeShot("01_map")), theme.City, loc),
			applyCityToTitle(firstNonEmpty(t["02_list"], humanizeShot("02_list")), theme.City, loc),
			applyCityToTitle(firstNonEmpty(t["03_settings"], humanizeShot("03_settings")), theme.City, loc),
		}
	}
	rawHead, _ := json.Marshal(headlines)
	pages, _ := json.Marshal(func() []string {
		var out []string
		for _, loc := range locales {
			out = append(out, variantPageName(opts.Variant, loc))
		}
		return out
	}())
	ar, ag, ab := float64(theme.Accent.R)/255, float64(theme.Accent.G)/255, float64(theme.Accent.B)/255
	dr, dg, db := float64(theme.Dark.R)/255, float64(theme.Dark.G)/255, float64(theme.Dark.B)/255
	return fmt.Sprintf(`
const accent = { r: %f, g: %f, b: %f };
const dark = { r: %f, g: %f, b: %f };
const platform = %q;
const pageNames = %s;
const headlines = %s;
const mapping = {};

function isTemplatePage(p) {
  const n = (p.name || "").toLowerCase();
  return n === "_template" || n === "template" || n.includes("template");
}
function isLime(c) {
  return c && c.g > 0.45 && c.g > c.r + 0.08 && c.g > c.b;
}
function isDarkGreen(c) {
  return c && c.g > c.r && c.g > c.b && c.r < 0.25 && c.g < 0.35 && (c.r + c.g + c.b) < 0.55;
}
function recolorNode(node) {
  if (node.fills && Array.isArray(node.fills)) {
    node.fills = node.fills.map((f) => {
      if (f.type === "SOLID" && isLime(f.color)) return Object.assign({}, f, { color: accent });
      if (f.type === "SOLID" && isDarkGreen(f.color)) return Object.assign({}, f, { color: dark });
      return f;
    });
  }
  if (node.strokes && Array.isArray(node.strokes)) {
    node.strokes = node.strokes.map((f) => {
      if (f.type === "SOLID" && (isLime(f.color) || isDarkGreen(f.color))) {
        return Object.assign({}, f, { color: isLime(f.color) ? accent : dark });
      }
      return f;
    });
  }
  if (node.characters && isDarkGreen((node.fills && node.fills[0] && node.fills[0].color) || null)) {
    try { node.fills = [{ type: "SOLID", color: dark }]; } catch (e) {}
  }
  if (node.children) for (const c of node.children) recolorNode(c);
}
function hideOtherPlatform(node) {
  const n = (node.name || "").toLowerCase();
  const tablet = n.includes("ipad") || n.includes("tablet") || (node.width && node.height && node.width / node.height > 0.62 && node.width > 1400);
  if (platform === "android" && tablet) node.visible = false;
  if (platform === "ios" && (n.includes("android") || n.includes("pixel") || n.includes("play store"))) node.visible = false;
  if (node.children) for (const c of node.children) hideOtherPlatform(c);
}
function setHeadlines(node, texts, idx) {
  if (node.type === "TEXT" && texts && texts.length) {
    const ph = /catchy|headline|feature description|highlight your feature|your /i;
    if (ph.test(node.characters || "") || (node.fontSize && node.fontSize >= 28 && (node.characters || "").length < 80)) {
      const t = texts[Math.min(idx.i, texts.length - 1)];
      try {
        node.characters = t;
        idx.i = Math.min(idx.i + 1, texts.length - 1);
      } catch (e) {}
    }
  }
  if (node.children) {
    for (const c of node.children) setHeadlines(c, texts, idx);
  }
}
function collectSlots(node, pageName) {
  if (node.name && /screenshot|screen|device.?shot/i.test(node.name)) {
    const key = pageName + "/" + node.name;
    mapping[key] = { frameId: node.parent ? node.parent.id : node.id, screenshotId: node.id };
  }
  if (node.children) for (const c of node.children) collectSlots(c, pageName);
}

let template = figma.root.children.find(isTemplatePage);
if (!template) template = figma.root.children[0];
if (!template) throw new Error("_template page missing");

for (const pageName of pageNames) {
  let page = figma.root.children.find((p) => p.name === pageName);
  if (!page) {
    page = figma.createPage();
    page.name = pageName;
    for (const child of template.children) {
      page.appendChild(child.clone());
    }
  }
  recolorNode(page);
  hideOtherPlatform(page);
  const loc = pageName.split(" / ").slice(1).join(" / ");
  const texts = headlines[loc] || headlines[Object.keys(headlines)[0]] || [];
  setHeadlines(page, texts, { i: 0 });
  collectSlots(page, pageName);
}
return mapping;
`, ar, ag, ab, dr, dg, db, string(opts.Platform), string(pages), string(rawHead))
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
