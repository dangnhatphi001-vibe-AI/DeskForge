package display

import (
	"bufio"
	"path/filepath"
	"strings"
	"unicode"
)

var electronNeedles = []string{
	"code", "discord", "slack", "electron", "chromium", "chrome", "appimage", "cursor", "obsidian", "signal",
	"vs code",
}

var desktopFieldCodes = map[string]struct{}{
	"%U": {},
	"%u": {},
	"%F": {},
	"%f": {},
	"%i": {},
	"%c": {},
	"%k": {},
}

func ParseDesktopEntry(path string, input string) DesktopEntry {
	entry := DesktopEntry{
		Path:   path,
		Fields: make(map[string]string),
	}
	scanner := bufio.NewScanner(strings.NewReader(input))
	inDesktopEntry := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "[Desktop Entry]" {
			inDesktopEntry = true
			continue
		}
		if strings.HasPrefix(line, "[") && line != "[Desktop Entry]" {
			inDesktopEntry = false
			continue
		}
		if !inDesktopEntry || line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		entry.Fields[key] = value
		switch key {
		case "Name":
			entry.Name = value
		case "Exec":
			entry.Exec = value
		case "Icon":
			entry.Icon = value
		case "Type":
			entry.Type = value
		case "Categories":
			entry.Categories = value
		case "StartupWMClass":
			entry.StartupWMClass = value
		}
	}
	return entry
}

func IsLikelyElectron(entry DesktopEntry) bool {
	text := strings.ToLower(entry.Name + " " + entry.Exec + " " + filepath.Base(entry.Path))
	for _, needle := range electronNeedles {
		if strings.Contains(text, needle) {
			return true
		}
	}
	return false
}

func HasWaylandFlags(execLine string) bool {
	tokens := splitExecTokens(execLine)
	hasFeature := false
	hasOzone := false
	for _, token := range tokens {
		plain := trimQuotes(token)
		if plain == "--enable-features=UseOzonePlatform" || strings.Contains(plain, "UseOzonePlatform") {
			hasFeature = true
		}
		if plain == "--ozone-platform=wayland" {
			hasOzone = true
		}
	}
	return hasFeature && hasOzone
}

func PatchExecForWayland(execLine string) string {
	tokens := splitExecTokens(execLine)
	if len(tokens) == 0 {
		return execLine
	}

	missing := make([]string, 0, 2)
	hasFeature := false
	hasOzone := false
	for _, token := range tokens {
		plain := trimQuotes(token)
		if plain == "--enable-features=UseOzonePlatform" || strings.Contains(plain, "UseOzonePlatform") {
			hasFeature = true
		}
		if plain == "--ozone-platform=wayland" {
			hasOzone = true
		}
	}
	if !hasFeature {
		missing = append(missing, "--enable-features=UseOzonePlatform")
	}
	if !hasOzone {
		missing = append(missing, "--ozone-platform=wayland")
	}
	if len(missing) == 0 {
		return execLine
	}

	cut := len(tokens)
	for cut > 0 && isDesktopFieldCodeToken(tokens[cut-1]) {
		cut--
	}
	patched := make([]string, 0, len(tokens)+len(missing))
	patched = append(patched, tokens[:cut]...)
	patched = append(patched, missing...)
	patched = append(patched, tokens[cut:]...)
	return strings.Join(patched, " ")
}

func splitExecTokens(input string) []string {
	var tokens []string
	var b strings.Builder
	var quote rune
	escape := false
	flush := func() {
		if b.Len() == 0 {
			return
		}
		tokens = append(tokens, b.String())
		b.Reset()
	}
	for _, r := range input {
		if escape {
			b.WriteRune(r)
			escape = false
			continue
		}
		if r == '\\' {
			b.WriteRune(r)
			escape = true
			continue
		}
		if quote != 0 {
			b.WriteRune(r)
			if r == quote {
				quote = 0
			}
			continue
		}
		if r == '\'' || r == '"' {
			quote = r
			b.WriteRune(r)
			continue
		}
		if unicode.IsSpace(r) {
			flush()
			continue
		}
		b.WriteRune(r)
	}
	flush()
	return tokens
}

func isDesktopFieldCodeToken(token string) bool {
	_, ok := desktopFieldCodes[trimQuotes(token)]
	return ok
}

func trimQuotes(token string) string {
	return strings.Trim(token, `"'`)
}
