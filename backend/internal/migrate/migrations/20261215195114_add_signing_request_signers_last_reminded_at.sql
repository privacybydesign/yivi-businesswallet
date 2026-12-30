-- +goose Up
-- When a signer was last sent a reminder by the request's creator or an admin.
-- It is what spaces reminders out: the next one is refused until the cooldown
-- has passed. Null for a signer who was never reminded.
ALTER TABLE signing_request_signers ADD COLUMN last_reminded_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE signing_request_signers DROP COLUMN last_reminded_at;
