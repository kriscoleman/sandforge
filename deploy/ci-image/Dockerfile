# Sandforge CI job image — the image act_runner launches for `runs-on: ubuntu-latest`.
#
# Two reasons this exists (do not delete):
#  1. Docker 29+ refuses tar-extraction through the /var/run -> /run symlink that the upstream
#     act images ship ("path escapes from parent"), which silently HANGS every CI job. We make
#     /var/run a real directory.  (see .logs/decisions D-009)
#  2. We bake Go + Node so the inner loop is WARM — no per-run toolchain download — which is the
#     whole point of AC-1/AC-2 (goal.md). Pinned for reproducibility (design §13).
ARG ACT_BASE=ghcr.io/catthehacker/ubuntu:act-22.04
FROM ${ACT_BASE}

ARG GO_VERSION=1.25.4
ARG TARGETARCH=amd64

# 1. De-symlink /var/run so Docker 29's hardened archive extraction works.
RUN rm -f /var/run && mkdir -p /var/run && (cp -a /run/. /var/run/ 2>/dev/null || true)

# 2. Pinned Go toolchain (node + npm already present in the act base).
RUN curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-${TARGETARCH}.tar.gz" -o /tmp/go.tgz \
 && tar -C /usr/local -xzf /tmp/go.tgz \
 && rm /tmp/go.tgz
ENV PATH=/usr/local/go/bin:/root/go/bin:$PATH
ENV GOTOOLCHAIN=local

# Smoke: fail the build if toolchains aren't actually warm.
RUN go version && node --version && npm --version && ls -ld /var/run
