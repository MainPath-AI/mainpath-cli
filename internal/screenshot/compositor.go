package screenshot

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type canvasSpec struct {
	width  int
	height int
}

func slotCanvas(slot DeviceSlot) canvasSpec {
	switch slot {
	case SlotIPhone69:
		return canvasSpec{1320, 2868}
	case SlotIPhone63:
		return canvasSpec{1206, 2622}
	case SlotIPad13:
		return canvasSpec{2064, 2752}
	case SlotAndroidTablet7:
		return canvasSpec{1200, 1920}
	case SlotAndroidTablet10:
		return canvasSpec{1600, 2560}
	default:
		return canvasSpec{1080, 2340}
	}
}

func FrameFigmaLocal(opts Options) (int, error) {
	if err := ensureFrameitFonts(opts.Root); err != nil {
		return 0, err
	}
	locales := localeDirs(opts)
	src := GoldensScreenshotsDir(opts)
	if err := requireAnyLocaleImages(src, locales); err != nil {
		return 0, err
	}
	fontFile, err := loadTitleFontFile(opts.Root)
	if err != nil {
		return 0, err
	}
	theme := loadFrameTheme(opts)
	for _, loc := range locales {
		found := false
		for _, locDir := range []string{
			filepath.Join(src, localeHyphen(loc)),
			filepath.Join(src, localeUnderscore(loc)),
		} {
			if err := requireImages(locDir); err == nil {
				found = true
				break
			}
		}
		if !found {
			return 0, fmt.Errorf("keine Raw-Screenshots für %s in %s", loc, src)
		}
	}
	copied := 0
	for _, loc := range locales {
		titles := loadTitles(opts, loc)
		seen := map[string]bool{}
		destDir := framedFigmaDir(opts.Root, opts.Platform, opts.Variant, loc)
		if err := replaceScreenshotDir(destDir, nil); err != nil {
			return copied, err
		}
		// Drop leftover nested copies from older exports.
		_ = os.RemoveAll(filepath.Join(destDir, "phoneScreenshots"))
		listing := map[string][]string{}
		for _, locDir := range []string{
			filepath.Join(src, localeHyphen(loc)),
			filepath.Join(src, localeUnderscore(loc)),
		} {
			imgs, err := listImages(locDir)
			if err != nil {
				return copied, err
			}
			for _, img := range imgs {
				base := filepath.Base(img)
				lower := strings.ToLower(base)
				if strings.Contains(lower, "framed") || strings.Contains(lower, "_figma") {
					continue
				}
				if seen[base] {
					continue
				}
				seen[base] = true
				slot, kind, ok := classifyScreenshot(base)
				if !ok {
					slot = SlotAndroidPhone
					kind = shotKindFromName(base)
				}
				title := applyCityToTitle(titleForShot(titles, base), theme.City, loc)
				framed, err := composeFigmaFrame(img, title, slot, kind, fontFile, theme)
				if err != nil {
					return copied, err
				}
				outName := strings.TrimSuffix(base, filepath.Ext(base)) + "_figma.png"
				outPath := filepath.Join(destDir, outName)
				if err := savePNG(outPath, framed); err != nil {
					return copied, err
				}
				for _, folder := range androidListingFolders(slot) {
					listing[folder] = append(listing[folder], outPath)
				}
				copied++
			}
		}
		if err := copyFramedToStoreListing(opts, loc, destDir, listing); err != nil {
			return copied, err
		}
	}
	return copied, nil
}

func copyFramedToStoreListing(opts Options, loc, figmaDir string, listing map[string][]string) error {
	if opts.Platform == PlatformIOS {
		dest := framedFrameitDir(opts.Root, opts.Platform, opts.Variant, loc)
		imgs, err := listImages(figmaDir)
		if err != nil {
			return err
		}
		var files []string
		for _, img := range imgs {
			if strings.Contains(strings.ToLower(filepath.Base(img)), "_figma") {
				files = append(files, img)
			}
		}
		if len(files) == 0 {
			return nil
		}
		if err := os.MkdirAll(dest, 0o755); err != nil {
			return err
		}
		for _, img := range files {
			name := strings.Replace(filepath.Base(img), "_figma.png", "_framed.png", 1)
			if err := copyFile(img, filepath.Join(dest, name)); err != nil {
				return err
			}
		}
		return nil
	}
	if opts.Platform != PlatformAndroid {
		return nil
	}
	if len(listing["sevenInchScreenshots"]) == 0 {
		listing["sevenInchScreenshots"] = listing["tenInchScreenshots"]
	}
	if len(listing["tenInchScreenshots"]) == 0 {
		listing["tenInchScreenshots"] = listing["sevenInchScreenshots"]
	}
	for _, folder := range []string{"phoneScreenshots", "sevenInchScreenshots", "tenInchScreenshots"} {
		files := listing[folder]
		if len(files) == 0 {
			continue
		}
		dest := androidListingImagesDir(opts.Root, opts.Variant, loc, folder)
		if err := replaceScreenshotDir(dest, files); err != nil {
			return err
		}
	}
	return nil
}

