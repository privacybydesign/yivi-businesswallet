-- +goose Up
-- An org's brands: one per customer it white-labels for. A request may wear
-- one (identity_proofing_requests.brand_id) over the org's branding, and a
-- flow may name one its requests wear by default
-- (identity_proofing_flow_settings.brand_id). Each field left NULL falls
-- back. A brand holds only the colours a person sees in the mail, on the
-- hosted page and in the Idem app. Removing a brand leaves its requests and
-- flows on the org's branding.
CREATE DOMAIN identity_proofing_hex_color AS TEXT CHECK (VALUE ~ '^#[0-9a-fA-F]{6}$');

CREATE TABLE identity_proofing_brands
(
    id                UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    organization_id   UUID        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    display_name      TEXT        NOT NULL CHECK (btrim(display_name) <> ''),
    support_contact   TEXT CHECK (btrim(support_contact) <> ''),
    privacy_url       TEXT CHECK (privacy_url ~ '^https://'),
    primary_color     identity_proofing_hex_color,
    header_color      identity_proofing_hex_color,
    text_color        identity_proofing_hex_color,
    surface_color     identity_proofing_hex_color,
    link_color        identity_proofing_hex_color,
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

ALTER TABLE identity_proofing_flow_settings
    ADD COLUMN brand_id UUID REFERENCES identity_proofing_brands (id) ON DELETE SET NULL;

-- A flow no longer holds its own branding: each one becomes a brand of the
-- same fields, the flow's default, worn by the external requests on it still
-- kept, so nothing looks different. A brand needs a name: a flow that set none
-- signed with the org's.
ALTER TABLE identity_proofing_brands ADD COLUMN moved_from_flow_id TEXT;

INSERT INTO identity_proofing_brands
    (organization_id, display_name, support_contact, privacy_url, primary_color, logo_bytes, logo_content_type,
     created_at, updated_at, moved_from_flow_id)
SELECT fb.organization_id, COALESCE(fb.display_name, s.display_name, o.name), fb.support_contact, fb.privacy_url,
       fb.primary_color, fb.logo_bytes, fb.logo_content_type, fb.created_at, fb.updated_at, fb.flow_id
FROM identity_proofing_flow_branding fb
         JOIN organizations o ON o.id = fb.organization_id
         LEFT JOIN identity_proofing_settings s ON s.organization_id = fb.organization_id;

INSERT INTO identity_proofing_flow_settings (organization_id, flow_id, brand_id)
SELECT organization_id, moved_from_flow_id, id
FROM identity_proofing_brands
WHERE moved_from_flow_id IS NOT NULL
ON CONFLICT (organization_id, flow_id) DO UPDATE SET brand_id = EXCLUDED.brand_id;

UPDATE identity_proofing_requests r
SET brand_id = b.id
FROM identity_proofing_brands b
WHERE b.moved_from_flow_id = r.flow_id
  AND b.organization_id = r.organization_id
  AND r.subject_kind = 'external'
  AND r.brand_id IS NULL
  AND r.purged_at IS NULL;

ALTER TABLE identity_proofing_brands DROP COLUMN moved_from_flow_id;

DROP TABLE identity_proofing_flow_branding;

-- +goose Down
-- The moved brands are not moved back: flows go back to the org's branding.
CREATE TABLE identity_proofing_flow_branding
(
    organization_id   UUID        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    flow_id           TEXT        NOT NULL,
    display_name      TEXT CHECK (btrim(display_name) <> ''),
    primary_color     TEXT CHECK (primary_color ~ '^#[0-9a-fA-F]{6}$'),
    logo_bytes        BYTEA,
    logo_content_type TEXT,
    support_contact   TEXT CHECK (btrim(support_contact) <> ''),
    privacy_url       TEXT CHECK (privacy_url ~ '^https://'),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (organization_id, flow_id),
    CONSTRAINT identity_proofing_flow_branding_logo_check CHECK ((logo_bytes IS NULL) = (logo_content_type IS NULL))
);
ALTER TABLE identity_proofing_flow_settings DROP COLUMN brand_id;
DROP INDEX identity_proofing_requests_brand;
ALTER TABLE identity_proofing_requests DROP COLUMN brand_id;
DROP TABLE identity_proofing_brands;
DROP DOMAIN identity_proofing_hex_color;
