-- +goose Up
-- Relabel stored evidence with the WE BUILD CS-15 event types. The one sanctioned
-- update of this append-only table: it renames the label, raw_evidence is untouched.
UPDATE qerds_evidence e
SET evidence_type = m.new_type
FROM (VALUES
        ('submission-acceptance', 'submission_accepted'),
        ('relay', 'relay_accepted'),
        ('delivery', 'delivery_confirmed'),
        ('non-delivery', 'delivery_failed')
    ) AS m (old_type, new_type)
WHERE e.evidence_type = m.old_type;

-- +goose Down
UPDATE qerds_evidence e
SET evidence_type = m.old_type
FROM (VALUES
        ('submission-acceptance', 'submission_accepted'),
        ('relay', 'relay_accepted'),
        ('delivery', 'delivery_confirmed'),
        ('non-delivery', 'delivery_failed')
    ) AS m (old_type, new_type)
WHERE e.evidence_type = m.new_type;
