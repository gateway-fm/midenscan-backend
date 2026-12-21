# Builder stays on the build host's native arch and cross-compiles for
# $TARGETARCH, so multi-arch (amd64/arm64) builds skip QEMU emulation.
FROM --platform=$BUILDPLATFORM golang:1.26.12 AS base

RUN apt-get update \
    && apt-get -y install make openssh-client ca-certificates && update-ca-certificates

FROM base AS builder
WORKDIR /app

COPY go.mod .
COPY go.sum .
RUN go mod download

COPY . ./
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o bin/midenscan-backend cmd/main.go

FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
ENV SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt

COPY --from=builder /app/bin/midenscan-backend /midenscan-backend

# Run as a non-root uid (scratch has no /etc/passwd, so use a numeric id).
USER 10001:10001

ENTRYPOINT ["/midenscan-backend"]
