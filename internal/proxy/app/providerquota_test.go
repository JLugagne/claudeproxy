package app_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JLugagne/claudeproxy/internal/proxy/app"
	"github.com/JLugagne/claudeproxy/internal/proxy/domain"
)

type fetcherFunc func(ctx context.Context) ([]domain.QuotaGauge, error)

func (f fetcherFunc) Fetch(ctx context.Context) ([]domain.QuotaGauge, error) {
	if f == nil {
		panic("fetcherFunc is nil")
	}
	return f(ctx)
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("condition not met in time")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestProviderQuotaPollerKeepsLastGoodReadingOnError(t *testing.T) {
	var calls atomic.Int32
	remaining := 5.0
	fetcher := fetcherFunc(func(context.Context) ([]domain.QuotaGauge, error) {
		if calls.Add(1) == 1 {
			return []domain.QuotaGauge{{Label: "Balance", Remaining: &remaining}}, nil
		}
		return nil, errors.New("boom")
	})
	poller := app.NewProviderQuotaPoller([]app.QuotaSource{{Provider: "b", Kind: "deepseek", Fetcher: fetcher, Every: 10 * time.Millisecond}}, nil)

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { poller.Run(ctx); close(done) }()
	waitFor(t, func() bool { s := poller.Snapshot(); return len(s) == 1 && s[0].Error == "boom" })
	cancel()
	<-done

	state := poller.Snapshot()[0]
	if len(state.Gauges) != 1 || *state.Gauges[0].Remaining != 5 {
		t.Fatalf("gauges = %+v, want the first reading kept", state.Gauges)
	}
	if state.FetchedAt.IsZero() {
		t.Fatal("fetched at not set")
	}
}

func TestProviderQuotaPollerSnapshotBeforeFirstFetchIsSorted(t *testing.T) {
	poller := app.NewProviderQuotaPoller([]app.QuotaSource{{Provider: "z"}, {Provider: "a"}}, nil)
	snapshot := poller.Snapshot()
	if len(snapshot) != 2 || snapshot[0].Provider != "a" || !snapshot[0].FetchedAt.IsZero() {
		t.Fatalf("snapshot = %+v", snapshot)
	}
}

func TestProviderQuotaPollerClearsErrorOnRecovery(t *testing.T) {
	var calls atomic.Int32
	fetcher := fetcherFunc(func(context.Context) ([]domain.QuotaGauge, error) {
		if calls.Add(1) == 1 {
			return nil, errors.New("down")
		}
		return []domain.QuotaGauge{{Label: "ok"}}, nil
	})
	poller := app.NewProviderQuotaPoller([]app.QuotaSource{{Provider: "p", Fetcher: fetcher, Every: 10 * time.Millisecond}}, nil)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go poller.Run(ctx)
	waitFor(t, func() bool { s := poller.Snapshot()[0]; return s.Error == "" && len(s.Gauges) == 1 })
}
