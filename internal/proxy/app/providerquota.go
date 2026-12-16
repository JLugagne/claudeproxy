package app

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/JLugagne/claudeproxy/internal/proxy/domain"
)

const fetchTimeout = 15 * time.Second

// QuotaSource is one provider account to poll.
type QuotaSource struct {
	Provider string
	Kind     string
	Fetcher  domain.ProviderQuotaFetcher
	// Every is the refresh period; it must be positive.
	Every time.Duration
}

// ProviderQuotaPoller refreshes provider quotas in the background and serves
// the latest state. It is safe for concurrent use.
type ProviderQuotaPoller struct {
	sources []QuotaSource
	now     func() time.Time

	mu     sync.RWMutex
	states map[string]domain.ProviderQuota
}

// NewProviderQuotaPoller returns a poller for sources. now is the clock and
// defaults to time.Now.
func NewProviderQuotaPoller(sources []QuotaSource, now func() time.Time) *ProviderQuotaPoller {
	if now == nil {
		now = time.Now
	}
	states := make(map[string]domain.ProviderQuota, len(sources))
	for _, source := range sources {
		states[source.Provider] = domain.ProviderQuota{Provider: source.Provider, Kind: source.Kind}
	}
	return &ProviderQuotaPoller{sources: sources, now: now, states: states}
}

// Run polls every source, immediately and then every source's period, and
// returns once ctx is done and every polling goroutine has stopped.
func (p *ProviderQuotaPoller) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for _, source := range p.sources {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p.poll(ctx, source)
		}()
	}
	wg.Wait()
}

// Snapshot returns the latest state of every source, sorted by provider name.
// Gauge slices are shared with the poller and must not be modified.
func (p *ProviderQuotaPoller) Snapshot() []domain.ProviderQuota {
	p.mu.RLock()
	out := make([]domain.ProviderQuota, 0, len(p.states))
	for _, state := range p.states {
		out = append(out, state)
	}
	p.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].Provider < out[j].Provider })
	return out
}

func (p *ProviderQuotaPoller) poll(ctx context.Context, source QuotaSource) {
	ticker := time.NewTicker(source.Every)
	defer ticker.Stop()
	for {
		p.refresh(ctx, source)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (p *ProviderQuotaPoller) refresh(ctx context.Context, source QuotaSource) {
	fetchCtx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	gauges, err := source.Fetcher.Fetch(fetchCtx)
	if ctx.Err() != nil {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	state := p.states[source.Provider]
	state.FetchedAt = p.now()
	if err != nil {
		state.Error = err.Error()
	} else {
		state.Error = ""
		state.Gauges = gauges
	}
	p.states[source.Provider] = state
}
