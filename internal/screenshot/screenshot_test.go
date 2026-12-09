package screenshot

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

func TestParsePlatform(t *testing.T) {
	p, err := ParsePlatform("iOS")
	if err != nil || p != PlatformIOS {
		t.Fatalf("ios: %v %q", err, p)
	}
	p, err = ParsePlatform("ANDROID")
	if err != nil || p != PlatformAndroid {
		t.Fatalf("android: %v %q", err, p)
	}
	if _, err := ParsePlatform(""); err == nil {
		t.Fatal("empty platform should fail")
	}
	if _, err := ParsePlatform("web"); err == nil {
		t.Fatal("web should fail")
	}
}

func TestValidateWhitelabelRequiresVariant(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, ".application-platform", "variants", "berlin"))
	mustMkdir(t, filepath.Join(root, "ios"))
	opts := Options{Root: root, Platform: PlatformIOS}
	if err := opts.Validate(); err == nil {
		t.Fatal("expected --variant required")
	}
	opts.Variant = "berlin"
	if err := opts.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestValidateStaticRejectsVariant(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, filepath.Join(root, "ios"))
	opts := Options{Root: root, Platform: PlatformIOS, Variant: "berlin"}
	if err := opts.Validate(); err == nil {
		t.Fatal("expected --variant rejected for static apps")
	}
	opts.Variant = ""
	if err := opts.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestClassifyScreenshot(t *testing.T) {
	slot, kind, ok := classifyScreenshot("iPhone 17 Pro Max-01_map.png")
	if !ok || slot != SlotIPhone69 || kind != ShotMap {
		t.Fatalf("got %s %s %v", slot, kind, ok)
	}
	slot, kind, ok = classifyScreenshot("iPad Pro 13-inch (M5)-02_list.png")
	if !ok || slot != SlotIPad13 || kind != ShotList {
		t.Fatalf("got %s %s %v", slot, kind, ok)
	}
	slot, kind, ok = classifyScreenshot("sdk_gphone64_arm64-03_settings.png")
	if !ok || slot != SlotAndroidPhone || kind != ShotSettings {
		t.Fatalf("got %s %s %v", slot, kind, ok)
	}
	slot, kind, ok = classifyScreenshot("google_pixel_5-01_map.png")
	if !ok || slot != SlotAndroidPhone || kind != ShotMap {
		t.Fatalf("got %s %s %v", slot, kind, ok)
	}
	slot, kind, ok = classifyScreenshot("Nexus_7-02_list.png")
	if !ok || slot != SlotAndroidTablet7 || kind != ShotList {
		t.Fatalf("got %s %s %v", slot, kind, ok)
	}
	slot, kind, ok = classifyScreenshot("google_pixel_slate-03_settings.png")
	if !ok || slot != SlotAndroidTablet10 || kind != ShotSettings {
		t.Fatalf("got %s %s %v", slot, kind, ok)
	}
}

