# The EU reference issuer for the WE BUILD rulebook credentials, with
# issuer-state-in-take.patch on top. A new upstream tag fails the build until the
# patch applies to it.

FROM ghcr.io/eu-digital-identity-wallet/eudi-srv-web-issuing-eudiw-py:0.9.4@sha256:958378ef3ccd3258f465b3a92b4b20fa55c3cd766e59eb29c91fb91e2674a9c3 AS upstream

FROM busybox:1.37@sha256:a7dbc319b1438115a207e11930dc4bb3e643dcb3ec0bdd694bb36cd8fad289ec AS patched
WORKDIR /src
COPY --from=upstream /app/app/formatter_func.py /app/app/dynamic_func.py app/
COPY issuer-state-in-take.patch .
RUN patch -p1 < issuer-state-in-take.patch

# Upstream's base, at a newer patch release. Stay on 3.13: upstream's packages
# are installed for that version.
FROM python:3.13.18-slim-trixie@sha256:168d3a5d10f2152f8e8d77b6843ac82c22a846cfefeef7afdf9aa630404e82a7 AS python

FROM upstream

# Security fixes Debian has published since upstream built the image. The
# workflows give OS_UPGRADE_RUN a new value per run, so this layer is not cached.
# Then make room for the interpreter and pip of the newer patch release, copied
# over upstream's 3.13.12 below. pytest is a test tool the issuer never runs.
ARG OS_UPGRADE_RUN
RUN apt-get update \
    && apt-get upgrade -y \
    && rm -rf /var/lib/apt/lists/* \
    && pip uninstall -y --root-user-action=ignore pip pytest pytest-cov
COPY --from=python /usr/local/ /usr/local/

# Fixed versions of the vulnerable packages upstream pins. cryptography and cbor2
# stay: upstream's signing libraries (cwt, pyhpke, pymdoccbor) pin the old ones,
# and Authlib 1.9 needs the newer cryptography. See README.md.
# The import fails the build when a package no longer fits the interpreter.
RUN pip install --no-cache-dir --only-binary :all: --root-user-action=ignore \
        authlib==1.6.12 \
        certifi==2026.10.23 \
        idna==3.20 \
        jwcrypto==1.5.7 \
        pillow==13.0.0 \
        pyjwt==2.15.1 \
        urllib3==2.8.0 \
        werkzeug==3.1.9 \
    && pip check \
    && python -c "import PIL, jwt, authlib, jwcrypto, cryptography, cbor2, pymdoccbor, flask"

COPY --from=patched /src/app/formatter_func.py /src/app/dynamic_func.py /app/app/

# The issuer writes its Flask instance and file sessions under /app.
RUN useradd --system --uid 10001 --no-create-home issuer \
    && mkdir -p /app/instance /app/flask_session \
    && chown issuer /app/instance /app/flask_session
USER 10001
