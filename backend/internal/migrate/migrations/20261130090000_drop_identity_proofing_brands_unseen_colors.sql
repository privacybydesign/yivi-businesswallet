-- +goose Up
-- A brand keeps only the colours a person sees in the mail, on the hosted page
-- and in the Idem app; these barely show, or only on the result screens, and
-- stay the org theme's.
ALTER TABLE identity_proofing_brands
    DROP COLUMN accent_color,
    DROP COLUMN border_color,
    DROP COLUMN success_color,
    DROP COLUMN warning_color,
    DROP COLUMN error_color;

-- +goose Down
ALTER TABLE identity_proofing_brands
    ADD COLUMN accent_color  TEXT CHECK (accent_color ~ '^#[0-9a-fA-F]{6}$'),
    ADD COLUMN border_color  TEXT CHECK (border_color ~ '^#[0-9a-fA-F]{6}$'),
    ADD COLUMN success_color TEXT CHECK (success_color ~ '^#[0-9a-fA-F]{6}$'),
    ADD COLUMN warning_color TEXT CHECK (warning_color ~ '^#[0-9a-fA-F]{6}$'),
    ADD COLUMN error_color   TEXT CHECK (error_color ~ '^#[0-9a-fA-F]{6}$');
