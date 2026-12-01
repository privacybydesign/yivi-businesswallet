-- +goose Up
-- WE BUILD knows a company by its ebcore id alone (CS-15 §6.1):
-- ebcore:iso6523:0106:<KVK number>, 0106 being the KVK Handelsregister's ISO
-- 6523 code (euid.icds). Each Dutch org gets it as its one address.
CREATE TEMP TABLE ebcore_ids ON COMMIT DROP AS
SELECT id, digital_address, 'ebcore:iso6523:0106:' || substr(euid, length('NLNHR.') + 1) AS ebcore
FROM organizations WHERE euid LIKE 'NLNHR.%';

-- Contacts at one of such an org's addresses. Per address book the oldest
-- moves to the id, unless the book holds it already; the rest point at an
-- address that is about to go, so they are removed.
CREATE TEMP TABLE ebcore_contacts ON COMMIT DROP AS
SELECT c.id, c.organization_id AS book, e.ebcore,
       row_number() OVER (PARTITION BY c.organization_id, e.ebcore ORDER BY c.created_at, c.id) AS n
FROM qerds_contacts c JOIN ebcore_ids e
  ON lower(c.address) = lower(e.digital_address) OR EXISTS (
     SELECT 1 FROM qerds_addresses a WHERE a.organization_id = e.id AND lower(a.address) = lower(c.address));

UPDATE qerds_contacts c SET address = m.ebcore, updated_at = now()
FROM ebcore_contacts m
WHERE c.id = m.id AND m.n = 1
  AND NOT EXISTS (SELECT 1 FROM qerds_contacts d WHERE d.organization_id = m.book AND d.address = m.ebcore);
DELETE FROM qerds_contacts c USING ebcore_contacts m WHERE c.id = m.id AND c.address <> m.ebcore;

DELETE FROM qerds_addresses a USING ebcore_ids e WHERE a.organization_id = e.id;
INSERT INTO qerds_addresses (organization_id, address, is_default) SELECT id, ebcore, true FROM ebcore_ids;
UPDATE organizations o SET digital_address = e.ebcore FROM ebcore_ids e WHERE o.id = e.id;

-- +goose Down
-- The old addresses are gone, so there is nothing to give back.
SELECT 1;
