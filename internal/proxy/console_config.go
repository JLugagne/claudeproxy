package proxy

import (
	"sort"
	"strings"

	"github.com/JLugagne/claudeproxy/internal/proxy/config"
	"github.com/JLugagne/claudeproxy/internal/proxy/inbound/dashboard"
)

// providerInfos turns the provider configuration into the redacted view the
// console shows: names, endpoints and a hint that identifies each API key
// without revealing it.
func providerInfos(providers map[string]config.Provider) []dashboard.ProviderInfo {
	names := make([]string, 0, len(providers))
	for name := range providers {
		names = append(names, name)
	}
	sort.Strings(names)

	infos := make([]dashboard.ProviderInfo, 0, len(names))
	for _, name := range names {
		provider := providers[name]
		infos = append(infos, dashboard.ProviderInfo{
			Name:       name,
			BaseURL:    provider.BaseURL,
			Auth:       provider.Auth,
			KeyPresent: provider.APIKey != "",
			KeyHint:    keyHint(provider.APIKey),
		})
	}
	return infos
}

// routeInfos keeps the configured order: the first match wins.
func routeInfos(routes []config.Route) []dashboard.RouteInfo {
	infos := make([]dashboard.RouteInfo, 0, len(routes))
	for _, route := range routes {
		infos = append(infos, dashboard.RouteInfo{
			Match:    route.Match,
			Regex:    route.Regex,
			Provider: route.Provider,
			Model:    route.Model,
		})
	}
	return infos
}

// keyHint identifies a configured API key without revealing it: its first
// six characters, an ellipsis and its last four. Keys too short for that split
// to leave most of the value hidden are masked entirely.
func keyHint(key string) string {
	if key == "" {
		return ""
	}
	runes := []rune(key)
	const prefix, suffix = 6, 4
	if len(runes) < 20 {
		return strings.Repeat("•", len(runes))
	}
	return string(runes[:prefix]) + "…" + string(runes[len(runes)-suffix:])
}
