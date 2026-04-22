package storage

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repo is the PostgreSQL-backed repository used by handlers and the poller.
type Repo struct {
	pool *pgxpool.Pool
}

// NewRepo creates a Repo backed by the given connection pool.
func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

// Ping verifies connectivity to the database.
func (r *Repo) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

// -----------------------------------------------------------------------------
// Keywords
// -----------------------------------------------------------------------------

// ListKeywords returns all keywords ordered by creation time (newest first).
func (r *Repo) ListKeywords(ctx context.Context) ([]Keyword, error) {
	const q = `
        SELECT id, value, created_at
        FROM keywords
        ORDER BY created_at DESC, id DESC`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("storage: list keywords: %w", err)
	}
	defer rows.Close()

	out := make([]Keyword, 0)
	for rows.Next() {
		var k Keyword
		if err := rows.Scan(&k.ID, &k.Value, &k.CreatedAt); err != nil {
			return nil, fmt.Errorf("storage: scan keyword: %w", err)
		}
		out = append(out, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("storage: iterate keywords: %w", err)
	}
	return out, nil
}

// AddKeyword inserts a keyword; returns ErrDuplicate on unique violation.
func (r *Repo) AddKeyword(ctx context.Context, value string) (Keyword, error) {
	const q = `
        INSERT INTO keywords (value)
        VALUES ($1)
        RETURNING id, value, created_at`
	var k Keyword
	err := r.pool.QueryRow(ctx, q, value).Scan(&k.ID, &k.Value, &k.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Keyword{}, ErrDuplicate
		}
		return Keyword{}, fmt.Errorf("storage: add keyword: %w", err)
	}
	return k, nil
}

