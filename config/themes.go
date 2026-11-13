package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

type Theme struct {
	ID   string
	Name string
	CSS  string
}

func builtinThemes() []Theme {
	return []Theme{
		{Name: "Ayu Dark", ID: "ayu-dark"},
		{Name: "Kanagawa Lotus", ID: "kanagawa-lotus"},
	}
}

func discoverThemes(dir string) ([]Theme, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Theme{}, nil
		}
		return nil, err
	}

	var custom []Theme
	for _, ent := range entries {
		if !ent.Type().IsRegular() {
			continue
		}
		if filepath.Ext(ent.Name()) != ".css" {
			continue
		}
		id := strings.TrimSuffix(ent.Name(), ".css")
		if !validThemeID(id) {
			return nil, fmt.Errorf("invalid theme filename: %q", ent.Name())
		}
		custom = append(custom, Theme{
			ID:   id,
			Name: themeName(id),
			CSS:  "/themes/" + ent.Name(),
		})
	}
	return custom, nil
}

func validThemeID(id string) bool {
	if id == "" {
		return false
	}

	for i, r := range id {
		if (r >= 'a' && r <= 'z') ||
			(r >= '0' && r <= '9') ||
			(r == '-' && i > 0) {
			continue
		}
		return false
	}

	return true
}

func themeName(id string) string {
	words := strings.Split(id, "-")

	for i, word := range words {
		if word == "" {
			continue
		}

		runes := []rune(word)
		runes[0] = unicode.ToUpper(runes[0])
		words[i] = string(runes)
	}

	return strings.Join(words, " ")
}

type ThemeRegistry struct {
	themes []Theme
	byID   map[string]Theme
}

func BuildThemeRegistry(dir string, builtin []Theme) (*ThemeRegistry, error) {
	custom, err := discoverThemes(dir)
	if err != nil {
		return nil, err
	}

	registry := &ThemeRegistry{
		byID: make(map[string]Theme),
	}

	for _, theme := range append(builtin, custom...) {
		if _, exists := registry.byID[theme.ID]; exists {
			return nil, fmt.Errorf("duplicate theme ID: %q", theme.ID)
		}

		registry.themes = append(registry.themes, theme)
		registry.byID[theme.ID] = theme
	}

	return registry, nil
}

func (r *ThemeRegistry) All() []Theme {
	return append([]Theme(nil), r.themes...)
}

func (r *ThemeRegistry) Get(id string) (Theme, bool) {
	theme, ok := r.byID[id]
	return theme, ok
}

func (r *ThemeRegistry) Exists(id string) bool {
	_, ok := r.byID[id]
	return ok
}

// ResolveTheme gets the theme specified. If it doesn't exist, it falls back to default theme.
// If the default theme is invalid, it falls back to built-in "kanagawa-lotus"
func ResolveTheme(id string) Theme {
	themes := Get().Themes
	if theme, ok := themes.Get(id); ok {
		return theme
	}
	if theme, ok := themes.Get(Get().Site.DefaultTheme); ok {
		return theme
	}
	theme, _ := themes.Get("kanagawa-lotus") // fallback
	return theme
}
