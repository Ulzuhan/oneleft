FROM node:26-alpine@sha256:86e5f875d14818ce8131f24a3e8936c20694140045b8f03b645e60534852424e AS ui
WORKDIR /ui
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY src ./src
COPY internal/platform/systems.json ./internal/platform/systems.json
COPY internal/library/evidence.json ./internal/library/evidence.json
COPY public ./public
COPY tsconfig.json .
RUN npm run typecheck && npm run build

FROM golang:1.27.5-alpine@sha256:373193bcdbf03ded14f4fce730caddd5fd877bebf719d7829c50a75589e45c8d AS builder
ENV GOTOOLCHAIN=local
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd ./cmd
COPY internal ./internal
ARG TARGETARCH
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w -X main.version=$VERSION" -o /rootfs/oneleft ./cmd/oneleft \
 && mkdir -p /rootfs/data /rootfs/tmp /rootfs/etc/ssl/certs \
 && chown 10001:10001 /rootfs/data && chmod 700 /rootfs/data && chmod 1777 /rootfs/tmp \
 && cp /etc/ssl/certs/ca-certificates.crt /rootfs/etc/ssl/certs/

FROM scratch AS runtime
LABEL org.opencontainers.image.title="OneLeft" \
      org.opencontainers.image.description="Private game libraries and console collections with MCP" \
      org.opencontainers.image.source="https://github.com/Ulzuhan/oneleft" \
      org.opencontainers.image.licenses="MIT"
COPY --from=builder /rootfs/ /
COPY --from=ui /ui/public/ /public/
COPY LICENSE /licenses/OneLeft.txt
COPY licenses/ /licenses/
USER 10001:10001
VOLUME ["/data"]
EXPOSE 3477
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 CMD ["/oneleft","healthcheck"]
ENTRYPOINT ["/oneleft"]
