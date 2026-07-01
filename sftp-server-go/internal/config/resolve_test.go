package config_test

import (
	"testing"

	"github.com/ken/sftp-server-go/internal/config"
)

func TestResolveConfigPath_flagOverridesEnvAndDefault(t *testing.T) {
	t.Setenv("SFTP_CONFIG", "/env/config.yaml")

	if got := config.ResolveConfigPath("/flag/config.yaml"); got != "/flag/config.yaml" {
		t.Errorf("flag path = %q, want /flag/config.yaml", got)
	}
	if got := config.ResolveConfigPath(""); got != "/env/config.yaml" {
		t.Errorf("env path = %q, want /env/config.yaml", got)
	}
}

func TestResolveConfigPath_defaultsToLocalConfig(t *testing.T) {
	t.Setenv("SFTP_CONFIG", "")

	if got := config.ResolveConfigPath(""); got != "./config.yaml" {
		t.Errorf("default path = %q, want ./config.yaml", got)
	}
}
