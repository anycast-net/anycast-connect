package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Token         string `yaml:"token"`
	RendezvousURL string `yaml:"rendezvous_url"`
	Expose        string `yaml:"expose"`
	Name          string `yaml:"name"`
	DiscoverURL   string `yaml:"discover_url"`
}

const DefaultDiscoverURL = "https://agents.anycast.com/api/agents/discover"

func configDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".any")
}

func ConfigPath() string {
	return filepath.Join(configDir(), "config.yaml")
}

// Load resolves config from file → env → flags (flags applied by caller after Load).
func Load() *Config {
	cfg := &Config{
		DiscoverURL: DefaultDiscoverURL,
	}

	// 1. Config file (lowest priority)
	data, err := os.ReadFile(ConfigPath())
	if err == nil {
		_ = yaml.Unmarshal(data, cfg)
	}

	// 2. Environment variables (override file)
	if v := os.Getenv("ANY_TOKEN"); v != "" {
		cfg.Token = v
	}
	if v := os.Getenv("ANY_RENDEZVOUS_URL"); v != "" {
		cfg.RendezvousURL = v
	}
	if v := os.Getenv("ANY_EXPOSE"); v != "" {
		cfg.Expose = v
	}
	if v := os.Getenv("ANY_NAME"); v != "" {
		cfg.Name = v
	}
	if v := os.Getenv("ANY_DISCOVER_URL"); v != "" {
		cfg.DiscoverURL = v
	}

	return cfg
}

// ApplyFlags overrides config with non-empty flag values (highest priority).
func (c *Config) ApplyFlags(token, expose, name, rendezvousURL, discoverURL string) {
	if token != "" {
		c.Token = token
	}
	if expose != "" {
		c.Expose = expose
	}
	if name != "" {
		c.Name = name
	}
	if rendezvousURL != "" {
		c.RendezvousURL = rendezvousURL
	}
	if discoverURL != "" {
		c.DiscoverURL = discoverURL
	}
}

func (c *Config) Validate() error {
	if c.Token == "" {
		return fmt.Errorf("token is required (set --token, ANY_TOKEN, or token in %s)", ConfigPath())
	}
	if c.Expose == "" {
		return fmt.Errorf("expose is required (set --expose, ANY_EXPOSE, or expose in %s)", ConfigPath())
	}
	return nil
}
