package quota_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JLugagne/claudeproxy/internal/proxy/outbound/quota"
)

func serve(t *testing.T, path, body string, status int) (*httptest.Server, *http.Request) {
	t.Helper()
	var got http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = *r.Clone(context.Background())
		if r.URL.Path != path {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &got
}

func TestOpenRouterBudget(t *testing.T) {
	srv, req := serve(t, "/v1/key", `{"data":{"usage_daily":1.5,"usage_monthly":9,"limit":100,"limit_remaining":74.5,
		"effective_budget":{"limit_usd":50,"spend_usd":32.5,"remaining_usd":17.5,"reset_interval":"weekly","resets_at":"2026-10-12T00:00:00.000Z"}}}`, 200)
	fetcher, err := quota.New(quota.Config{Kind: quota.KindOpenRouter, BaseURL: srv.URL, APIKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	gauges, err := fetcher.Fetch(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if req.Header.Get("Authorization") != "Bearer k" {
		t.Fatalf("authorization = %q", req.Header.Get("Authorization"))
	}
	if len(gauges) != 2 {
		t.Fatalf("gauges = %d, want 2", len(gauges))
	}
	budget := gauges[0]
	if budget.Label != "Budget · weekly" || *budget.Limit != 50 || *budget.Used != 32.5 || *budget.Remaining != 17.5 {
		t.Fatalf("budget = %+v", budget)
	}
	if !budget.ResetsAt.Equal(time.Date(2026, 10, 12, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("resets at = %v", budget.ResetsAt)
	}
	if *gauges[1].Used != 1.5 || gauges[1].Limit != nil {
		t.Fatalf("today = %+v", gauges[1])
	}
}

func TestOpenRouterKeyLimit(t *testing.T) {
	srv, _ := serve(t, "/v1/key", `{"data":{"usage_daily":0,"usage_monthly":25.5,"limit":100,"limit_remaining":74.5,"limit_reset":"monthly"}}`, 200)
	fetcher, _ := quota.New(quota.Config{Kind: quota.KindOpenRouter, BaseURL: srv.URL, APIKey: "k"})
	gauges, err := fetcher.Fetch(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if gauges[0].Label != "Key limit · monthly" || *gauges[0].Used != 25.5 {
		t.Fatalf("gauge = %+v", gauges[0])
	}
}

func TestOpenRouterUnlimited(t *testing.T) {
	srv, _ := serve(t, "/v1/key", `{"data":{"usage_daily":2,"usage_monthly":30,"limit":null,"limit_remaining":null,"effective_budget":null}}`, 200)
	fetcher, _ := quota.New(quota.Config{Kind: quota.KindOpenRouter, BaseURL: srv.URL, APIKey: "k"})
	gauges, err := fetcher.Fetch(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if gauges[0].Label != "Spent this month" || *gauges[0].Used != 30 || gauges[0].Limit != nil {
		t.Fatalf("gauge = %+v", gauges[0])
	}
}

func TestDeepSeekBalance(t *testing.T) {
	srv, _ := serve(t, "/user/balance", `{"is_available":true,"balance_infos":[{"currency":"CNY","total_balance":"110.00","granted_balance":"10.00","topped_up_balance":"100.00"}]}`, 200)
	fetcher, err := quota.New(quota.Config{Kind: quota.KindDeepSeek, BaseURL: srv.URL + "/", APIKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	gauges, err := fetcher.Fetch(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(gauges) != 1 || gauges[0].Unit != "CNY" || *gauges[0].Remaining != 110 {
		t.Fatalf("gauges = %+v", gauges)
	}
}

func TestDeepSeekEmpty(t *testing.T) {
	srv, _ := serve(t, "/user/balance", `{"is_available":false,"balance_infos":[]}`, 200)
	fetcher, _ := quota.New(quota.Config{Kind: quota.KindDeepSeek, BaseURL: srv.URL, APIKey: "k"})
	if _, err := fetcher.Fetch(t.Context()); !errors.Is(err, quota.ErrNoData) {
		t.Fatalf("err = %v, want ErrNoData", err)
	}
}

func TestCodexWindows(t *testing.T) {
	srv, req := serve(t, "/wham/usage", `{"plan_type":"team","primary_window":{"used_percent":74,"limit_window_seconds":18000,"reset_after_seconds":6198,"reset_at":1790000000},
		"secondary_window":{"used_percent":27.5,"limit_window_seconds":604800,"reset_at":"2026-11-18T00:00:00Z"}}`, 200)
	fetcher, err := quota.New(quota.Config{Kind: quota.KindCodex, BaseURL: srv.URL, APIKey: "tok", AccountID: "acct"})
	if err != nil {
		t.Fatal(err)
	}
	gauges, err := fetcher.Fetch(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if req.Header.Get("Authorization") != "Bearer tok" || req.Header.Get("ChatGPT-Account-Id") != "acct" {
		t.Fatalf("headers = %v", req.Header)
	}
	if len(gauges) != 2 || gauges[0].Label != "5h window" || *gauges[0].Used != 74 || *gauges[0].Remaining != 26 {
		t.Fatalf("gauges = %+v", gauges)
	}
	if !gauges[0].ResetsAt.Equal(time.Unix(1790000000, 0)) {
		t.Fatalf("epoch reset = %v", gauges[0].ResetsAt)
	}
	if gauges[1].Label != "Weekly window" || !gauges[1].ResetsAt.Equal(time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("weekly = %+v", gauges[1])
	}
	if ratio, ok := gauges[1].Ratio(); !ok || ratio != 0.275 {
		t.Fatalf("ratio = %v, %v", ratio, ok)
	}
}

func TestCodexNestedWeeklyOnlyWindowFallsBackToResetAfter(t *testing.T) {
	srv, _ := serve(t, "/wham/usage", `{"rate_limit":{"allowed":true,"primary_window":{"used_percent":10,"limit_window_seconds":604800,"reset_after_seconds":3600},"secondary_window":null}}`, 200)
	fetcher, _ := quota.New(quota.Config{Kind: quota.KindCodex, BaseURL: srv.URL, APIKey: "tok"})
	gauges, err := fetcher.Fetch(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(gauges) != 1 || gauges[0].Label != "Weekly window" || time.Until(gauges[0].ResetsAt) < 50*time.Minute {
		t.Fatalf("gauges = %+v", gauges)
	}
}

func TestCodexWithoutWindows(t *testing.T) {
	srv, _ := serve(t, "/wham/usage", `{"plan_type":"free"}`, 200)
	fetcher, _ := quota.New(quota.Config{Kind: quota.KindCodex, BaseURL: srv.URL, APIKey: "tok"})
	if _, err := fetcher.Fetch(t.Context()); !errors.Is(err, quota.ErrNoData) {
		t.Fatalf("err = %v, want ErrNoData", err)
	}
}

func TestFetchUnexpectedStatus(t *testing.T) {
	srv, _ := serve(t, "/v1/key", `{"error":"nope"}`, 401)
	fetcher, _ := quota.New(quota.Config{Kind: quota.KindOpenRouter, BaseURL: srv.URL, APIKey: "k"})
	if _, err := fetcher.Fetch(t.Context()); !errors.Is(err, quota.ErrUnexpectedStatus) {
		t.Fatalf("err = %v, want ErrUnexpectedStatus", err)
	}
}

func TestNewRejects(t *testing.T) {
	if _, err := quota.New(quota.Config{Kind: "nope", APIKey: "k"}); !errors.Is(err, quota.ErrUnknownKind) {
		t.Fatalf("unknown kind: err = %v", err)
	}
	if _, err := quota.New(quota.Config{Kind: quota.KindOpenRouter}); !errors.Is(err, quota.ErrMissingKey) {
		t.Fatalf("missing key: err = %v", err)
	}
	if _, err := quota.New(quota.Config{Kind: quota.KindOpenRouter, APIKey: "k", BaseURL: "::bad"}); err == nil {
		t.Fatal("malformed base url accepted")
	}
}
