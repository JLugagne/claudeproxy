package config_test

import (
	"testing"

	"github.com/JLugagne/claudeproxy/internal/proxy/config"
)

func TestResolveDefaultsQuotaRefreshAndExpandsBaseURL(t *testing.T) {
	t.Setenv("QUOTA_HOST", "https://example.test")
	cfg, err := config.Config{Providers: map[string]config.Provider{
		"polled": {Quota: config.Quota{Type: "openrouter", BaseURL: "${QUOTA_HOST}/api"}},
		"idle":   {},
	}}.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Providers["polled"].Quota; got.Refresh != config.DefaultQuotaRefresh || got.BaseURL != "https://example.test/api" {
		t.Fatalf("quota = %+v", got)
	}
	if got := cfg.Providers["idle"].Quota.Refresh; got != 0 {
		t.Fatalf("refresh without a type = %v, want 0", got)
	}
}
