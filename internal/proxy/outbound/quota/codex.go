package quota

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/JLugagne/claudeproxy/internal/proxy/domain"
)

type codex struct {
	endpoint  string
	key       string
	accountID string
	client    *http.Client
}

type codexWindow struct {
	UsedPercent        float64         `json:"used_percent"`
	LimitWindowSeconds int64           `json:"limit_window_seconds"`
	ResetAfterSeconds  *int64          `json:"reset_after_seconds"`
	ResetAt            json.RawMessage `json:"reset_at"`
}

type codexWindows struct {
	Primary   *codexWindow `json:"primary_window"`
	Secondary *codexWindow `json:"secondary_window"`
}

type codexUsage struct {
	codexWindows
	RateLimit *codexWindows `json:"rate_limit"`
}

func (c *codex) Fetch(ctx context.Context) ([]domain.QuotaGauge, error) {
	var body codexUsage
	headers := http.Header{}
	if c.accountID != "" {
		headers.Set("ChatGPT-Account-Id", c.accountID)
	}
	if err := getJSON(ctx, c.client, c.endpoint, c.key, headers, &body); err != nil {
		return nil, err
	}
	windows := body.codexWindows
	if windows.Primary == nil && windows.Secondary == nil && body.RateLimit != nil {
		windows = *body.RateLimit
	}

	var gauges []domain.QuotaGauge
	for _, window := range []*codexWindow{windows.Primary, windows.Secondary} {
		if window != nil {
			gauges = append(gauges, window.gauge(time.Now()))
		}
	}
	if len(gauges) == 0 {
		return nil, errors.Join(ErrNoData, errors.New("no primary or secondary window"))
	}
	return gauges, nil
}

func (w codexWindow) gauge(now time.Time) domain.QuotaGauge {
	used := w.UsedPercent
	gauge := domain.QuotaGauge{
		Label:     windowLabel(w.LimitWindowSeconds),
		Unit:      "%",
		Used:      &used,
		Limit:     new(100.0),
		Remaining: new(max(100-used, 0)),
	}
	switch {
	case parseResetAt(w.ResetAt) != nil:
		gauge.ResetsAt = *parseResetAt(w.ResetAt)
	case w.ResetAfterSeconds != nil:
		gauge.ResetsAt = now.Add(time.Duration(*w.ResetAfterSeconds) * time.Second)
	}
	return gauge
}

func windowLabel(seconds int64) string {
	switch {
	case seconds <= 0:
		return "Window"
	case seconds == 7*24*3600:
		return "Weekly window"
	case seconds%3600 == 0:
		return fmt.Sprintf("%dh window", seconds/3600)
	default:
		return fmt.Sprintf("%dmin window", seconds/60)
	}
}

func parseResetAt(raw json.RawMessage) *time.Time {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		if parsed, err := time.Parse(time.RFC3339, text); err == nil {
			return &parsed
		}
		raw = json.RawMessage(text)
	}
	number, err := strconv.ParseFloat(string(raw), 64)
	if err != nil || number <= 0 {
		return nil
	}
	var parsed time.Time
	if number > 1e12 {
		parsed = time.UnixMilli(int64(number))
	} else {
		parsed = time.Unix(int64(number), 0)
	}
	return &parsed
}
