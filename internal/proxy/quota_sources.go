package proxy

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/JLugagne/claudeproxy/internal/proxy/app"
	"github.com/JLugagne/claudeproxy/internal/proxy/config"
	"github.com/JLugagne/claudeproxy/internal/proxy/outbound/quota"
)

func buildQuotaSources(providers map[string]config.Provider) ([]app.QuotaSource, error) {
	names := make([]string, 0, len(providers))
	for name, p := range providers {
		if p.Quota.Type != "" {
			names = append(names, name)
		}
	}
	sort.Strings(names)

	client := &http.Client{Timeout: 20 * time.Second}
	sources := make([]app.QuotaSource, 0, len(names))
	for _, name := range names {
		p := providers[name]
		if p.Quota.Refresh < config.MinQuotaRefresh {
			return nil, fmt.Errorf("provider %q: quota refresh %s is below the %s minimum", name, p.Quota.Refresh, config.MinQuotaRefresh)
		}
		fetcher, err := quota.New(quota.Config{Kind: p.Quota.Type, BaseURL: p.Quota.BaseURL, APIKey: p.APIKey, AccountID: p.Quota.AccountID, Client: client})
		if err != nil {
			return nil, errors.Join(fmt.Errorf("provider %q: quota", name), err)
		}
		sources = append(sources, app.QuotaSource{Provider: name, Kind: p.Quota.Type, Fetcher: fetcher, Every: p.Quota.Refresh})
	}
	return sources, nil
}
