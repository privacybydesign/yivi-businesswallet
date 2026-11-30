-- +goose Up
-- A flow no longer holds its own branding: it may name one of the org's brands
-- as its default, which a request on it wears unless it names another. Each
-- flow's own branding becomes a brand of the same fields, the flow's default,
-- and the external requests on it that are still kept wear it, so nothing
-- looks different.
ALTER TABLE identity_proofing_flow_settings
    ADD COLUMN brand_id UUID REFERENCES identity_proofing_brands (id) ON DELETE SET NULL;

ALTER TABLE identity_proofing_brands ADD COLUMN moved_from_flow_id TEXT;

-- A brand needs a name: a flow that set none signed with the org's.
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
-- The moved brands stay brands; flows go back to the org's branding.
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
