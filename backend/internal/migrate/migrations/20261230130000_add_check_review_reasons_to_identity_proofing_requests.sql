-- +goose Up
-- check_review_reasons is every reason the engine sent the identity check to
-- review: [{code, fields, comparedWith, score}], never the values read. NULL
-- for a check that never was, and for one from before this column.
-- review_reason is the Verzekeringsbericht's.
ALTER TABLE identity_proofing_requests
    ADD COLUMN check_review_reasons JSONB;

-- +goose Down
ALTER TABLE identity_proofing_requests
    DROP COLUMN check_review_reasons;