func TestCityMapCenterUsesVariant(t *testing.T) {
	root := t.TempDir()
	vdir := filepath.Join(root, ".application-platform", "variants", "paris")
	mustMkdir(t, vdir)
	raw := []byte(`{"properties":{"accent_color":"#002395","city_name":"Paris","map_center_lat":48.8566,"map_center_lng":2.3522},"system_properties":{"id":"paris","name":"Toilettes Paris"}}`)
	if err := os.WriteFile(filepath.Join(vdir, "variant.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	lat, lng := cityMapCenter(Options{Root: root, Variant: "paris"})
	if lat < 48.8 || lat > 48.9 || lng < 2.3 || lng > 2.4 {
		t.Fatalf("paris geo %v %v", lat, lng)
	}
}

func TestLooksLikeLocale(t *testing.T) {
	if !looksLikeLocale("de-DE") || !looksLikeLocale("en_US") {
		t.Fatal("expected real locales")
	}
	if looksLikeLocale("fastlane") || looksLikeLocale("fonts") || looksLikeLocale("de") {
		t.Fatal("rejected non-locales")
	}
}

func TestFrameitSize(t *testing.T) {
	w, h := frameitSize(SlotAndroidPhone)
	if w != 1080 || h != 2340 {
		t.Fatalf("%d %d", w, h)
	}
	w, h = frameitSize(SlotIPad13)
	if w != 2048 || h != 2732 {
		t.Fatalf("%d %d", w, h)
	}
	w, h = frameitSize(SlotAndroidTablet7)
	if w != 1200 || h != 1920 {
		t.Fatalf("%d %d", w, h)
	}
	w, h = frameitSize(SlotAndroidTablet10)
	if w != 1600 || h != 2560 {
		t.Fatalf("%d %d", w, h)
	}
}

func TestParseTitleStrings(t *testing.T) {
	got := parseTitleStrings(`"01_map" = "Hello";` + "\n" + `"02_list" = "List";`)
	if got["01_map"] != "Hello" || got["02_list"] != "List" {
		t.Fatalf("%v", got)
	}
}

func TestApplyCityToTitle(t *testing.T) {
	got := applyCityToTitle("Finde öffentliche Toiletten in deiner Nähe", "Berlin", "de-DE")
	if got != "Finde öffentliche Toiletten in Berlin" {
		t.Fatalf("%s", got)
	}
	got = applyCityToTitle("Find public toilets nearby", "Berlin", "en-US")
	if got != "Find public toilets in Berlin" {
		t.Fatalf("%s", got)
	}
	got = applyCityToTitle("Finde öffentliche Toiletten in Berlin", "Berlin", "de-DE")
	if got != "Finde öffentliche Toiletten in Berlin" {
		t.Fatalf("already has city: %s", got)
	}
}

func TestParseHexColorAndCompanionDark(t *testing.T) {
	c, ok := parseHexColor("#F9A21B")
	if !ok || c.R != 0xF9 || c.G != 0xA2 || c.B != 0x1B {
		t.Fatalf("%v %v", c, ok)
	}
	d := companionDark(c)
	if d.R > 0x40 || d.G > 0x40 || d.B > 0x40 {
		t.Fatalf("dark too light: #%02X%02X%02X", d.R, d.G, d.B)
	}
}

func TestComposeFigmaFrameCreamWaveAndTilt(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "google_pixel_5-01_map.png")
	shot := image.NewRGBA(image.Rect(0, 0, 80, 160))
	for y := 0; y < 160; y++ {
		for x := 0; x < 80; x++ {
			shot.Set(x, y, image.NewUniform(color.RGBA{R: 0x40, G: 0x80, B: 0xC0, A: 0xFF}).At(0, 0))
		}
	}
	if err := savePNG(src, shot); err != nil {
		t.Fatal(err)
	}
	fontFile, err := loadTitleFontFile(dir)
	if err != nil {
		t.Skip(err)
	}
	theme := frameTheme{
		Accent: color.RGBA{R: 0xF9, G: 0xA2, B: 0x1B, A: 0xFF},
		Dark:   companionDark(color.RGBA{R: 0xF9, G: 0xA2, B: 0x1B, A: 0xFF}),
		Cream:  creamBackground,
		City:   "Berlin",
	}
	got, err := composeFigmaFrame(src, "Finde öffentliche Toiletten in Berlin", SlotAndroidPhone, ShotMap, fontFile, theme)
	if err != nil {
		t.Fatal(err)
	}
	b := got.Bounds()
	if b.Dx() != 1080 || b.Dy() != 2340 {
		t.Fatalf("%d %d", b.Dx(), b.Dy())
	}
	corner := color.RGBAModel.Convert(got.At(8, 8)).(color.RGBA)
	if !nearColor(corner, creamBackground, 20) {
		t.Fatalf("corner not cream: %#v", corner)
	}
	foundAccent := false
	midY := b.Dy() * 58 / 100
	for x := 0; x < b.Dx(); x += 8 {
		px := color.RGBAModel.Convert(got.At(x, midY)).(color.RGBA)
		if nearColor(px, theme.Accent, 40) {
			foundAccent = true
			break
		}
	}
	if !foundAccent {
		t.Fatal("expected accent wave")
	}
}

func TestAssembleDeviceClipsScreenshotToRoundedScreen(t *testing.T) {
	shot := image.NewRGBA(image.Rect(0, 0, 200, 400))
	red := color.RGBA{R: 0xE0, G: 0x20, B: 0x20, A: 0xFF}
	for y := 0; y < 400; y++ {
		for x := 0; x < 200; x++ {
			shot.SetRGBA(x, y, red)
		}
	}
	theme := frameTheme{Dark: color.RGBA{R: 0x18, G: 0x28, B: 0x14, A: 0xFF}}
	dev, err := assembleDevice(shot, SlotIPhone69, theme)
	if err != nil {
		t.Fatal(err)
	}
	b := dev.Bounds()
	if a := dev.RGBAAt(0, 0).A; a != 0 {
		t.Fatalf("outer corner should be transparent, alpha=%d", a)
	}
	if a := dev.RGBAAt(b.Max.X-1, 0).A; a != 0 {
		t.Fatalf("outer top-right should be transparent, alpha=%d", a)
	}
	mid := dev.RGBAAt(b.Dx()/2, b.Dy()/2)
	if !nearColor(mid, red, 12) {
		t.Fatalf("screen center should stay screenshot red, got %#v", mid)
	}
	// A pixel on the outer rounded-corner diagonal must be bezel (or empty),
	// never the rectangular screenshot punching through.
	inset := 6
	corner := dev.RGBAAt(inset, inset)
	if nearColor(corner, red, 40) {
		t.Fatalf("screenshot punched through the bezel corner: %#v", corner)
	}
}

func TestAssembleDeviceClipsIPadScreenshot(t *testing.T) {
	shot := image.NewRGBA(image.Rect(0, 0, 400, 534))
	red := color.RGBA{R: 0xE0, G: 0x20, B: 0x20, A: 0xFF}
	for y := 0; y < 534; y++ {
		for x := 0; x < 400; x++ {
			shot.SetRGBA(x, y, red)
		}
	}
	theme := frameTheme{Dark: color.RGBA{R: 0x1C, G: 0x1C, B: 0x1E, A: 0xFF}}
	dev, err := assembleDevice(shot, SlotIPad13, theme)
	if err != nil {
		t.Fatal(err)
	}
	if a := dev.RGBAAt(0, 0).A; a != 0 {
		t.Fatalf("outer corner should be transparent, alpha=%d", a)
	}
	bezel := deviceBezel(SlotIPad13, 400)
	inner := displayCornerRadius(SlotIPad13, 400, 534)
	// A pixel on the inner rounded-corner diagonal must be bezel, not the
	// rectangular screenshot punching through the display radius.
	inset := bezel + inner/4
	corner := dev.RGBAAt(inset, inset)
	if nearColor(corner, red, 40) {
		t.Fatalf("iPad screenshot punched through the bezel corner: %#v", corner)
	}
	mid := dev.RGBAAt(dev.Bounds().Dx()/2, dev.Bounds().Dy()/2)
	if !nearColor(mid, red, 12) {
		t.Fatalf("screen center should stay screenshot, got %#v", mid)
	}
}

func TestIPadPlacementFillsCanvasWidth(t *testing.T) {
	spec := slotCanvas(SlotIPad13)
	titleH := spec.height * 15 / 100
	bezel := deviceBezel(SlotIPad13, spec.width)
	dw := spec.width + 2*bezel
	dh := spec.height + 2*bezel
	place := devicePlacement(spec, titleH, dw, dh, SlotIPad13)
	if place.Dx() < spec.width*88/100 {
		t.Fatalf("iPad device width %d, want at least 88%% of %d", place.Dx(), spec.width)
	}
	if place.Min.Y < titleH {
		t.Fatalf("device overlaps title band: y=%d titleH=%d", place.Min.Y, titleH)
	}
}

func TestAndroidTabletPlacementMatchesIPad(t *testing.T) {
	for _, slot := range []DeviceSlot{SlotAndroidTablet7, SlotAndroidTablet10} {
		spec := slotCanvas(slot)
		titleH := spec.height * 15 / 100
		bezel := deviceBezel(slot, spec.width)
		dw := spec.width + 2*bezel
		dh := spec.height + 2*bezel
		place := devicePlacement(spec, titleH, dw, dh, slot)
		if place.Dx() < spec.width*88/100 {
			t.Fatalf("%s device width %d, want at least 88%% of %d", slot, place.Dx(), spec.width)
		}
		if place.Min.Y < titleH {
			t.Fatalf("%s overlaps title band: y=%d titleH=%d", slot, place.Min.Y, titleH)
		}
		if tiltForKind(ShotMap, slot) != 0 {
			t.Fatalf("%s should not tilt", slot)
		}
	}
}

func TestAssembleDeviceKeepsAndroidStatusBar(t *testing.T) {
	const sw, sh = 200, 400
	shot := image.NewRGBA(image.Rect(0, 0, sw, sh))
	bar := color.RGBA{R: 0x20, G: 0xC0, B: 0x40, A: 0xFF}
	fill := color.RGBA{R: 0xE0, G: 0x20, B: 0x20, A: 0xFF}
	for y := 0; y < sh; y++ {
		for x := 0; x < sw; x++ {
			if y < 8 {
				shot.SetRGBA(x, y, bar)
			} else {
				shot.SetRGBA(x, y, fill)
			}
		}
	}
	theme := frameTheme{Dark: color.RGBA{R: 0x1C, G: 0x1C, B: 0x1E, A: 0xFF}}
	dev, err := assembleDevice(shot, SlotAndroidPhone, theme)
	if err != nil {
		t.Fatal(err)
	}
	bezel := deviceBezel(SlotAndroidPhone, sw)
	got := dev.RGBAAt(bezel+sw/2, bezel+2)
	if !nearColor(got, bar, 30) {
		t.Fatalf("status-bar row cropped or overscanned: %#v want green %#v (overscan=%v)", got, bar, deviceOverscan(SlotAndroidPhone))
	}
	if deviceOverscan(SlotAndroidPhone) != 1.0 {
		t.Fatalf("android phone overscan %v, want 1.0", deviceOverscan(SlotAndroidPhone))
	}
	if deviceOverscan(SlotAndroidTablet10) != 1.0 {
		t.Fatalf("android tablet overscan %v, want 1.0", deviceOverscan(SlotAndroidTablet10))
	}
}

func TestAppIconPNGDestinationsIncludesImageset(t *testing.T) {
	root := t.TempDir()
	appset := filepath.Join(root, "Assets.xcassets", "AppIcon.appiconset")
	imageset := filepath.Join(root, "Assets.xcassets", "icon.imageset")
	mustMkdir(t, appset)
	mustMkdir(t, imageset)
	mustWriteEmptyPNG(t, filepath.Join(appset, "icon.png"))
	got := appIconPNGDestinations(root)
	wantApp := filepath.Join(appset, "icon.png")
	wantSet := filepath.Join(imageset, "icon.png")
	foundApp, foundSet := false, false
	for _, p := range got {
		if p == wantApp {
			foundApp = true
		}
		if p == wantSet {
			foundSet = true
		}
	}
	if !foundApp || !foundSet {
		t.Fatalf("destinations %v, want %s and %s", got, wantApp, wantSet)
	}
}

func TestIPadBezelIsThinnerThanIPhone(t *testing.T) {
	phone := deviceBezel(SlotIPhone69, 1320)
	pad := deviceBezel(SlotIPad13, 2064)
	if pad >= phone {
		t.Fatalf("iPad bezel %d should be thinner than iPhone %d", pad, phone)
	}
	if pad < 28 || pad > 50 {
		t.Fatalf("iPad bezel %d, want ~37", pad)
	}
	tab := deviceBezel(SlotAndroidTablet10, 1600)
	if tab >= deviceBezel(SlotAndroidPhone, 1080) {
		t.Fatalf("Android tablet bezel %d should be thinner than phone", tab)
	}
}

func TestDisplayCornerRadiusMatchesDeviceClass(t *testing.T) {
	iphone := displayCornerRadius(SlotIPhone69, 1320, 2868)
	ipad := displayCornerRadius(SlotIPad13, 2064, 2752)
	if iphone < 160 || iphone > 210 {
		t.Fatalf("iPhone 6.9 display radius %d, want ~186", iphone)
	}
	if ipad < 48 || ipad > 70 {
		t.Fatalf("iPad 13 display radius %d, want ~58", ipad)
	}
	if ipad >= iphone {
		t.Fatalf("iPad radius %d should be tighter than iPhone %d", ipad, iphone)
	}
	androidPhone := displayCornerRadius(SlotAndroidPhone, 1080, 2340)
	if androidPhone < 35 || androidPhone > 52 {
		t.Fatalf("Android phone display radius %d, want ~43", androidPhone)
	}
	androidTab := displayCornerRadius(SlotAndroidTablet10, 1600, 2560)
	if androidTab < 36 || androidTab > 55 {
		t.Fatalf("Android tablet display radius %d, want ~44", androidTab)
	}
}

func nearColor(a, b color.RGBA, tol int) bool {
	dr := int(a.R) - int(b.R)
	dg := int(a.G) - int(b.G)
	db := int(a.B) - int(b.B)
	if dr < 0 {
		dr = -dr
	}
	if dg < 0 {
		dg = -dg
	}
	if db < 0 {
		db = -db
	}
	return dr <= tol && dg <= tol && db <= tol
}

func TestVariantPageName(t *testing.T) {
	t.Setenv("MAINPATH_FIGMA_COMMUNITY_FILE_KEY", "test-template")
	t.Setenv("MAINPATH_FIGMA_LEGACY_FILE_KEY", "test-legacy-template")
	if got := variantPageName("berlin", "de_DE"); got != "berlin / de-DE" {
		t.Fatalf("%s", got)
	}
	if isWorkingFigmaKey(communityTemplateFileKey()) || isWorkingFigmaKey(legacyGrayFigmaFileKey()) || isWorkingFigmaKey("") {
		t.Fatal("community/legacy keys must not be writable working files")
	}
}

func TestFramedDirs(t *testing.T) {
	root := "/tmp/app"
	ios := framedFrameitDir(root, PlatformIOS, "berlin", "de_DE")
	if ios != filepath.Join(root, ".application-platform", "variants", "berlin", "ios", "fastlane", "screenshots", "de-DE") {
		t.Fatalf("%s", ios)
	}
	and := framedFrameitDir(root, PlatformAndroid, "berlin", "en-US")
	want := filepath.Join(root, ".application-platform", "variants", "berlin", "android", "fastlane", "metadata", "en-US", "images", "phoneScreenshots")
	if and != want {
		t.Fatalf("%s", and)
	}
	opts := Options{Root: root, Platform: PlatformIOS, Variant: "berlin"}
	figma := goldensFigmaDir(opts, "de_DE")
	if figma != filepath.Join(root, ".application-platform", "variants", "berlin", "ios", "fastlane", "screenshots-figma", "de-DE") {
		t.Fatalf("%s", figma)
	}
	andFigma := framedFigmaDir(root, PlatformAndroid, "berlin", "en-US")
	if andFigma != filepath.Join(root, ".application-platform", "variants", "berlin", "android", "fastlane", "metadata", "en-US", "images-figma") {
		t.Fatalf("%s", andFigma)
	}
	seven := androidListingImagesDir(root, "berlin", "de-DE", "sevenInchScreenshots")
	wantSeven := filepath.Join(root, ".application-platform", "variants", "berlin", "android", "fastlane", "metadata", "de-DE", "images", "sevenInchScreenshots")
	if seven != wantSeven {
		t.Fatalf("%s", seven)
	}
	raw := GoldensScreenshotsDir(opts)
	if raw != filepath.Join(root, ".application-platform", "variants", "berlin", "ios", "fastlane", "screenshots") {
		t.Fatalf("%s", raw)
	}
	static := GoldensScreenshotsDir(Options{Root: root, Platform: PlatformAndroid})
	if static != filepath.Join(root, "test", "goldens", "fastlane", "screenshots") {
		t.Fatalf("%s", static)
	}
}

func TestParseFigmaPlanKey(t *testing.T) {
	raw := `{"handle":"Example","plans":[{"name":"Team","key":"team::1672407058957695210"}]}`
	if got := parseFigmaPlanKey(raw); got != "team::1672407058957695210" {
		t.Fatalf("%s", got)
	}
}

func TestParseFrameMapping(t *testing.T) {
	raw := `{"ios/iphone-69/01_map":{"frameId":"1:2","screenshotId":"1:3"}}`
	got := parseFrameMapping(raw)
	if got["ios/iphone-69/01_map"].FrameID != "1:2" {
		t.Fatalf("%v", got)
	}
}

func TestParseWMSize(t *testing.T) {
	w, h, err := parseWMSize("Physical size: 1080x2400\n")
	if err != nil || w != 1080 || h != 2400 {
		t.Fatalf("%d %d %v", w, h, err)
	}
	w, h, err = parseWMSize("Physical size: 1080x2400\nOverride size: 720x1600\n")
	if err != nil || w != 720 || h != 1600 {
		t.Fatalf("%d %d %v", w, h, err)
	}
}

func TestNormalizeDoesNotOverwriteExistingPixel(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, androidStoreDeviceName+"-01_map.png")
	mock := filepath.Join(dir, "samsung_galaxy_s21_plus_5g-01_map.png")
	if err := savePNG(real, image.NewRGBA(image.Rect(0, 0, 12, 24))); err != nil {
		t.Fatal(err)
	}
	if err := savePNG(mock, image.NewRGBA(image.Rect(0, 0, 30, 60))); err != nil {
		t.Fatal(err)
	}
	if err := normalizeLocaleDir(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(mock); !os.IsNotExist(err) {
		t.Fatal("mock should be removed")
	}
	if _, err := os.Stat(real); err != nil {
		t.Fatal(err)
	}
}

func TestNormalizeLocaleDir(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "sdk_gphone64_arm64-01_map.png")
	if err := savePNG(src, image.NewRGBA(image.Rect(0, 0, 40, 80))); err != nil {
		t.Fatal(err)
	}
	if err := normalizeLocaleDir(dir); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, androidStoreDeviceName+"-01_map.png")
	w, h, err := pngSize(dest)
	if err != nil {
		t.Fatal(err)
	}
	if w != 1080 || h != 2340 {
		t.Fatalf("%d %d", w, h)
	}
}

