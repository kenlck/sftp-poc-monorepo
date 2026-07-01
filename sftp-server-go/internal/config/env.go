package config

import (
	"fmt"
	"os"
	"regexp"
)

var envVarPattern = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

func expandEnvVars(value string) (string, error) {
	var missing []string
	expanded := envVarPattern.ReplaceAllStringFunc(value, func(match string) string {
		name := envVarPattern.FindStringSubmatch(match)[1]
		if val, ok := os.LookupEnv(name); ok {
			return val
		}
		missing = append(missing, name)
		return match
	})
	if len(missing) > 0 {
		return "", fmt.Errorf("config: missing environment variable(s): %v", missing)
	}
	return expanded, nil
}

func applyEnvOverrides(cfg *Config) {
	if listen := os.Getenv("SFTP_LISTEN"); listen != "" {
		cfg.Listen = listen
	}
}

func resolveUserSecrets(users []User) ([]User, error) {
	resolved := make([]User, len(users))
	for i, u := range users {
		resolved[i] = u
		if u.Password != "" {
			password, err := expandEnvVars(u.Password)
			if err != nil {
				return nil, fmt.Errorf("user %q password: %w", u.Username, err)
			}
			resolved[i].Password = password
		}
	}
	return resolved, nil
}
