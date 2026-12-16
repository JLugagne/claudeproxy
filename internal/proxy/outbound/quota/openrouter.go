package quota

import (
	"context"
	"net/http"
	"time"

	"github.com/JLugagne/claudeproxy/internal/proxy/domain"
)

type openRouter struct {
	endpoint string
	key      string
	client   *http.Client
}

type openRouterBudget struct {
	LimitUSD      float64 `json:"limit_usd"`
	SpendUSD      float64 `json:"spend_usd"`
	RemainingUSD  float64 `json:"remaining_usd"`
	ResetInterval *string `json:"reset_interval"`
	ResetsAt      *string `json:"resets_at"`
}

type openRouterKey struct {
	Data struct {
		Limit           *float64          `json:"limit"`
		LimitRemaining  *float64          `json:"limit_remaining"`
		LimitReset      *string           `json:"limit_reset"`
		UsageDaily      float64           `json:"usage_daily"`
		UsageMonthly    float64           `json:"usage_monthly"`
		EffectiveBudget *openRouterBudget `json:"effective_budget"`
	} `json:"data"`
}

func (o *openRouter) Fetch(ctx context.Context) ([]domain.QuotaGauge, error) {
	var body openRouterKey
	if err := getJSON(ctx, o.client, o.endpoint, o.key, nil, &body); err != nil {
		return nil, err
	}
	data := body.Data

	var gauges []domain.QuotaGauge
	switch {
	case data.EffectiveBudget != nil:
		budget := data.EffectiveBudget
		gauge := domain.QuotaGauge{
			Label:     "Budget · " + intervalLabel(budget.ResetInterval),
			Unit:      "USD",
			Used:      &budget.SpendUSD,
			Limit:     &budget.LimitUSD,
			Remaining: &budget.RemainingUSD,
		}
		if budget.ResetsAt != nil {
			gauge.ResetsAt, _ = time.Parse(time.RFC3339, *budget.ResetsAt)
		}
		gauges = append(gauges, gauge)
	case data.Limit != nil:
		gauge := domain.QuotaGauge{
			Label:     "Key limit · " + intervalLabel(data.LimitReset),
			Unit:      "USD",
			Limit:     data.Limit,
			Remaining: data.LimitRemaining,
		}
		if data.LimitRemaining != nil {
			gauge.Used = new(*data.Limit - *data.LimitRemaining)
		}
		gauges = append(gauges, gauge)
	default:
		gauges = append(gauges, domain.QuotaGauge{Label: "Spent this month", Unit: "USD", Used: &data.UsageMonthly})
	}
	gauges = append(gauges, domain.QuotaGauge{Label: "Spent today", Unit: "USD", Used: &data.UsageDaily})
	return gauges, nil
}

func intervalLabel(interval *string) string {
	if interval == nil || *interval == "" {
		return "lifetime"
	}
	return *interval
}
