-- +goose Up
-- A recipient answering (or a request failing) tells the org's attestation
-- pages: the issue form fills from the company data a recipient shared.
CREATE TRIGGER openid4vp_outbound_requests_event
AFTER INSERT OR UPDATE ON openid4vp_outbound_requests
FOR EACH ROW
EXECUTE FUNCTION notify_wallet_event('attestations');

-- +goose Down
DROP TRIGGER openid4vp_outbound_requests_event ON openid4vp_outbound_requests;
