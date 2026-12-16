# The EU reference issuer for the WE BUILD rulebook credentials, with
# business-wallet.patch on top. A new upstream tag fails the build until the
# patch applies to it.

FROM ghcr.io/eu-digital-identity-wallet/eudi-srv-web-issuing-eudiw-py:0.11.0@sha256:13b9a8481f53e1493d57fbbe629ad02c793ae06aabd8860fefbdb92b3602d082 AS upstream

FROM busybox:1.38@sha256:a46257e06c82ad85242d0d38077d0a52d9896389ca60a1a59d3463db586e5fa4 AS patched
WORKDIR /src
COPY --from=upstream /app/app/services/dynamic_formatter.py /app/app/services/formatters.py /app/app/services/revocation_status.py app/services/
COPY business-wallet.patch .
RUN patch -p1 < business-wallet.patch

FROM upstream
COPY --from=patched /src/app/services/ /app/app/services/

# Debian fixes that upstream's image does not have yet. The workflows pass a new
# OS_UPGRADE_RUN per run, so this layer is never taken from the build cache.
USER root
ARG OS_UPGRADE_RUN
RUN apt-get update \
    && apt-get upgrade -y --no-install-recommends \
    && rm -rf /var/lib/apt/lists/*
USER 10001
