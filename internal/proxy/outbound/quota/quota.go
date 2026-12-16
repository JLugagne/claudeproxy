// Package quota fetches account quota and balance figures from the providers
// that expose them over HTTP.
package quota

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/JLugagne/claudeproxy/internal/proxy/domain"
)

// Supported provider kinds.
const (
	KindOpenRouter = "openrouter"
	KindDeepSeek   = "deepseek"
	KindCodex      = "codex"
)

var (
	// ErrUnknownKind is returned by New for a kind that has no fetcher.
	ErrUnknownKind = errors.New("unknown quota provider kind")
	// ErrMissingKey is returned by New when no API key is configured.
	ErrMissingKey = errors.New("quota fetching needs an api_key")
	// ErrUnexpectedStatus is returned by Fetch when the provider answers with a non-200 status.
	ErrUnexpectedStatus = errors.New("unexpected quota response status")
	// ErrNoData is returned by Fetch when the response holds no usable figure.
	ErrNoData = errors.New("quota response holds no figure")
)

const maxResponseBytes = 1 << 20

// Config selects and configures a fetcher. BaseURL is optional and defaults to
// the provider's public API. Client defaults to http.DefaultClient. AccountID
// is the ChatGPT account id, only used by KindCodex, where it is optional.
type Config struct {
	Kind      string
	BaseURL   string
	APIKey    string
	AccountID string
	Client    *http.Client
}

// Kinds lists the supported provider kinds, sorted.
func Kinds() []string {
	kinds := []string{KindOpenRouter, KindDeepSeek, KindCodex}
	slices.Sort(kinds)
	return kinds
}

// New returns the fetcher for cfg.Kind. It returns ErrUnknownKind for an
// unsupported kind, ErrMissingKey without an API key, or the URL parse error
// for a malformed BaseURL.
func New(cfg Config) (domain.ProviderQuotaFetcher, error) {
	if cfg.APIKey == "" {
		return nil, ErrMissingKey
	}
	client := cfg.Client
	if client == nil {
		client = http.DefaultClient
	}
	var defaultBase string
	switch cfg.Kind {
	case KindOpenRouter:
		defaultBase = "https://openrouter.ai/api"
	case KindDeepSeek:
		defaultBase = "https://api.deepseek.com"
	case KindCodex:
		defaultBase = "https://chatgpt.com/backend-api"
	default:
		return nil, errors.Join(ErrUnknownKind, fmt.Errorf("kind %q, supported: %s", cfg.Kind, strings.Join(Kinds(), ", ")))
	}
	base := cfg.BaseURL
	if base == "" {
		base = defaultBase
	}
	if _, err := url.ParseRequestURI(base); err != nil {
		return nil, errors.Join(errors.New("quota base_url"), err)
	}
	base = strings.TrimRight(base, "/")

	switch cfg.Kind {
	case KindOpenRouter:
		return &openRouter{endpoint: base + "/v1/key", key: cfg.APIKey, client: client}, nil
	case KindCodex:
		return &codex{endpoint: base + "/wham/usage", key: cfg.APIKey, accountID: cfg.AccountID, client: client}, nil
	default:
		return &deepSeek{endpoint: base + "/user/balance", key: cfg.APIKey, client: client}, nil
	}
}

func getJSON(ctx context.Context, client *http.Client, endpoint, key string, extra http.Header, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	for name, values := range extra {
		req.Header[name] = values
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxResponseBytes))
		return errors.Join(ErrUnexpectedStatus, fmt.Errorf("status %d", resp.StatusCode))
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(out); err != nil {
		return errors.Join(errors.New("decode quota response"), err)
	}
	return nil
}
