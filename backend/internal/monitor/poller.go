// Package monitor drives the CT log polling loop: it fetches a window of
// entries on a schedule, runs keyword matching, persists matches, and updates
// the monitor state table.
package monitor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/sisap/bpm-backend/internal/ct"
	"github.com/sisap/bpm-backend/internal/match"
	"github.com/sisap/bpm-backend/internal/storage"
)

// ctClient captures the subset of *ct.Client methods the poller uses so tests
// can substitute a fake without touching the network.
type ctClient interface {
	GetSTH(ctx context.Context) (*ct.STH, error)
	GetEntries(ctx context.Context, start, end int64) (*ct.GetEntriesResponse, error)
}

// Repo is the persistence surface required by the poller.
type Repo interface {
	KeywordValues(ctx context.Context) ([]string, error)
	InsertMatch(ctx context.Context, m storage.NewMatch) error
	UpdateMonitorState(ctx context.Context, s storage.MonitorState) error
}

// Config tunes the polling behavior.
type Config struct {
	PollInterval   time.Duration
	BatchSize      int
	RequestTimeout time.Duration
}

// Poller coordinates one CT polling loop.
type Poller struct {
	cfg    Config
	client ctClient
	repo   Repo
	log    *slog.Logger

	running atomic.Bool
	cycleID atomic.Uint64
}

// New builds a Poller. Returns a ready-to-run instance; call Run to start.
func New(cfg Config, client ctClient, repo Repo, logger *slog.Logger) *Poller {
	if logger == nil {
		logger = slog.Default()
	}
	return &Poller{
		cfg:    cfg,
		client: client,
		repo:   repo,
		log:    logger.With("component", "monitor"),
	}
}

// Running reports whether a cycle has run successfully recently. Used by the
// /status endpoint to show the active indicator.
func (p *Poller) Running() bool {
	return p.running.Load()
}

// Run blocks until ctx is canceled. It performs an initial cycle immediately
// and then on each tick of the configured interval.
func (p *Poller) Run(ctx context.Context) {
	log := p.log
	log.Info("poller started",
		"interval", p.cfg.PollInterval.String(),
		"batch_size", p.cfg.BatchSize)

	ticker := time.NewTicker(p.cfg.PollInterval)
	defer ticker.Stop()

	p.runOnce(ctx)
	for {
		select {
		case <-ctx.Done():
			log.Info("poller stopped")
			p.running.Store(false)
			return
		case <-ticker.C:
			p.runOnce(ctx)
		}
	}
}

// runOnce performs a single poll → match → persist cycle.
func (p *Poller) runOnce(ctx context.Context) {
	cycleID := p.cycleID.Add(1)
	log := p.log.With("cycle_id", cycleID)
	start := time.Now()

	processed, matched, treeSize, err := p.cycle(ctx, log)
	cycleAt := time.Now()

	state := storage.MonitorState{
		LastCycleAt:        &cycleAt,
		LastCycleProcessed: processed,
		LastCycleMatched:   matched,
	}
	if treeSize >= 0 {
		ts := treeSize
		state.LastTreeSize = &ts
	}
	if err != nil {
		msg := err.Error()
		state.LastError = &msg
		p.running.Store(false)
		log.Error("cycle failed", "err", err, "duration", time.Since(start).String())
	} else {
		p.running.Store(true)
		log.Info("cycle ok",
			"cert_count", processed,
			"matched", matched,
			"tree_size", treeSize,
			"duration", time.Since(start).String())
	}

	// Best-effort state update; log but don't crash on failure.
	if err := p.repo.UpdateMonitorState(ctx, state); err != nil {
		log.Error("update monitor state", "err", err)
	}
}

func (p *Poller) cycle(ctx context.Context, log *slog.Logger) (processed, matched int, treeSize int64, err error) {
	treeSize = -1

	reqCtx, cancel := context.WithTimeout(ctx, p.cfg.RequestTimeout)
	defer cancel()

	keywords, err := p.repo.KeywordValues(reqCtx)
	if err != nil {
		return 0, 0, treeSize, fmt.Errorf("load keywords: %w", err)
	}
	matcher := match.New(keywords)
	if matcher.Empty() {
		log.Debug("no keywords configured; skipping fetch")
		return 0, 0, treeSize, nil
	}

	sth, err := p.client.GetSTH(reqCtx)
	if err != nil {
		return 0, 0, treeSize, fmt.Errorf("get-sth: %w", err)
	}
	treeSize = sth.TreeSize
	if sth.TreeSize == 0 {
		return 0, 0, treeSize, nil
	}

	end := sth.TreeSize - 1
	start := end - int64(p.cfg.BatchSize) + 1
	if start < 0 {
		start = 0
	}

	entries, err := p.client.GetEntries(reqCtx, start, end)
	if err != nil {
		return 0, 0, treeSize, fmt.Errorf("get-entries: %w", err)
	}

	for i, raw := range entries.Entries {
		index := start + int64(i)
		processed++

		parsed, perr := ct.ParseEntry(index, raw)
		if perr != nil {
			log.Debug("skip entry", "index", index, "err", perr)
			continue
		}
		hits := matcher.Match(parsed.CommonName, parsed.DNSNames)
		for _, h := range hits {
			if err := p.repo.InsertMatch(ctx, storage.NewMatch{
				LogIndex:       parsed.LogIndex,
				Domain:         h.Domain,
				Issuer:         parsed.Issuer,
				NotBefore:      parsed.NotBefore,
				NotAfter:       parsed.NotAfter,
				MatchedKeyword: h.Keyword,
			}); err != nil {
				if errors.Is(ctx.Err(), context.Canceled) {
					return processed, matched, treeSize, ctx.Err()
				}
				log.Warn("persist match failed", "index", index, "err", err)
				continue
			}
			matched++
		}
	}
	return processed, matched, treeSize, nil
}
