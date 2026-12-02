-- +goose Up
-- Relabel stored evidence with the WE BUILD CS-15 event types. The one sanctioned
-- update of this append-only table: it renames the label, raw_evidence is untouched.
UPDATE qerds_evidence
SET evidence_type = CASE evidence_type
        WHEN 'submission-acceptance' THEN 'submission_accepted'
        WHEN 'relay' THEN 'relay_accepted'
        WHEN 'delivery' THEN 'delivery_confirmed'
        WHEN 'non-delivery' THEN 'delivery_failed'
    END
WHERE evidence_type IN ('submission-acceptance', 'relay', 'delivery', 'non-delivery');

-- +goose Down
UPDATE qerds_evidence
SET evidence_type = CASE evidence_type
        WHEN 'submission_accepted' THEN 'submission-acceptance'
        WHEN 'relay_accepted' THEN 'relay'
        WHEN 'delivery_confirmed' THEN 'delivery'
        WHEN 'delivery_failed' THEN 'non-delivery'
    END
WHERE evidence_type IN ('submission_accepted', 'relay_accepted', 'delivery_confirmed', 'delivery_failed');