func TestRequireDeviceShots(t *testing.T) {
	dir := t.TempDir()
	mustWriteEmptyPNG(t, filepath.Join(dir, "iPad Pro 13-inch (M5)-01_map.png"))
	if err := requireDeviceShots(dir, []string{"iPad Pro 13-inch (M5)"}); err == nil {
		t.Fatal("expected missing list/settings")
	}
	mustWriteEmptyPNG(t, filepath.Join(dir, "iPad Pro 13-inch (M5)-02_list.png"))
	mustWriteEmptyPNG(t, filepath.Join(dir, "iPad Pro 13-inch (M5)-03_settings.png"))
	if err := requireDeviceShots(dir, []string{"iPad Pro 13-inch (M5)"}); err != nil {
		t.Fatal(err)
	}
}

func mustWriteEmptyPNG(t *testing.T, path string) {
	t.Helper()
	// 1x1 PNG is enough for listImages(); requireDeviceShots only checks names.
	if err := os.WriteFile(path, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustMkdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestNotificationShadeVisibleFromDump(t *testing.T) {
	collapsed := `
  Window #4 Window{ed1e47 u0 NotificationShade}:
    mViewVisibility=0x4
    isOnScreen=false
    isVisible=false
  Window #5 Window{e55c5e0 u0 StatusBar}:
    isVisible=true
`
	if notificationShadeVisibleFromDump(collapsed) {
		t.Fatal("collapsed shade should not be visible")
	}
	expanded := `
  Window #4 Window{ed1e47 u0 NotificationShade}:
    mViewVisibility=0x0
    isOnScreen=true
    isVisible=true
  Window #5 Window{e55c5e0 u0 StatusBar}:
    isVisible=true
`
	if !notificationShadeVisibleFromDump(expanded) {
		t.Fatal("expanded shade should be visible")
	}
	// mExpandedPanel / WindowStateAnimator mention the shade but are not the window.
	falsePositive := `
    mExpandedPanel=Window{ed1e47 u0 NotificationShade}
    WindowStateAnimator{39c78ab NotificationShade}:
    isVisible=true
  Window #5 Window{e55c5e0 u0 StatusBar}:
    isVisible=true
`
	if notificationShadeVisibleFromDump(falsePositive) {
		t.Fatal("non-window shade mentions should not count as visible")
	}
}
