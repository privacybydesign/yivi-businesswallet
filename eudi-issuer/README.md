# EUDI issuer

The EU reference issuer
([`eudi-srv-web-issuing-eudiw-py`](https://github.com/eu-digital-identity-wallet/eudi-srv-web-issuing-eudiw-py))
that issues the WE BUILD rulebook credentials (EUCC, EU-PoA, LEI, VAT-ID, UBO). The
backend sends those offers to it (`ATTESTATION_RULEBOOK_ISSUER_URL`). Delivery publishes
it as `ghcr.io/privacybydesign/yivi-businesswallet/eudi-issuer`; the ops repo deploys it
with its configuration, keys and credential definitions (`eudi-issuer.tf`), together with
upstream's frontend (which serves the `.well-known` documents) and authorization server.

## The patch

`business-wallet.patch` keeps three things as they were in `0.9.4`:

- **`issuer_state` in the status list call.** The backend keeps the Token Status List of
  these credentials (`internal/issuerstatus`). The issuer reserves an entry there for
  each credential it signs (its `revocation.take_url`), but upstream sends only the
  doctype, country and expiry, so the backend cannot tell which offer an entry is for.
  The patch adds the offer's `issuer_state`.
- **The offer's `issuing_country`.** Upstream overwrites it with the country's
  configured `issuing_country`.
- **Only `x5c` in the SD-JWT header.** Upstream also sets `kid`, and irmago rejects a
  header with both.

## Offers

The backend signs each `/credentialOfferReq2` request with
`ATTESTATION_RULEBOOK_OFFER_CERT` / `_KEY`; the issuer trusts that certificate for offer
requests only (`trusted_CAs_paths.offer_request`). The issuer needs the test features
`credential_offer_request` and `tx_code_in_offer`: the first enables the endpoint, the
second keeps the `tx_code` value in the offer, where an organization's holder reads it.

## Image scan

The `Dockerfile` adds `apt-get upgrade` for the Debian packages; the workflows pass a new
`OS_UPGRADE_RUN` per run, so that layer is not taken from the build cache. What the scan
still reports (fixable only) is Python 3.13 itself: findings of medium severity or lower
that are only fixed in a newer minor version.

## Moving to another upstream tag

Change the tag and digest of the first `FROM` in `Dockerfile`, and the frontend and
authorization server tags in the ops repo, which upstream releases together. The build
fails if the patch no longer applies; fix it against the new tag's `app/services/`. The
backend's client depends on the offer format and on `/credentialOfferReq2`, so test on
staging before a release.
