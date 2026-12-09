package screenshot

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/whitelabel"
)

// creamBackground is a warm paper that stays distinct from iOS grouped grey
// (#F2F2F7), so iPad bezel corners do not melt into the Settings screen.
var creamBackground = color.RGBA{R: 0xF4, G: 0xF0, B: 0xE8, A: 0xFF}

// defaultLime is the template ribbon before a variant accent is applied.
var defaultLime = color.RGBA{R: 0xC6, G: 0xE0, B: 0x2A, A: 0xFF}

type frameTheme struct {
	Accent color.RGBA
	Dark   color.RGBA
	Cream  color.RGBA
	City   string
}

func loadFrameTheme(opts Options) frameTheme {
	theme := frameTheme{
		Accent: defaultLime,
		Dark:   companionDark(defaultLime),
		Cream:  creamBackground,
	}
	if strings.TrimSpace(opts.Variant) == "" {
		return theme
	}
	path, err := resolveCityVariantJSON(opts.Root, opts.Variant)
	if err != nil {
		return theme
	}
	variant, err := whitelabel.LoadVariant(path)
	if err != nil {
		return theme
	}
	cfg := whitelabel.BuildCityConfig(variant)
	if hex, _ := cfg["accentColor"].(string); hex != "" {
		if c, ok := parseHexColor(hex); ok {
			theme.Accent = c
			theme.Dark = companionDark(c)
		}
	}
	if name, _ := cfg["cityName"].(string); strings.TrimSpace(name) != "" {
		theme.City = strings.TrimSpace(name)
	}
	return theme
}

func parseHexColor(s string) (color.RGBA, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return color.RGBA{}, false
	}
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return color.RGBA{}, false
	}
	return color.RGBA{
		R: uint8(n >> 16),
		G: uint8(n >> 8),
		B: uint8(n),
		A: 0xFF,
	}, true
}

func hexColor(c color.RGBA) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

// companionDark is iOS label/space-black chrome. Device frames then match the
// real bezels and in-app text instead of the olive community template.
func companionDark(accent color.RGBA) color.RGBA {
	_ = accent
	return color.RGBA{R: 0x1C, G: 0x1C, B: 0x1E, A: 0xFF}
}
