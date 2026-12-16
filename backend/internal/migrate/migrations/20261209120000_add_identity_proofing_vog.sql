-- +goose Up
-- Whether the subject uploads their VOG (Verklaring Omtrent het Gedrag) after
-- the identity check: per flow, and on each request as its flow had it at
-- send. vog_ciphertext is what was kept of it (the issue date and the
-- screening codes), sealed, and cleared when the request is purged.
ALTER TABLE identity_proofing_flow_settings
    ADD COLUMN vog TEXT NOT NULL DEFAULT 'off' CHECK (vog IN ('off', 'required'));

ALTER TABLE identity_proofing_requests
    ADD COLUMN vog            TEXT NOT NULL DEFAULT 'off' CHECK (vog IN ('off', 'required')),
    ADD COLUMN vog_ciphertext BYTEA,
    ADD COLUMN vog_added_at   TIMESTAMPTZ;

ALTER TABLE identity_proofing_requests
    DROP CONSTRAINT identity_proofing_requests_purged_check,
    ADD CONSTRAINT identity_proofing_requests_purged_check CHECK (
        purged_at IS NULL OR (
            subject_name = '' AND subject_email = ''
            AND proofed_name_ciphertext IS NULL AND proofed_name_purge_after IS NULL
            AND expected_birth_date_ciphertext IS NULL
            AND reference_photo_ciphertext IS NULL AND reference_photo_mime IS NULL
            AND data_export_until IS NULL AND redirect_url IS NULL
            AND yivi_transaction_id IS NULL AND identity_match_key IS NULL
            AND address_ciphertext IS NULL AND employment_ciphertext IS NULL
            AND registered_address_ciphertext IS NULL
            AND document_scan_transaction_id IS NULL
            AND vog_ciphertext IS NULL));

-- +goose Down
ALTER TABLE identity_proofing_requests
    DROP CONSTRAINT identity_proofing_requests_purged_check,
    ADD CONSTRAINT identity_proofing_requests_purged_check CHECK (
        purged_at IS NULL OR (
            subject_name = '' AND subject_email = ''
            AND proofed_name_ciphertext IS NULL AND proofed_name_purge_after IS NULL
            AND expected_birth_date_ciphertext IS NULL
            AND reference_photo_ciphertext IS NULL AND reference_photo_mime IS NULL
            AND data_export_until IS NULL AND redirect_url IS NULL
            AND yivi_transaction_id IS NULL AND identity_match_key IS NULL
            AND address_ciphertext IS NULL AND employment_ciphertext IS NULL
            AND registered_address_ciphertext IS NULL
            AND document_scan_transaction_id IS NULL));

ALTER TABLE identity_proofing_requests
    DROP COLUMN vog_added_at,
    DROP COLUMN vog_ciphertext,
    DROP COLUMN vog;

ALTER TABLE identity_proofing_flow_settings DROP COLUMN vog;