// DeleteKeyword removes a keyword by id; returns ErrNotFound if no row matched.
func (r *Repo) DeleteKeyword(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM keywords WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("storage: delete keyword: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// KeywordValues returns the raw string values of all keywords (used by the matcher).
func (r *Repo) KeywordValues(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT value::text FROM keywords`)
	if err != nil {
		return nil, fmt.Errorf("storage: keyword values: %w", err)
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("storage: scan keyword value: %w", err)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// -----------------------------------------------------------------------------
// Matches
// -----------------------------------------------------------------------------

// InsertMatch writes a match; duplicates (same log_index + domain + keyword)
// are silently ignored so repolling is idempotent.
func (r *Repo) InsertMatch(ctx context.Context, m NewMatch) error {
	const q = `
        INSERT INTO matched_certificates
            (log_index, domain, issuer, not_before, not_after, matched_keyword)
        VALUES ($1, $2, $3, $4, $5, $6)
        ON CONFLICT ON CONSTRAINT matched_certificates_dedupe DO NOTHING`
	var notBefore, notAfter any
	if !m.NotBefore.IsZero() {
		notBefore = m.NotBefore
	}
	if !m.NotAfter.IsZero() {
		notAfter = m.NotAfter
	}
	if _, err := r.pool.Exec(ctx, q, m.LogIndex, m.Domain, m.Issuer, notBefore, notAfter, m.MatchedKeyword); err != nil {
		return fmt.Errorf("storage: insert match: %w", err)
	}
	return nil
}

// ListMatchesOpts configures ListMatches pagination and filtering.
type ListMatchesOpts struct {
	Limit  int
	Offset int
	Query  string
}

// ListMatches returns a page of matches and the total row count.
func (r *Repo) ListMatches(ctx context.Context, opts ListMatchesOpts) ([]Match, int, error) {
	if opts.Limit <= 0 || opts.Limit > 500 {
		opts.Limit = 50
	}
	if opts.Offset < 0 {
		opts.Offset = 0
	}

	where := ""
	args := []any{}
	if opts.Query != "" {
		where = "WHERE domain ILIKE $1 OR matched_keyword ILIKE $1 OR issuer ILIKE $1"
		args = append(args, "%"+opts.Query+"%")
	}

	var total int
	countQuery := "SELECT COUNT(*) FROM matched_certificates " + where
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("storage: count matches: %w", err)
	}

	listQuery := fmt.Sprintf(`
        SELECT id, log_index, domain, issuer,
               COALESCE(not_before, 'epoch'::timestamptz), COALESCE(not_after, 'epoch'::timestamptz),
               matched_keyword, observed_at
        FROM matched_certificates
        %s
        ORDER BY observed_at DESC, id DESC
        LIMIT $%d OFFSET $%d`, where, len(args)+1, len(args)+2)
	args = append(args, opts.Limit, opts.Offset)

	rows, err := r.pool.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("storage: list matches: %w", err)
	}
	defer rows.Close()

	out := make([]Match, 0, opts.Limit)
	for rows.Next() {
		var m Match
		if err := rows.Scan(
			&m.ID, &m.LogIndex, &m.Domain, &m.Issuer,
			&m.NotBefore, &m.NotAfter, &m.MatchedKeyword, &m.ObservedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("storage: scan match: %w", err)
		}
		out = append(out, m)
	}
	return out, total, rows.Err()
}

// StreamMatchesCSV writes all matches as CSV to w. Rows are streamed to avoid
// loading the full result set into memory.
func (r *Repo) StreamMatchesCSV(ctx context.Context, w io.Writer) error {
	const q = `
        SELECT id, log_index, domain, issuer, not_before, not_after,
               matched_keyword, observed_at
        FROM matched_certificates
        ORDER BY observed_at DESC, id DESC`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return fmt.Errorf("storage: stream matches: %w", err)
	}
	defer rows.Close()

	writer := csv.NewWriter(w)
	defer writer.Flush()

	if err := writer.Write([]string{
		"id", "log_index", "domain", "issuer",
		"not_before", "not_after", "matched_keyword", "observed_at",
	}); err != nil {
		return fmt.Errorf("storage: write csv header: %w", err)
	}

	for rows.Next() {
		var (
			id, logIndex            int64
			domain, issuer, keyword string
			notBefore, notAfter     *time.Time
			observedAt              time.Time
		)
		if err := rows.Scan(&id, &logIndex, &domain, &issuer, &notBefore, &notAfter, &keyword, &observedAt); err != nil {
			return fmt.Errorf("storage: scan match for csv: %w", err)
		}
		nb := ""
		if notBefore != nil {
			nb = notBefore.UTC().Format(time.RFC3339)
		}
		na := ""
		if notAfter != nil {
			na = notAfter.UTC().Format(time.RFC3339)
		}
		if err := writer.Write([]string{
			strconv.FormatInt(id, 10),
			strconv.FormatInt(logIndex, 10),
			domain, issuer, nb, na, keyword,
			observedAt.UTC().Format(time.RFC3339),
		}); err != nil {
			return fmt.Errorf("storage: write csv row: %w", err)
		}
	}
	return rows.Err()
}

// -----------------------------------------------------------------------------
// Monitor state
// -----------------------------------------------------------------------------

// UpdateMonitorState persists the latest poller cycle outcome.
func (r *Repo) UpdateMonitorState(ctx context.Context, s MonitorState) error {
	const q = `
        UPDATE monitor_state SET
            last_tree_size       = COALESCE($1, last_tree_size),
            last_cycle_at        = $2,
            last_cycle_processed = $3,
            last_cycle_matched   = $4,
            last_error           = $5
        WHERE id = 1`
	var lastErr any
	if s.LastError != nil {
		lastErr = *s.LastError
	}
	var treeSize any
	if s.LastTreeSize != nil {
		treeSize = *s.LastTreeSize
	}
	var cycleAt any
	if s.LastCycleAt != nil {
		cycleAt = *s.LastCycleAt
	}
	if _, err := r.pool.Exec(ctx, q, treeSize, cycleAt, s.LastCycleProcessed, s.LastCycleMatched, lastErr); err != nil {
		return fmt.Errorf("storage: update monitor state: %w", err)
	}
	return nil
}

// GetMonitorState loads the current monitor row, creating it if absent.
func (r *Repo) GetMonitorState(ctx context.Context) (MonitorState, error) {
	const q = `
        SELECT last_tree_size, last_cycle_at, last_cycle_processed,
               last_cycle_matched, last_error
        FROM monitor_state WHERE id = 1`
	var s MonitorState
	var treeSize *int64
	var cycleAt *time.Time
	var lastErr *string
	err := r.pool.QueryRow(ctx, q).Scan(&treeSize, &cycleAt, &s.LastCycleProcessed, &s.LastCycleMatched, &lastErr)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return s, nil
		}
		return s, fmt.Errorf("storage: get monitor state: %w", err)
	}
	s.LastTreeSize = treeSize
	s.LastCycleAt = cycleAt
	s.LastError = lastErr
	return s, nil
}

// GetStatus combines monitor state with total counts for the status endpoint.
func (r *Repo) GetStatus(ctx context.Context, active bool) (Status, error) {
	state, err := r.GetMonitorState(ctx)
	if err != nil {
		return Status{}, err
	}

	var kwCount, matchCount int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM keywords`).Scan(&kwCount); err != nil {
		return Status{}, fmt.Errorf("storage: count keywords: %w", err)
	}
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM matched_certificates`).Scan(&matchCount); err != nil {
		return Status{}, fmt.Errorf("storage: count matches: %w", err)
	}

	return Status{
		Active:             active,
		LastTreeSize:       state.LastTreeSize,
		LastCycleAt:        state.LastCycleAt,
		LastCycleProcessed: state.LastCycleProcessed,
		LastCycleMatched:   state.LastCycleMatched,
		LastError:          state.LastError,
		KeywordsCount:      kwCount,
		MatchesCount:       matchCount,
	}, nil
}
