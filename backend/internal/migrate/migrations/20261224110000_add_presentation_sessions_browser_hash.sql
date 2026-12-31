-- +goose Up
-- browser_hash is the hash of the cookie that ties a disclosure to the browser
-- that started it (internal/browserbind). A row without one, started before
-- this column, matches no browser.
ALTER TABLE presentation_sessions ADD COLUMN browser_hash BYTEA;

-- +goose Down
ALTER TABLE presentation_sessions DROP COLUMN browser_hash;
