# Dev verifier certificates

Development-only X.509 material for `cmd/devverifier`, the local OpenID4VP relying
party of the `verifier` Compose profile. None of it is in git. Create it once, from the
repo root:

```sh
(cd backend && DEVVERIFIER_WRITE_CHAIN_DIR=../dev-setup/devverifier go run ./cmd/devverifier)
echo "OPENID4VP_VERIFIER_TRUST_CHAIN=\"$(cat dev-setup/devverifier/devverifier-root.pem)\"" >> .env
```

The leaf's SAN is `devverifier` (the Compose service name), so its `client_id` is
`x509_san_dns:devverifier`. The root in `.env` is the only place it is trusted. For new
certificates, remove that value from `.env` and run both lines again.
