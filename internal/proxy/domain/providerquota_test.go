package domain_test

import (
	"testing"

	"github.com/JLugagne/claudeproxy/internal/proxy/domain"
)

func TestQuotaGaugeRatio(t *testing.T) {
	tests := []struct {
		name   string
		gauge  domain.QuotaGauge
		want   float64
		wantOK bool
	}{
		{"used over limit", domain.QuotaGauge{Used: new(25.0), Limit: new(100.0)}, 0.25, true},
		{"from remaining", domain.QuotaGauge{Remaining: new(75.0), Limit: new(100.0)}, 0.25, true},
		{"overspent clamps", domain.QuotaGauge{Used: new(150.0), Limit: new(100.0)}, 1, true},
		{"no limit", domain.QuotaGauge{Used: new(5.0)}, 0, false},
		{"zero limit", domain.QuotaGauge{Used: new(5.0), Limit: new(0.0)}, 0, false},
		{"limit only", domain.QuotaGauge{Limit: new(10.0)}, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.gauge.Ratio()
			if ok != tt.wantOK || got != tt.want {
				t.Fatalf("Ratio() = %v, %v; want %v, %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
