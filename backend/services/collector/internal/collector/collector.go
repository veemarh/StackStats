package collector

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"StackStats/services/collector/internal/clients/data"
	"StackStats/services/collector/internal/fetcher"
	"StackStats/services/collector/internal/models"
)

type Collector struct {
	f             *fetcher.Fetcher
	data          *data.Client
	log           *slog.Logger
	pageSize      int
	pagesPerMonth int // 0 = unlimited (until has_more=false)
	fromYear      int
	delay         time.Duration
}

func New(
	f *fetcher.Fetcher,
	dataClient *data.Client,
	log *slog.Logger,
	pageSize, pagesPerMonth, fromYear, delayMs int,
) *Collector {
	if pageSize <= 0 {
		pageSize = 100
	}
	if fromYear < 2008 {
		fromYear = 2019
	}
	if delayMs < 200 {
		delayMs = 1500
	}
	return &Collector{
		f:             f,
		data:          dataClient,
		log:           log,
		pageSize:      pageSize,
		pagesPerMonth: pagesPerMonth,
		fromYear:      fromYear,
		delay:         time.Duration(delayMs) * time.Millisecond,
	}
}

func (c *Collector) RunOnce(ctx context.Context) error {
	return c.Backfill(ctx)
}

func (c *Collector) RunRecent(ctx context.Context) error {
	now := time.Now().UTC()
	from := now.AddDate(0, 0, -7)
	return c.collectRange(ctx, from, now, now.Format("2006-01"))
}

func (c *Collector) Backfill(ctx context.Context) error {
	now := time.Now().UTC()
	start := time.Date(c.fromYear, 1, 1, 0, 0, 0, 0, time.UTC)
	for cursor := start; !cursor.After(now); cursor = cursor.AddDate(0, 1, 0) {
		if err := ctx.Err(); err != nil {
			return err
		}
		from := cursor
		to := cursor.AddDate(0, 1, 0)
		if to.After(now.AddDate(0, 0, 1)) {
			to = now.AddDate(0, 0, 1)
		}
		month := from.Format("2006-01")
		c.log.Info("backfill month", "month", month)
		if err := c.collectRange(ctx, from, to, month); err != nil {
			if errors.Is(err, fetcher.ErrQuotaExhausted) {
				c.log.Error("stopping backfill: daily quota exhausted; restart tomorrow to resume", "month", month)
				return err
			}
			c.log.Error("month collect failed", "month", month, "err", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(c.delay):
		}
	}
	return nil
}

func (c *Collector) collectRange(ctx context.Context, from, to time.Time, month string) error {
	existing, err := c.data.CountQuestions(ctx, from.Unix(), to.Unix())
	if err != nil {
		c.log.Warn("count existing failed, starting from page 1", "month", month, "err", err)
		existing = 0
	}

	// Partial last page => month already fully fetched earlier.
	if existing > 0 && int(existing)%c.pageSize != 0 {
		c.log.Info("month already complete, skipping", "month", month, "existing", existing)
		return nil
	}

	startPage := int(existing)/c.pageSize + 1
	maxPage := c.pagesPerMonth
	unlimited := maxPage <= 0
	if !unlimited && startPage > maxPage {
		c.log.Info("month page limit already reached, skipping", "month", month, "existing", existing, "maxPages", maxPage)
		return nil
	}

	c.log.Info(
		"collect range resume",
		"month", month,
		"existing", existing,
		"startPage", startPage,
		"unlimited", unlimited,
	)

	for page := startPage; unlimited || page <= maxPage; page++ {
		resp, err := c.f.GetQuestionsPage(ctx, page, c.pageSize, from, to)
		if err != nil {
			if errors.Is(err, fetcher.ErrQuotaExhausted) {
				return err
			}
			return fmt.Errorf("page %d: %w", page, err)
		}

		c.log.Info(
			"fetched page",
			"month", month,
			"page", page,
			"items", len(resp.Items),
			"quota", resp.QuotaRemaining,
			"quotaMax", resp.QuotaMax,
			"hasMore", resp.HasMore,
		)

		if len(resp.Items) > 0 {
			if err := c.saveBatch(ctx, resp.Items); err != nil {
				return err
			}
		}

		if resp.QuotaMax > 0 && resp.QuotaRemaining == 0 {
			c.log.Warn("quota reached zero after page", "month", month, "page", page)
			return fetcher.ErrQuotaExhausted
		}
		if !resp.HasMore || len(resp.Items) == 0 {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(c.delay):
		}
	}
	return nil
}

func (c *Collector) saveBatch(ctx context.Context, items []models.Question) error {
	saved, duplicates, err := c.data.SaveQuestionsHTTP(ctx, items)
	if err != nil {
		c.log.Warn("http save failed, trying grpc", "err", err)
		resp, grpcErr := c.data.SaveQuestionsGRPC(ctx, items)
		if grpcErr != nil {
			return grpcErr
		}
		c.log.Info("saved via grpc", "saved", resp.GetSaved(), "duplicates", resp.GetDuplicates())
		return nil
	}
	c.log.Info("saved via http", "saved", saved, "duplicates", duplicates)
	return nil
}

func (c *Collector) Run(ctx context.Context, interval time.Duration, mode string) {
	c.log.Info(
		"collector started",
		"interval", interval.String(),
		"mode", mode,
		"fromYear", c.fromYear,
		"pageSize", c.pageSize,
		"pagesPerMonth", c.pagesPerMonth,
	)

	if mode == "recent" {
		if err := c.RunRecent(ctx); err != nil {
			c.log.Error("collect cycle failed", "err", err)
		}
	} else if err := c.Backfill(ctx); err != nil {
		c.log.Error("collect cycle failed", "err", err)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			c.log.Info("collector stopped")
			return
		case <-ticker.C:
			if err := c.RunRecent(ctx); err != nil {
				c.log.Error("recent collect failed", "err", err)
			}
		}
	}
}
