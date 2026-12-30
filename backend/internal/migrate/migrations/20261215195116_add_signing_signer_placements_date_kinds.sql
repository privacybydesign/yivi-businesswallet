-- +goose Up
-- A signer may now also have the moment they signed written into the document:
-- `date` draws the day, `datetime` the day and the time. A signer has at most one
-- of the two, wherever it sits, the same way they have one signature block.
ALTER TABLE signing_signer_placements DROP CONSTRAINT signing_signer_placements_kind_check;
ALTER TABLE signing_signer_placements
    ADD CONSTRAINT signing_signer_placements_kind_check
        CHECK (kind IN ('signature', 'paraph', 'date', 'datetime'));
CREATE UNIQUE INDEX idx_signing_signer_placements_date
    ON signing_signer_placements (signer_id) WHERE kind IN ('date', 'datetime');

-- +goose Down
-- A signing date has no other kind to fall back to.
DELETE FROM signing_signer_placements WHERE kind IN ('date', 'datetime');
DROP INDEX idx_signing_signer_placements_date;
ALTER TABLE signing_signer_placements DROP CONSTRAINT signing_signer_placements_kind_check;
ALTER TABLE signing_signer_placements
    ADD CONSTRAINT signing_signer_placements_kind_check
        CHECK (kind IN ('signature', 'paraph'));
