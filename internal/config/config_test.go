package config

import "testing"

func TestLoadRequiresAPIToken(t *testing.T) {
	t.Setenv("API_TOKEN", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected an error when API_TOKEN is empty")
	}
}

func TestLoadReadsAPIToken(t *testing.T) {
	t.Setenv("API_TOKEN", "secret")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.APIToken != "secret" {
		t.Errorf("expected token %q, got %q", "secret", cfg.APIToken)
	}
}