func loadTitleFontFile(root string) (*opentype.Font, error) {
	candidates := []string{
		filepath.Join(goldensRoot(root), "fonts", "Helvetica-Bold.ttf"),
		"/System/Library/Fonts/Supplemental/Arial Bold.ttf",
		"/System/Library/Fonts/Supplemental/Arial.ttf",
	}
	var last error
	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if err != nil {
			last = err
			continue
		}
		f, err := opentype.Parse(data)
		if err != nil {
			last = err
			continue
		}
		return f, nil
	}
	if last == nil {
		last = os.ErrNotExist
	}
	return nil, last
}

func titleFace(f *opentype.Font, size float64) (font.Face, error) {
	return opentype.NewFace(f, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

func composeFigmaFrame(srcPath, title string, slot DeviceSlot, kind ShotKind, fontFile *opentype.Font, theme frameTheme) (image.Image, error) {
	srcFile, err := os.Open(srcPath)
	if err != nil {
		return nil, err
	}
	defer srcFile.Close()
	src, _, err := image.Decode(srcFile)
	if err != nil {
		return nil, err
	}
	spec := slotCanvas(slot)
	dst := image.NewRGBA(image.Rect(0, 0, spec.width, spec.height))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{C: theme.Cream}, image.Point{}, draw.Src)

	drawWaveRibbon(dst, theme.Accent, wavePhase(kind))

	titleH := spec.height * 22 / 100
	if isTabletSlot(slot) {
		titleH = spec.height * 15 / 100
	}
	size := float64(spec.width) / 15
	if size < 42 {
		size = 42
	}
	if size > 92 {
		size = 92
	}
	face, err := titleFace(fontFile, size)
	if err != nil {
		return nil, err
	}
	drawTitleColored(dst, title, face, titleH, theme.Dark)

	device, err := assembleDevice(src, slot, theme)
	if err != nil {
		return nil, err
	}
	tilted := rotateImage(device, tiltForKind(kind, slot))
	place := devicePlacement(spec, titleH, tilted.Bounds().Dx(), tilted.Bounds().Dy(), slot)
	if place.Dx() != tilted.Bounds().Dx() || place.Dy() != tilted.Bounds().Dy() {
		scaled := image.NewRGBA(image.Rect(0, 0, place.Dx(), place.Dy()))
		xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), tilted, tilted.Bounds(), xdraw.Src, nil)
		tilted = scaled
	}
	drawAlphaShadow(dst, tilted, place, 8, 14, color.RGBA{R: theme.Dark.R, G: theme.Dark.G, B: theme.Dark.B, A: 255}, 0.22)
	draw.Draw(dst, place, tilted, image.Point{}, draw.Over)
	return dst, nil
}

func wavePhase(kind ShotKind) float64 {
	switch kind {
	case ShotList:
		return 1.15
	case ShotSettings:
		return 2.25
	default:
		return 0.15
	}
}

func tiltForKind(kind ShotKind, slot DeviceSlot) float64 {
	if isTabletSlot(slot) {
		// Tablet screenshots are already nearly canvas-sized. Any tilt inflates
		// the AABB and shrinks the device into a postage stamp.
		return 0
	}
	switch kind {
	case ShotList:
		return -5
	case ShotSettings:
		return 4.2
	default:
		return 5
	}
}

