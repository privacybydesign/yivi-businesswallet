-- +goose Up
-- An org's brands: one per customer it white-labels for. A request may wear
-- one (identity_proofing_requests.brand_id) over its flow's and the org's
-- branding. Each field left NULL falls back. Removing a brand leaves its
-- requests on the fallback.
CREATE TABLE identity_proofing_brands
(
    id                UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    organization_id   UUID        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    display_name      TEXT        NOT NULL CHECK (btrim(display_name) <> ''),
    support_contact   TEXT CHECK (btrim(support_contact) <> ''),
    privacy_url       TEXT CHECK (privacy_url ~ '^https://'),
    primary_color     TEXT CHECK (primary_color ~ '^#[0-9a-fA-F]{6}$'),
    accent_color      TEXT CHECK (accent_color ~ '^#[0-9a-fA-F]{6}$'),
    header_color      TEXT CHECK (header_color ~ '^#[0-9a-fA-F]{6}$'),
    text_color        TEXT CHECK (text_color ~ '^#[0-9a-fA-F]{6}$'),
    surface_color     TEXT CHECK (surface_color ~ '^#[0-9a-fA-F]{6}$'),
    border_color      TEXT CHECK (border_color ~ '^#[0-9a-fA-F]{6}$'),
    link_color        TEXT CHECK (link_color ~ '^#[0-9a-fA-F]{6}$'),
    success_color     TEXT CHECK (success_color ~ '^#[0-9a-fA-F]{6}$'),
    warning_color     TEXT CHECK (warning_color ~ '^#[0-9a-fA-F]{6}$'),
    error_color       TEXT CHECK (error_color ~ '^#[0-9a-fA-F]{6}$'),
    font_family       TEXT CHECK (btrim(font_family) <> ''),
    logo_bytes        BYTEA,
    logo_content_type TEXT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT identity_proofing_brands_logo_check CHECK ((logo_bytes IS NULL) = (logo_content_type IS NULL))
);

CREATE INDEX identity_proofing_brands_org ON identity_proofing_brands (organization_id, display_name);

ALTER TABLE identity_proofing_requests
    ADD COLUMN brand_id UUID REFERENCES identity_proofing_brands (id) ON DELETE SET NULL;

CREATE INDEX identity_proofing_requests_brand ON identity_proofing_requests (brand_id) WHERE brand_id IS NOT NULL;

-- +goose Down
DROP INDEX identity_proofing_requests_brand;
ALTER TABLE identity_proofing_requests DROP COLUMN brand_id;
DROP TABLE identity_proofing_brands;
