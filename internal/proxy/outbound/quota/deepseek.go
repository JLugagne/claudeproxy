package quota

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/JLugagne/claudeproxy/internal/proxy/domain"
)

type deepSeek struct {
	endpoint string
	key      string
	client   *http.Client
}

type deepSeekBalance struct {
	BalanceInfos []struct {
		Currency     string `json:"currency"`
		TotalBalance string `json:"total_balance"`
	} `json:"balance_infos"`
}

func (d *deepSeek) Fetch(ctx context.Context) ([]domain.QuotaGauge, error) {
	var body deepSeekBalance
	if err := getJSON(ctx, d.client, d.endpoint, d.key, nil, &body); err != nil {
		return nil, err
	}
	if len(body.BalanceInfos) == 0 {
		return nil, errors.Join(ErrNoData, errors.New("balance_infos is empty"))
	}
	gauges := make([]domain.QuotaGauge, 0, len(body.BalanceInfos))
	for _, info := range body.BalanceInfos {
		total, err := strconv.ParseFloat(info.TotalBalance, 64)
		if err != nil {
			return nil, errors.Join(fmt.Errorf("total_balance %q", info.TotalBalance), err)
		}
		gauges = append(gauges, domain.QuotaGauge{Label: "Balance", Unit: info.Currency, Remaining: &total})
	}
	return gauges, nil
}
