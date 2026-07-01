package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

const DefaultListen = ":2222"

type Config struct {
	Listen  string   `yaml:"listen"`
	HostKey HostKey  `yaml:"host_key"`
	Users   []User   `yaml:"users"`
}

type HostKey struct {
	Path      string `yaml:"path"`
	Algorithm string `yaml:"algorithm"`
}

type User struct {
	Username       string   `yaml:"username"`
	Password       string   `yaml:"password"`
	RootDir        string   `yaml:"root_dir"`
	AuthorizedKeys []string `yaml:"authorized_keys"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	users, err := resolveUserSecrets(cfg.Users)
	if err != nil {
		return nil, err
	}
	cfg.Users = users

	if cfg.Listen == "" {
		cfg.Listen = DefaultListen
	}
	applyEnvOverrides(&cfg)
	if cfg.HostKey.Algorithm == "" {
		cfg.HostKey.Algorithm = "ed25519"
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	if len(c.Users) == 0 {
		return fmt.Errorf("config: at least one user is required")
	}
	for i, u := range c.Users {
		if u.Username == "" {
			return fmt.Errorf("config: user[%d]: username is required", i)
		}
		if u.RootDir == "" {
			return fmt.Errorf("config: user %q: root_dir is required", u.Username)
		}
		if u.Password == "" && len(u.AuthorizedKeys) == 0 {
			return fmt.Errorf("config: user %q: password or authorized key is required", u.Username)
		}
	}
	if c.HostKey.Path == "" {
		return fmt.Errorf("config: host_key.path is required")
	}
	return nil
}

func ResolveConfigPath(flagPath string) string {
	if flagPath != "" {
		return flagPath
	}
	if env := os.Getenv("SFTP_CONFIG"); env != "" {
		return env
	}
	return "./config.yaml"
}
