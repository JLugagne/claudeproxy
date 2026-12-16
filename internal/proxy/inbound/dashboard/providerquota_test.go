package dashboard_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JLugagne/claudeproxy/internal/proxy/domain"
	"github.com/JLugagne/claudeproxy/internal/proxy/domain/usecases/usageuc"
	"github.com/JLugagne/claudeproxy/internal/proxy/inbound/dashboard"
)

type quotaSource []domain.ProviderQuota

func (q quotaSource) Snapshot() []domain.ProviderQuota { return q }

func getProviderQuotas(t *testing.T, source dashboard.ProviderQuotaSource) map[string]any {
	t.Helper()
	cfg := dashboard.Config{Queries: unusedQueries{}, ProviderQuotas: source}
	rec := httptest.NewRecorder()
	dashboard.NewHandler(cfg).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, dashboard.Prefix+"/api/provider-quotas", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestProviderQuotasEmptyWithoutSource(t *testing.T) {
	body := getProviderQuotas(t, nil)
	if providers, ok := body["providers"].([]any); !ok || len(providers) != 0 {
		t.Fatalf("providers = %#v, want empty array", body["providers"])
	}
}

func TestProviderQuotasExposesRatioAndError(t *testing.T) {
	limit, used := 50.0, 12.5
	body := getProviderQuotas(t, quotaSource{{
		Provider:  "openrouter",
		Kind:      "openrouter",
		FetchedAt: time.Date(2026, 11, 11, 10, 0, 0, 0, time.UTC),
		Error:     "boom",
		Gauges:    []domain.QuotaGauge{{Label: "Budget", Unit: "USD", Used: &used, Limit: &limit}},
	}})
	provider := body["providers"].([]any)[0].(map[string]any)
	gauge := provider["gauges"].([]any)[0].(map[string]any)
	if gauge["ratio"] != 0.25 || provider["error"] != "boom" || provider["provider"] != "openrouter" {
		t.Fatalf("provider = %#v", provider)
	}
}

type unusedQueries struct{ usageuc.MetricsQueries }