func devicePlacement(spec canvasSpec, titleH, dw, dh int, slot DeviceSlot) image.Rectangle {
	if isTabletSlot(slot) {
		gap := spec.height / 90
		availW := spec.width * 90 / 100
		scale := float64(availW) / float64(dw)
		w := int(float64(dw) * scale)
		h := int(float64(dh) * scale)
		x := (spec.width - w) / 2
		y := titleH + gap
		return image.Rect(x, y, x+w, y+h)
	}
	availTop := titleH + spec.height/40
	availBot := spec.height - spec.height/28
	availH := availBot - availTop
	availW := spec.width * 88 / 100
	scale := 1.0
	if dw > availW {
		scale = float64(availW) / float64(dw)
	}
	if int(float64(dh)*scale) > availH {
		scale = float64(availH) / float64(dh)
	}
	w := int(float64(dw) * scale)
	h := int(float64(dh) * scale)
	x := (spec.width - w) / 2
	y := availTop + (availH-h)/2
	return image.Rect(x, y, x+w, y+h)
}

func assembleDevice(src image.Image, slot DeviceSlot, theme frameTheme) (*image.RGBA, error) {
	srcB := src.Bounds()
	sw, sh := srcB.Dx(), srcB.Dy()
	if sw < 2 || sh < 2 {
		return nil, os.ErrInvalid
	}
	bezel := deviceBezel(slot, sw)
	innerR := displayCornerRadius(slot, sw, sh)
	outerR := innerR + bezel
	w := sw + 2*bezel
	h := sh + 2*bezel
	dev := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRoundedRect(dev, dev.Bounds(), outerR, theme.Dark)

	inner := image.Rect(bezel, bezel, w-bezel, h-bezel)
	// iPhone shots already include a display-corner mask; a hair of overscan
	// hides that second curve. Android screencaps are rectangular — any
	// overscan crops the status bar.
	overscan := deviceOverscan(slot)
	tw := int(float64(inner.Dx())*overscan + 0.5)
	th := int(float64(inner.Dy())*overscan + 0.5)
	if tw < inner.Dx() {
		tw = inner.Dx()
	}
	if th < inner.Dy() {
		th = inner.Dy()
	}
	scaled := image.NewRGBA(image.Rect(0, 0, tw, th))
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), src, srcB, xdraw.Src, nil)
	srcOff := image.Pt((tw-inner.Dx())/2, (th-inner.Dy())/2)
	drawRoundedImage(dev, inner, scaled, srcOff, innerR)

	if slot == SlotIPhone69 || slot == SlotIPhone63 {
		drawDynamicIsland(dev, inner, theme.Dark)
	}
	return dev, nil
}

func deviceOverscan(slot DeviceSlot) float64 {
	switch slot {
	case SlotIPad13:
		return 1.006
	case SlotAndroidPhone, SlotAndroidTablet7, SlotAndroidTablet10:
		return 1.0
	default:
		return 1.012
	}
}

func deviceBezel(slot DeviceSlot, screenW int) int {
	var bezel int
	switch slot {
	case SlotIPad13, SlotAndroidTablet7, SlotAndroidTablet10:
		bezel = screenW / 56
	default:
		bezel = screenW / 20
	}
	if bezel < 18 {
		return 18
	}
	return bezel
}

func displayCornerRadius(slot DeviceSlot, screenW, screenH int) int {
	minSide := screenW
	if screenH < minSide {
		minSide = screenH
	}
	var r int
	switch slot {
	case SlotIPad13, SlotAndroidTablet7, SlotAndroidTablet10:
		r = int(float64(minSide) * 0.028)
	case SlotIPhone69, SlotIPhone63:
		r = int(float64(minSide) * 0.141)
	default:
		// Pixel-like corners. Larger radii clip the left-aligned status-bar clock.
		r = int(float64(minSide) * 0.04)
	}
	if r < 12 {
		return 12
	}
	return r
}

func drawDynamicIsland(dst *image.RGBA, screen image.Rectangle, col color.RGBA) {
	w := screen.Dx()
	iw := w * 22 / 100
	ih := w * 6 / 100
	if ih < 16 {
		ih = 16
	}
	if iw < ih {
		iw = ih
	}
	ix := screen.Min.X + (w-iw)/2
	iy := screen.Min.Y + w/42
	if iy < screen.Min.Y+6 {
		iy = screen.Min.Y + 6
	}
	fillRoundedRect(dst, image.Rect(ix, iy, ix+iw, iy+ih), ih/2, col)
}

