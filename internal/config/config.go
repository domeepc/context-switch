package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const configFileName = ".context-switch.yaml"

type Context struct {
	Name string            `yaml:"name"`
	Vars map[string]string `yaml:"vars"`
}

type Config struct {
	Contexts []Context `yaml:"contexts"`
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not determine home directory: %w", err)
	}
	return filepath.Join(home, configFileName), nil
}

func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &Config{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("could not read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("could not parse config file: %w", err)
	}
	return &cfg, nil
}

func Save(cfg *Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("could not serialize config: %w", err)
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("could not write config file: %w", err)
	}
	return nil
}

func (cfg *Config) FindContext(name string) (*Context, int) {
	for i, ctx := range cfg.Contexts {
		if ctx.Name == name {
			return &cfg.Contexts[i], i
		}
	}
	return nil, -1
}

func (cfg *Config) AddContext(ctx Context) error {
	if existing, _ := cfg.FindContext(ctx.Name); existing != nil {
		return fmt.Errorf("context %q already exists", ctx.Name)
	}
	cfg.Contexts = append(cfg.Contexts, ctx)
	return nil
}

// UpdateContext merges vars into the named context: existing keys are overwritten,
// new keys are added, and variables not listed in vars are left unchanged.
func (cfg *Config) UpdateContext(name string, vars map[string]string) error {
	existing, idx := cfg.FindContext(name)
	if idx == -1 {
		return fmt.Errorf("context %q not found", name)
	}
	if existing.Vars == nil {
		existing.Vars = make(map[string]string)
	}
	for k, v := range vars {
		existing.Vars[k] = v
	}
	return nil
}

func (cfg *Config) DeleteContext(name string) error {
	_, idx := cfg.FindContext(name)
	if idx == -1 {
		return fmt.Errorf("context %q not found", name)
	}
	cfg.Contexts = append(cfg.Contexts[:idx], cfg.Contexts[idx+1:]...)
	return nil
}
