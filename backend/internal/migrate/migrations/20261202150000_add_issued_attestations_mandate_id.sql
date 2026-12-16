-- +goose Up
-- The mandate an EU-PoA was issued from, so it is revoked when the mandate ends (rb-poa-pox §9.8).
ALTER TABLE issued_attestations ADD COLUMN mandate_id UUID REFERENCES mandates (id) ON DELETE SET NULL;
CREATE INDEX idx_issued_attestations_mandate_id ON issued_attestations (mandate_id);

-- +goose Down
DROP INDEX idx_issued_attestations_mandate_id;
ALTER TABLE issued_attestations DROP COLUMN mandate_id;
