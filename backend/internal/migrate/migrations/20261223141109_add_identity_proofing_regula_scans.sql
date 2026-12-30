-- +goose Up
-- Document scans taken on the wallet's own scan page and read by a self-hosted
-- Regula DocReader, which keeps nothing itself: the transaction a page uploads
-- to, and its sealed result until the proofing request has taken it.
CREATE TABLE identity_proofing_regula_scans
(
    id           TEXT PRIMARY KEY,
    locale       TEXT        NOT NULL,
    options      JSONB       NOT NULL,
    state        TEXT        NOT NULL DEFAULT 'pending'
        CHECK (state IN ('pending', 'completed', 'failed')),
    attempts     INTEGER     NOT NULL DEFAULT 0,
    failure_code TEXT        NOT NULL DEFAULT '',
    result_id    TEXT        NOT NULL DEFAULT '',
    result       BYTEA,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at   TIMESTAMPTZ NOT NULL
);

CREATE INDEX identity_proofing_regula_scans_expires_idx
    ON identity_proofing_regula_scans (expires_at);

-- +goose Down
DROP TABLE identity_proofing_regula_scans;