func drawRoundedImage(dst *image.RGBA, r image.Rectangle, src *image.RGBA, srcOff image.Point, radius int) {
	srcB := src.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		sy := y - r.Min.Y + srcOff.Y
		for x := r.Min.X; x < r.Max.X; x++ {
			cov := roundedRectCoverage(float64(x)+0.5, float64(y)+0.5, r, float64(radius))
			if cov <= 0 {
				continue
			}
			sx := x - r.Min.X + srcOff.X
			if sx < srcB.Min.X || sy < srcB.Min.Y || sx >= srcB.Max.X || sy >= srcB.Max.Y {
				continue
			}
			c := src.RGBAAt(sx, sy)
			if cov >= 1 {
				dst.SetRGBA(x, y, c)
				continue
			}
			blendOver(dst, x, y, c, cov)
		}
	}
}

func drawWaveRibbon(dst *image.RGBA, col color.RGBA, phase float64) {
	b := dst.Bounds()
	w, h := b.Dx(), b.Dy()
	mid := float64(h) * 0.58
	amp := float64(h) * 0.04
	thick := float64(h) * 0.22
	freq := 0.85
	for x := 0; x < w; x++ {
		t := float64(x)/float64(w)*2*math.Pi*freq + phase
		center := mid + amp*math.Sin(t) + amp*0.18*math.Sin(t*2+0.5)
		y0 := center - thick/2
		y1 := center + thick/2
		for y := 0; y < h; y++ {
			fy := float64(y)
			if fy < y0-1 || fy > y1+1 {
				continue
			}
			alpha := 0.92
			if fy < y0 {
				alpha = 0.92 * (1 - (y0 - fy))
			} else if fy > y1 {
				alpha = 0.92 * (1 - (fy - y1))
			}
			if alpha <= 0 {
				continue
			}
			blendOver(dst, x, y, col, alpha)
		}
	}
}

func drawTitleColored(dst *image.RGBA, title string, face font.Face, bandH int, col color.RGBA) {
	if title == "" {
		return
	}
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(col),
		Face: face,
	}
	maxW := dst.Bounds().Dx() * 86 / 100
	lines := wrapTitle(title, face, maxW)
	lineH := face.Metrics().Height.Ceil()
	total := lineH * len(lines)
	y := (bandH-total)/2 + face.Metrics().Ascent.Ceil()
	if y < face.Metrics().Ascent.Ceil() {
		y = face.Metrics().Ascent.Ceil() + 20
	}
	for _, line := range lines {
		w := font.MeasureString(face, line).Ceil()
		x := (dst.Bounds().Dx() - w) / 2
		if x < 0 {
			x = 0
		}
		d.Dot = fixed.P(x, y)
		d.DrawString(line)
		y += lineH
	}
}

func wrapTitle(title string, face font.Face, maxW int) []string {
	words := strings.Fields(title)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	cur := words[0]
	for _, w := range words[1:] {
		trial := cur + " " + w
		if font.MeasureString(face, trial).Ceil() <= maxW {
			cur = trial
			continue
		}
		lines = append(lines, cur)
		cur = w
	}
	return append(lines, cur)
}

func fillRoundedRect(img *image.RGBA, r image.Rectangle, radius int, col color.Color) {
	rgba := color.RGBAModel.Convert(col).(color.RGBA)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			cov := roundedRectCoverage(float64(x)+0.5, float64(y)+0.5, r, float64(radius))
			if cov <= 0 {
				continue
			}
			if cov >= 1 {
				img.SetRGBA(x, y, rgba)
				continue
			}
			blendOver(img, x, y, rgba, cov)
		}
	}
}

