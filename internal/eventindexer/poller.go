package eventindexer

import (
	"context"
	"errors"
	"log"
	"time"
)

type Poller struct {
	source   BlockSource
	store    EventStore
	interval time.Duration
	logger   *log.Logger
}

func NewPoller(source BlockSource, store EventStore, interval time.Duration, logger *log.Logger) *Poller {
	if interval == 0 {
		interval = 3 * time.Second
	}
	if logger == nil {
		logger = log.Default()
	}
	return &Poller{
		source:   source,
		store:    store,
		interval: interval,
		logger:   logger,
	}
}

func (p *Poller) Run(ctx context.Context) error {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		if err := p.IndexOnce(ctx); err != nil {
			p.logger.Printf("indexer cycle failed: %v", err)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (p *Poller) IndexOnce(ctx context.Context) error {
	lastHeight, err := p.store.LastHeight(ctx)
	if err != nil {
		return err
	}
	latestHeight, err := p.source.LatestHeight(ctx)
	if err != nil {
		return err
	}
	if latestHeight <= lastHeight {
		return nil
	}

	for height := lastHeight + 1; height <= latestHeight; height++ {
		events, err := p.source.BlockEvents(ctx, height)
		if err != nil {
			var unavailable HeightUnavailableError
			if errors.As(err, &unavailable) && unavailable.LowestHeight > height {
				p.logger.Printf("skipping pruned heights from %d to %d", height, unavailable.LowestHeight-1)
				if err := p.store.SetLastHeight(ctx, unavailable.LowestHeight-1); err != nil {
					return err
				}
				height = unavailable.LowestHeight - 1
				continue
			}
			return err
		}
		if err := p.store.SaveEvents(ctx, events); err != nil {
			return err
		}
		if err := p.store.SetLastHeight(ctx, height); err != nil {
			return err
		}
		if len(events) > 0 {
			p.logger.Printf("indexed height=%d events=%d", height, len(events))
		}
	}
	return nil
}
