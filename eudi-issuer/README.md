# EUDI issuer

The EU reference issuer
([`eudi-srv-web-issuing-eudiw-py`](https://github.com/eu-digital-identity-wallet/eudi-srv-web-issuing-eudiw-py))
that issues the WE BUILD rulebook credentials (EUCC, EU-PoA, LEI, VAT-ID, UBO). The
backend sends those offers to it (`ATTESTATION_RULEBOOK_ISSUER_URL`). Delivery publishes
it as `ghcr.io/privacybydesign/yivi-businesswallet/eudi-issuer`; the ops repo deploys it
with its configuration, keys and credential definitions (`eudi-issuer.tf`).

## The patch

The backend keeps the Token Status List of these credentials (`internal/issuerstatus`).
The issuer reserves an entry there for each credential it signs (its
`revocation.take_url`), but upstream sends only the doctype, country and expiry, so the
backend cannot tell which offer an entry is for. `issuer-state-in-take.patch` adds the
offer's `issuer_state` to that call.

## Security fixes on top of upstream

Upstream publishes only `0.9.4` and `0.11.0` as images, and `0.9.4` is from April 2026.
Until the move to `0.11.0` (below), the `Dockerfile` fixes what it can itself:

- `apt-get upgrade` for the Debian packages.
- The interpreter of a newer Python 3.13 patch release, copied over upstream's.
- Fixed versions of Pillow, PyJWT, Authlib, urllib3, certifi, Werkzeug, jwcrypto and
  idna. Dependabot does not see these pins; bump them by hand.

What the image scan still reports, and why it stays:

- **cryptography 41.0.7 and cbor2 5.4.6.** Upstream's signing libraries pin them
  (`cwt` and `pyhpke` want cryptography below 42, `pymdoccbor` wants cbor2 below 5.5).
- **Authlib 1.6.12**, with one critical finding (GHSA-6v38-4h7w-rj9h, empty JWS
  signatures). The fix is in 1.9, which needs cryptography 45 or newer. The issuer uses
  Authlib only to encrypt credential responses (`JsonWebEncryption` in
  `route_oidc.py`); it verifies no signatures with it.
- **Python 3.13**: findings that are only fixed in a newer minor version.

That critical finding is why the image scan reports this image without failing the
build (`scan-fail-build` in the workflows).

## Moving to another upstream tag

Change the tag and digest of the first `FROM` in `Dockerfile`. The build fails if the
patch no longer applies; fix it against the new tag's `app/formatter_func.py` and
`app/dynamic_func.py`. The backend's client depends on the offer format and the
unauthenticated `/credentialOfferReq2`, so test on staging before a release.

`0.11.0` is not a change of tag. Upstream restructured the code and the configuration:

- `/credentialOfferReq2` is a test feature that wants a request JWT signed by a trusted
  certificate, and returns the offer and the `tx_code` separately. The backend's client
  (`internal/openid4vciissuer/eudi.go`) sends an unsigned request.
- The two patched files are gone; the take call is now `reserve_status_entry` in
  `app/services/revocation_status.py`, called from `app/services/formatters.py`.
- The ops repo's `config_issuer_backend.yaml` has to follow the new configuration.
- It runs as a non-root `issuer` user (uid 10001) itself, and ships no Pillow or
  Authlib, so most of the section above can go.
