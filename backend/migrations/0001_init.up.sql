-- 0001_init.up.sql
-- Initial schema for the Brand Protection Monitor PoC.

CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE IF NOT EXISTS keywords (
    id         SERIAL PRIMARY KEY,
    value      CITEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS matched_certificates (
    id               BIGSERIAL PRIMARY KEY,
    log_index        BIGINT      NOT NULL,
    domain           TEXT        NOT NULL,
    issuer           TEXT        NOT NULL,
    not_before       TIMESTAMPTZ,
    not_after        TIMESTAMPTZ,
    matched_keyword  TEXT        NOT NULL,
    observed_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT matched_certificates_dedupe
        UNIQUE (log_index, domain, matched_keyword)
);

CREATE INDEX IF NOT EXISTS idx_matched_certificates_observed_at
    ON matched_certificates (observed_at DESC);

CREATE INDEX IF NOT EXISTS idx_matched_certificates_keyword
    ON matched_certificates (matched_keyword);

CREATE TABLE IF NOT EXISTS monitor_state (
    id                    SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    last_tree_size        BIGINT,
    last_cycle_at         TIMESTAMPTZ,
    last_cycle_processed  INTEGER NOT NULL DEFAULT 0,
    last_cycle_matched    INTEGER NOT NULL DEFAULT 0,
    last_error            TEXT
);

INSERT INTO monitor_state (id) VALUES (1)
    ON CONFLICT (id) DO NOTHING;
