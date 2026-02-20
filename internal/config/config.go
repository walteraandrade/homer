package config

import (
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	Projects []ProjectConfig `toml:"projects"`
	Narrator NarratorConfig  `toml:"narrator"`
}

type ProjectConfig struct {
	Path string `toml:"path"`
	Name string `toml:"name"`
}

type NarratorConfig struct {
	Provider string `toml:"provider"`
	APIKey   string `toml:"api_key"`
	Model    string `toml:"model"`
}

func (c Config) HasProjects() bool {
	return len(c.Projects) > 0
}

func HomerDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".homer")
}

func ConfigPath() string {
	return filepath.Join(HomerDir(), "config.toml")
}

func DBPath() string {
	return filepath.Join(HomerDir(), "homer.db")
}

func Defaults() Config {
	return Config{
		Narrator: NarratorConfig{
			Provider: "openrouter",
			Model:    "anthropic/claude-3.5-sonnet",
		},
	}
}

// legacyConfig for backward-compat with old [project] single-project format.
type legacyConfig struct {
	Project  ProjectConfig  `toml:"project"`
	Narrator NarratorConfig `toml:"narrator"`
}

func Load() (Config, error) {
	cfg := Defaults()

	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}

	if err := toml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}

	// Backward compat: migrate old [project] → [[projects]]
	if len(cfg.Projects) == 0 {
		var legacy legacyConfig
		if err := toml.Unmarshal(data, &legacy); err == nil && legacy.Project.Path != "" {
			cfg.Projects = []ProjectConfig{legacy.Project}
		}
	}

	applyEnvOverrides(&cfg)

	for i := range cfg.Projects {
		cfg.Projects[i].Path = ExpandHome(cfg.Projects[i].Path)
	}

	return cfg, nil
}

func Save(cfg Config) error {
	if err := os.MkdirAll(HomerDir(), 0755); err != nil {
		return err
	}

	data, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(ConfigPath(), data, 0600)
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("HOMER_API_KEY"); v != "" {
		cfg.Narrator.APIKey = v
	}
	if v := os.Getenv("HOMER_PROJECT_PATH"); v != "" {
		if len(cfg.Projects) == 0 {
			cfg.Projects = append(cfg.Projects, ProjectConfig{})
		}
		cfg.Projects[0].Path = v
	}
}

func ExpandHome(path string) string {
	if len(path) == 0 || path[0] != '~' {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[1:])
}
