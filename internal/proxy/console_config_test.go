package proxy

import (
	"strings"
	"testing"

	"github.com/JLugagne/claudeproxy/internal/proxy/config"
)

func TestKeyHintRedactsAllButTheEdges(t *testing.T) {
	const key = "sk-or-v1-0123456789abcdef0123456789abcdef"

	got := keyHint(key)

	if strings.Contains(got, key) {
		t.Fatalf("key hint %q contains the whole key", got)
	}
	if !strings.Contains(got, "…") {
		t.Errorf("key hint %q has no ellipsis", got)
	}
	if want := "sk-or-…cdef"; got != want {
		t.Errorf("key hint = %q, want %q", got, want)
	}
	if !strings.HasPrefix(got, key[:6]) || !strings.HasSuffix(got, key[len(key)-4:]) {
		t.Errorf("key hint %q does not keep both edges", got)
	}
}

func TestKeyHintMasksShortKeys(t *testing.T) {
	const key = "short-key"

	got := keyHint(key)

	if len([]rune(got)) != len([]rune(key)) || strings.Trim(got, "•") != "" {
		t.Errorf("key hint = %q, want only bullets", got)
	}
}

func TestProviderInfosMapsRedactedKeyHints(t *testing.T) {
	infos := providerInfos(map[string]config.Provider{
		"openrouter": {BaseURL: "https://openrouter.ai/api", Auth: "bearer", APIKey: "sk-or-v1-0123456789abcdef0123456789abcdef"},
		"anthropic":  {BaseURL: "https://api.anthropic.com", Auth: "passthrough"},
	})

	if len(infos) != 2 || infos[0].Name != "anthropic" || infos[1].Name != "openrouter" {
		t.Fatalf("provider infos = %+v", infos)
	}
	if infos[0].KeyPresent || infos[0].KeyHint != "" {
		t.Errorf("anthropic = %+v, want no key", infos[0])
	}
	if !infos[1].KeyPresent || infos[1].KeyHint != "sk-or-…cdef" {
		t.Errorf("openrouter = %+v, want a redacted key hint", infos[1])
	}
}
