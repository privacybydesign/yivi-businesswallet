-- +goose Up
-- Whether the register confirmed the org's KVK number at bootstrap, as opposed
-- to a company declared as the requester stated it. Only a confirmed one holds
-- the ebcore address of its number (qerds.EbcoreAddress).
ALTER TABLE organizations ADD COLUMN kvk_confirmed BOOLEAN NOT NULL DEFAULT false;

-- An org bootstrapped before this column: confirmed when the register's
-- decision on its number was audited as validated.
UPDATE organizations o SET kvk_confirmed = true
WHERE EXISTS (
    SELECT 1 FROM audit_events a
    WHERE a.action = 'kvk.registration_validated'
      AND a.metadata -> 'after' ->> 'kvkNumber' = o.kvk_number
);

-- Each confirmed Dutch org gets its ebcore address as the default: 0106 is the
-- KVK Handelsregister's ISO 6523 code (euid.icds).
UPDATE qerds_addresses SET is_default = false
WHERE is_default AND organization_id IN (
    SELECT id FROM organizations WHERE kvk_confirmed AND euid LIKE 'NLNHR.%'
);
INSERT INTO qerds_addresses (organization_id, address, is_default)
SELECT id, 'ebcore:iso6523:0106:' || kvk_number, true
FROM organizations WHERE kvk_confirmed AND euid LIKE 'NLNHR.%';

-- WE BUILD knows such an org by its ebcore id alone: a saved contact at one of
-- its other addresses, or its original slug address, points at the ebcore id
-- instead, unless the book holds that id already (qerds.RepointContacts).
UPDATE qerds_contacts c SET address = e.address
FROM qerds_addresses e JOIN organizations o ON o.id = e.organization_id
WHERE e.address LIKE 'ebcore:iso6523:%' AND c.address NOT LIKE 'ebcore:iso6523:%'
  AND (lower(c.address) = lower(o.digital_address) OR EXISTS (
      SELECT 1 FROM qerds_addresses a WHERE a.organization_id = o.id AND lower(a.address) = lower(c.address)))
  AND NOT EXISTS (
      SELECT 1 FROM qerds_contacts d WHERE d.organization_id = c.organization_id AND d.address = e.address
  );

-- +goose Down
-- A contact moved to an ebcore id stays there: its old address is not kept.
DELETE FROM qerds_addresses WHERE address LIKE 'ebcore:iso6523:%';
UPDATE qerds_addresses qa SET is_default = true
FROM organizations o
WHERE qa.organization_id = o.id AND qa.address = o.digital_address
  AND NOT EXISTS (SELECT 1 FROM qerds_addresses d WHERE d.organization_id = o.id AND d.is_default);
ALTER TABLE organizations DROP COLUMN kvk_confirmed;
