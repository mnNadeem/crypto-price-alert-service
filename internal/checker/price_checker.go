package checker

import (
	"context"
	"log"
	"time"

	alertlogic "github.com/dev/price-tracker/internal/alert"
	"github.com/dev/price-tracker/internal/model"
	"github.com/dev/price-tracker/internal/repository"
	"github.com/dev/price-tracker/internal/worker"
	"github.com/dev/price-tracker/pkg/coingecko"
)

type PriceChecker struct {
	repo        *repository.AlertRepository
	coingecko   *coingecko.Client
	pool        *worker.Pool
	interval    time.Duration
	uniqueCoins func([]model.Alert) []string
}

func NewPriceChecker(
	repo *repository.AlertRepository,
	coingeckoClient *coingecko.Client,
	workerCount int,
	interval time.Duration,
) *PriceChecker {
	return &PriceChecker{
		repo:        repo,
		coingecko:   coingeckoClient,
		pool:        worker.NewPool(workerCount),
		interval:    interval,
		uniqueCoins: uniqueCoinIDs,
	}
}

func (c *PriceChecker) Start(ctx context.Context) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	c.runOnce(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.runOnce(ctx)
		}
	}
}

func (c *PriceChecker) runOnce(ctx context.Context) {
	alerts, err := c.repo.ListActive(ctx)
	if err != nil {
		log.Printf("price checker: list active alerts: %v", err)
		return
	}
	if len(alerts) == 0 {
		return
	}

	prices, err := c.coingecko.FetchPrices(ctx, c.uniqueCoins(alerts))
	if err != nil {
		log.Printf("price checker: fetch prices: %v", err)
		return
	}

	alertByID := make(map[uint]model.Alert, len(alerts))
	jobs := make([]worker.Job, 0, len(alerts))
	for _, alert := range alerts {
		alertByID[alert.ID] = alert
		jobs = append(jobs, worker.Job{AlertID: alert.ID, Coin: alert.Coin})
	}

	now := time.Now().UTC()
	results := c.pool.Process(ctx, jobs, func(ctx context.Context, job worker.Job) worker.Result {
		alert := alertByID[job.AlertID]
		price, ok := prices[alert.Coin]
		if !ok {
			return worker.Result{AlertID: job.AlertID, Err: nil}
		}
		if !alertlogic.ShouldTrigger(alert, price) {
			return worker.Result{AlertID: job.AlertID}
		}
		if err := c.repo.MarkTriggered(ctx, alert.ID, now); err != nil {
			return worker.Result{AlertID: job.AlertID, Err: err}
		}
		return worker.Result{AlertID: job.AlertID, Triggered: true}
	})

	for _, result := range results {
		if result.Err != nil {
			log.Printf("price checker: mark alert %d triggered: %v", result.AlertID, result.Err)
		}
	}
}

func uniqueCoinIDs(alerts []model.Alert) []string {
	seen := make(map[string]struct{})
	ids := make([]string, 0)
	for _, alert := range alerts {
		if _, ok := seen[alert.Coin]; ok {
			continue
		}
		seen[alert.Coin] = struct{}{}
		ids = append(ids, alert.Coin)
	}
	return ids
}
