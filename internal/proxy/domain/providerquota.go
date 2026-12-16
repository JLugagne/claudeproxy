package domain

import (
	"context"
	"time"
)

// QuotaGauge is one figure a provider reports about an account or key: a
// spending cap, a balance or a usage counter. Any of Used, Limit and Remaining
// may be nil when the provider does not report it.
type QuotaGauge struct {
	Label string
	// Unit is a currency code such as "USD", or "requests".
	Unit      string
	Used      *float64
	Limit     *float64
	Remaining *float64
	// ResetsAt is zero when the figure never resets or the provider does not say.
	ResetsAt time.Time
}

// Ratio returns the consumed share of the cap, from 0 to 1. ok is false when
// the gauge has no positive cap to compare against.
func (g QuotaGauge) Ratio() (ratio float64, ok bool) {
	if g.Limit == nil || *g.Limit <= 0 {
		return 0, false
	}
	switch {
	case g.Used != nil:
		return min(max(*g.Used / *g.Limit, 0), 1), true
	case g.Remaining != nil:
		return min(max(1-*g.Remaining / *g.Limit, 0), 1), true
	}
	return 0, false
}

// ProviderQuota is the last quota state fetched for one configured provider.
// Gauges keep the last successful reading while Error describes the latest
// failed refresh; FetchedAt is the time of the latest attempt and is zero
// before the first one completes.
type ProviderQuota struct {
	Provider  string
	Kind      string
	Gauges    []QuotaGauge
	FetchedAt time.Time
	Error     string
}

// ProviderQuotaFetcher reads the quota of one provider account. Fetch must
// honour ctx cancellation and be safe to call repeatedly.
type ProviderQuotaFetcher interface {
	Fetch(ctx context.Context) ([]QuotaGauge, error)
}
