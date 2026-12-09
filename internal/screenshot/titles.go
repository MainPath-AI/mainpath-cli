package screenshot

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

func loadTitles(opts Options, locale string) map[string]string {
	out := map[string]string{}
	goldens := goldensRoot(opts.Root)
	shots := GoldensScreenshotsDir(opts)
	candidates := []string{
		filepath.Join(goldens, localeUnderscore(locale), "title.strings"),
		filepath.Join(goldens, localeHyphen(locale), "title.strings"),
		filepath.Join(shots, localeHyphen(locale), "title.strings"),
		filepath.Join(shots, localeUnderscore(locale), "title.strings"),
	}
	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for k, v := range parseTitleStrings(string(data)) {
			out[k] = v
		}
	}
	return out
}

func parseTitleStrings(body string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "/*") || strings.HasPrefix(line, "//") {
			continue
		}
		key, value, ok := splitTitleLine(line)
		if !ok {
			continue
		}
		out[key] = value
	}
	return out
}

func splitTitleLine(line string) (string, string, bool) {
	eq := strings.Index(line, "=")
	if eq < 0 {
		return "", "", false
	}
	key := strings.TrimSpace(line[:eq])
	value := strings.TrimSpace(line[eq+1:])
	key = strings.Trim(key, "\"")
	value = strings.TrimSuffix(value, ";")
	value = strings.TrimSpace(value)
	value = strings.Trim(value, "\"")
	if key == "" || value == "" {
		return "", "", false
	}
	return key, value, true
}

func titleForShot(titles map[string]string, filename string) string {
	kind := string(shotKindFromName(filename))
	if kind != "" {
		if t := titles[kind]; t != "" {
			return t
		}
	}
	base := strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
	base = strings.TrimSuffix(base, "_framed")
	if t := titles[base]; t != "" {
		return t
	}
	return humanizeShot(kind)
}

func applyCityToTitle(title, city, locale string) string {
	city = strings.TrimSpace(city)
	if city == "" || title == "" {
		return title
	}
	if strings.Contains(strings.ToLower(title), strings.ToLower(city)) {
		return title
	}
	loc := strings.ToLower(strings.ReplaceAll(locale, "_", "-"))
	german := strings.HasPrefix(loc, "de")
	replacements := []struct{ old, neu string }{
		{"in deiner Nähe", "in " + city},
		{"nearby", "in " + city},
		{"Alle Standorte", "Alle Standorte in " + city},
		{"All locations", "All locations in " + city},
	}
	for _, r := range replacements {
		if strings.Contains(title, r.old) {
			return strings.Replace(title, r.old, r.neu, 1)
		}
	}
	if german {
		return title
	}
	return title
}

func humanizeShot(kind string) string {
	switch ShotKind(kind) {
	case ShotMap:
		return "Finde öffentliche Toiletten in deiner Nähe"
	case ShotList:
		return "Alle Standorte auf einen Blick"
	case ShotSettings:
		return "Einstellungen, Feedback & Datenquelle"
	default:
		return "Public Toilets"
	}
}

func copyTitleStringsIntoLocales(opts Options, locales []string) error {
	goldens := goldensRoot(opts.Root)
	shots := GoldensScreenshotsDir(opts)
	for _, loc := range locales {
		src := filepath.Join(goldens, localeUnderscore(loc), "title.strings")
		if _, err := os.Stat(src); err != nil {
			src = filepath.Join(goldens, localeHyphen(loc), "title.strings")
		}
		if _, err := os.Stat(src); err != nil {
			continue
		}
		dests := []string{
			filepath.Join(shots, localeHyphen(loc), "title.strings"),
		}
		for _, dest := range dests {
			if err := copyFile(src, dest); err != nil {
				return err
			}
		}
	}
	return nil
}

func isPrintableTitle(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}