func roundedRectCoverage(px, py float64, r image.Rectangle, radius float64) float64 {
	if r.Empty() {
		return 0
	}
	if radius < 0 {
		radius = 0
	}
	hw := float64(r.Dx()) / 2
	hh := float64(r.Dy()) / 2
	if radius > hw {
		radius = hw
	}
	if radius > hh {
		radius = hh
	}
	left := float64(r.Min.X) + radius
	right := float64(r.Max.X) - radius
	top := float64(r.Min.Y) + radius
	bot := float64(r.Max.Y) - radius
	if right < left {
		left = (float64(r.Min.X) + float64(r.Max.X)) / 2
		right = left
	}
	if bot < top {
		top = (float64(r.Min.Y) + float64(r.Max.Y)) / 2
		bot = top
	}
	cx, cy := px, py
	if cx < left {
		cx = left
	} else if cx > right {
		cx = right
	}
	if cy < top {
		cy = top
	} else if cy > bot {
		cy = bot
	}
	return clamp01(0.5 - (math.Hypot(px-cx, py-cy) - radius))
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func drawAlphaShadow(dst *image.RGBA, src *image.RGBA, place image.Rectangle, ox, oy int, col color.RGBA, alpha float64) {
	sb := src.Bounds()
	db := dst.Bounds()
	for y := sb.Min.Y; y < sb.Max.Y; y++ {
		dy := place.Min.Y + (y - sb.Min.Y) + oy
		if dy < db.Min.Y || dy >= db.Max.Y {
			continue
		}
		for x := sb.Min.X; x < sb.Max.X; x++ {
			a := src.RGBAAt(x, y).A
			if a == 0 {
				continue
			}
			dx := place.Min.X + (x - sb.Min.X) + ox
			if dx < db.Min.X || dx >= db.Max.X {
				continue
			}
			blendOver(dst, dx, dy, col, alpha*float64(a)/255)
		}
	}
}

func rotateImage(src image.Image, deg float64) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if deg == 0 {
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
		return dst
	}
	rad := deg * math.Pi / 180
	cos := math.Cos(rad)
	sin := math.Sin(rad)
	nw := int(math.Ceil(math.Abs(float64(w)*cos) + math.Abs(float64(h)*sin)))
	nh := int(math.Ceil(math.Abs(float64(w)*sin) + math.Abs(float64(h)*cos)))
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	cx, cy := float64(w)/2, float64(h)/2
	ncx, ncy := float64(nw)/2, float64(nh)/2
	for y := 0; y < nh; y++ {
		for x := 0; x < nw; x++ {
			dx := float64(x) - ncx
			dy := float64(y) - ncy
			sx := dx*cos + dy*sin + cx
			sy := -dx*sin + dy*cos + cy
			c, ok := bilinearAt(src, sx+float64(b.Min.X), sy+float64(b.Min.Y))
			if !ok {
				continue
			}
			dst.SetRGBA(x, y, c)
		}
	}
	return dst
}

func bilinearAt(src image.Image, x, y float64) (color.RGBA, bool) {
	b := src.Bounds()
	if x < float64(b.Min.X)-1 || y < float64(b.Min.Y)-1 || x > float64(b.Max.X) || y > float64(b.Max.Y) {
		return color.RGBA{}, false
	}
	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	x1 := x0 + 1
	y1 := y0 + 1
	fx := x - float64(x0)
	fy := y - float64(y0)
	c00 := rgbaAt(src, x0, y0, b)
	c10 := rgbaAt(src, x1, y0, b)
	c01 := rgbaAt(src, x0, y1, b)
	c11 := rgbaAt(src, x1, y1, b)
	return color.RGBA{
		R: lerpByte(lerpByte(c00.R, c10.R, fx), lerpByte(c01.R, c11.R, fx), fy),
		G: lerpByte(lerpByte(c00.G, c10.G, fx), lerpByte(c01.G, c11.G, fx), fy),
		B: lerpByte(lerpByte(c00.B, c10.B, fx), lerpByte(c01.B, c11.B, fx), fy),
		A: lerpByte(lerpByte(c00.A, c10.A, fx), lerpByte(c01.A, c11.A, fx), fy),
	}, c00.A > 0 || c10.A > 0 || c01.A > 0 || c11.A > 0
}

func rgbaAt(src image.Image, x, y int, b image.Rectangle) color.RGBA {
	if x < b.Min.X || y < b.Min.Y || x >= b.Max.X || y >= b.Max.Y {
		return color.RGBA{}
	}
	r, g, bl, a := src.At(x, y).RGBA()
	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(bl >> 8), A: uint8(a >> 8)}
}

func lerpByte(a, b uint8, t float64) uint8 {
	return uint8(float64(a)*(1-t) + float64(b)*t + 0.5)
}

func blendOver(dst *image.RGBA, x, y int, src color.RGBA, alpha float64) {
	if alpha <= 0 {
		return
	}
	if alpha > 1 {
		alpha = 1
	}
	d := dst.RGBAAt(x, y)
	sa := alpha * float64(src.A) / 255
	inv := 1 - sa
	dst.SetRGBA(x, y, color.RGBA{
		R: uint8(float64(src.R)*sa + float64(d.R)*inv + 0.5),
		G: uint8(float64(src.G)*sa + float64(d.G)*inv + 0.5),
		B: uint8(float64(src.B)*sa + float64(d.B)*inv + 0.5),
		A: uint8((sa+float64(d.A)/255*inv)*255 + 0.5),
	})
}

func savePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
