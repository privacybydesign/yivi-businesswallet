-- +goose Up
-- yivi_browser_hash is which browser started the request's Yivi disclosure (NULL
-- when the organisation's own server did): no other browser can start one while
-- it runs.
ALTER TABLE identity_proofing_requests
    ADD COLUMN yivi_browser_hash BYTEA;

-- One already running has no browser to go on with: it is started again.
UPDATE identity_proofing_requests SET yivi_transaction_id = NULL WHERE yivi_transaction_id IS NOT NULL;

-- +goose Down
ALTER TABLE identity_proofing_requests
    DROP COLUMN yivi_browser_hash;
