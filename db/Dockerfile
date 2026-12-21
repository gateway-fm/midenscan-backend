# Build the golang-migrate CLI from source with only the drivers we need
# (postgres + file source) on a current Go toolchain, rather than copying the
# prebuilt migrate/migrate binary. That upstream binary bundles every database
# driver (spanner, mongodb, pgx, ...), dragging in vulnerable transitive deps
# we do not use and cannot patch in a copied binary — golang.org/x/crypto,
# golang.org/x/net, google.golang.org/grpc, jackc/pgproto3. Building postgres+file
# drops those packages entirely and picks up the latest stdlib fixes. Bump
# MIGRATE_VERSION deliberately when upgrading.
FROM --platform=$BUILDPLATFORM golang:1.26.12-alpine AS migrate-builder
ARG MIGRATE_VERSION=v4.19.1
ARG TARGETOS TARGETARCH
# When cross-compiling, go install puts the binary under /go/bin/<os>_<arch>/
# instead of /go/bin/ — normalize so the COPY below works for every platform.
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go install \
      -tags 'postgres file' \
      -ldflags="-s -w -X main.Version=${MIGRATE_VERSION}" \
      github.com/golang-migrate/migrate/v4/cmd/migrate@${MIGRATE_VERSION} \
    && if [ -x "/go/bin/${TARGETOS}_${TARGETARCH}/migrate" ]; then \
         mv "/go/bin/${TARGETOS}_${TARGETARCH}/migrate" /go/bin/migrate; \
       fi

FROM alpine:3.24

# ca-certificates for TLS to Postgres; unprivileged user so the container does
# not run as root.
RUN apk add --no-cache ca-certificates \
    && adduser -D -H -u 10001 appuser

COPY --from=migrate-builder /go/bin/migrate /usr/bin/migrate

COPY migrations /migrations
COPY entrypoint.sh /entrypoint.sh

USER appuser

ENTRYPOINT ["/entrypoint.sh"]
