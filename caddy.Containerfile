# This Containerfile is used to build Caddy with the additional modules required by Caddy Gateway
# to function properly.

ARG CADDY_VERSION=2.11.9

ARG CADDY_BUILDER_HASH=sha256:cda07fe9d82728c7ac44d844306d435e98131423dc7b114f05a8a8ecfff94707
ARG CADDY_HASH=sha256:4851e54a46b206517c574821bb5cc67f170d2156041e9fbc4c9193b45e84a75b

# Extra modules. caddy-l4 is required for TCPRoute/UDPRoute/TLSRoute; the Coraza
# WAF (github.com/corazawaf/coraza-caddy/v2) is optional and only linked in when
# CORAZA_VERSION is set, which keeps this file usable for a plain data plane.
ARG CADDY_L4_VERSION=v0.1.3
ARG CORAZA_VERSION=

FROM docker.io/library/caddy:${CADDY_VERSION}-builder@${CADDY_BUILDER_HASH} AS builder

ARG CADDY_L4_VERSION
ARG CORAZA_VERSION

RUN set -eux; \
    set -- --with github.com/mholt/caddy-l4@${CADDY_L4_VERSION}; \
    if [ -n "${CORAZA_VERSION}" ]; then \
        set -- "$@" --with github.com/corazawaf/coraza-caddy/v2@${CORAZA_VERSION}; \
    fi; \
    XCADDY_SETCAP=0 \
    XCADDY_SUDO=0 \
    xcaddy build "$@"; \
    ./caddy list-modules | grep -q layer4; \
    if [ -n "${CORAZA_VERSION}" ]; then ./caddy list-modules | grep -q http.handlers.waf; fi

FROM docker.io/library/caddy:${CADDY_VERSION}@${CADDY_HASH}

COPY --from=builder /usr/bin/caddy /usr/bin/caddy

# A imagem oficial do Caddy define a linha de comando só em CMD (shell form), sem
# ENTRYPOINT. Qualquer `args:` no Pod (o exemplo usa `args: ["run"]`) substitui o CMD
# inteiro e o container morre com `exec: "run": executable file not found in $PATH`.
# Fixar ENTRYPOINT + CMD exec-form deixa a imagem compatível com o exemplo.
ENTRYPOINT ["/usr/bin/caddy"]
CMD ["run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile"]
