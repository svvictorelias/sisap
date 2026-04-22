// Package storage provides PostgreSQL-backed persistence for keywords,
// matched certificates, and monitor state.
package storage

import "time"

// Keyword is a user-defined string matched against certificate CN/SAN values.
type Keyword struct {
	ID        int       `json:"id"`
	Value     string    `json:"value"`
	CreatedAt time.Time `json:"createdAt"`
}

// Match is a certificate observation whose CN or a SAN contains a monitored keyword.
type Match struct {
	ID             int64     `json:"id"`
	LogIndex       int64     `json:"logIndex"`
	Domain         string    `json:"domain"`
	Issuer         string    `json:"issuer"`
	NotBefore      time.Time `json:"notBefore"`
	NotAfter       time.Time `json:"notAfter"`
	MatchedKeyword string    `json:"matchedKeyword"`
	ObservedAt     time.Time `json:"observedAt"`
}

// NewMatch is the input shape when inserting a match.
type NewMatch struct {
	LogIndex       int64
	Domain         string
	Issuer         string
	NotBefore      time.Time
	NotAfter       time.Time
	MatchedKeyword string
}

// MonitorState captures the most recent poller cycle outcome.
type MonitorState struct {
	LastTreeSize       *int64     `json:"lastTreeSize,omitempty"`
	LastCycleAt        *time.Time `json:"lastCycleAt,omitempty"`
	LastCycleProcessed int        `json:"lastCycleProcessed"`
	LastCycleMatched   int        `json:"lastCycleMatched"`
	LastError          *string    `json:"lastError,omitempty"`
}

// Status aggregates MonitorState with counters used by the UI status banner.
type Status struct {
	Active             bool       `json:"active"`
	LastTreeSize       *int64     `json:"lastTreeSize,omitempty"`
	LastCycleAt        *time.Time `json:"lastCycleAt,omitempty"`
	LastCycleProcessed int        `json:"lastCycleProcessed"`
	LastCycleMatched   int        `json:"lastCycleMatched"`
	LastError          *string    `json:"lastError,omitempty"`
	KeywordsCount      int        `json:"keywordsCount"`
	MatchesCount       int        `json:"matchesCount"`
}
