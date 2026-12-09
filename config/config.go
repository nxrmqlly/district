package config

import (
	"fmt"
	"os"
	"time"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Site         `toml:"site"`
	Session      `toml:"session"`
	Registration `toml:"registration"`
	Feed         `toml:"feed"`
	Workers      `toml:"workers"`
	Rendering    `toml:"rendering"`

	Themes *ThemeRegistry `toml:"-"`
}

type Rendering struct {
	EnableMarkdown bool `toml:"enable_markdown"`
}

type Feed struct {
	TopWindow      time.Duration `toml:"top_window"`
	TopGravity     float64       `toml:"top_gravity"`
	TopOffset      float64       `toml:"top_offset"`
	TopScoreFactor float64       `toml:"top_score_factor"`
}

type Site struct {
	Name                 string `toml:"name"`
	Description          string `toml:"description"`
	DefaultTheme         string `toml:"default_theme"`
	ExcludeBuiltinThemes bool   `toml:"exclude_builtin_themes"`
}

type Session struct {
	Secure   bool          `toml:"secure"`
	Lifetime time.Duration `toml:"lifetime"`
}

type Registration struct {
	Enabled            bool `toml:"enabled"`
	RequireEmailVerify bool `toml:"require_email_verify"`
	InviteOnly         bool `toml:"invite_only"`
}

type Workers struct {
	Karma int `toml:"karma"`
}

var instance *Config

// Get provides global access to application config
func Get() *Config {
	if instance == nil {
		panic("Get called before initialization")
	}
	return instance
}

// MustLoad reads the config.toml file and globally initializes a Config.
// Panics on os errors or unparsable config
func MustLoad() {
	// config.toml
	data, err := os.ReadFile("config.toml")
	if err != nil {
		panic(fmt.Sprintf("unable to read config file: %v", err))
	}
	cfg := &Config{}
	if _, err := toml.Decode(string(data), cfg); err != nil {
		panic(fmt.Sprintf("error parsing config: %v", err))
	}

	var builtin []Theme
	if cfg.ExcludeBuiltinThemes {
		builtin = []Theme{}
	} else {
		builtin = builtinThemes()
	}

	tr, err := BuildThemeRegistry("./themes", builtin)
	if err != nil {
		panic(fmt.Sprintf("can't process themes: %v", err))
	}

	if !tr.Exists(cfg.DefaultTheme) {
		panic(fmt.Sprintf("unknown default theme: %q", cfg.DefaultTheme))
	}

	cfg.Themes = tr
	instance = cfg
}

// MustEnv asserts that all required environment vars are set.
// Panics on missing environment vars.
func MustEnv(required ...string) {
	var missing []string
	for _, key := range required {
		if _, ok := os.LookupEnv(key); !ok {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		panic(fmt.Sprintf("missing env values: %v", missing))
	}
}
