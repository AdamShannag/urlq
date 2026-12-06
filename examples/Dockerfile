# syntax=docker/dockerfile:1

FROM node:24-alpine@sha256:c20202e30389495313c0525dea9595a486ff2b09dda6bdf40bf95706e2498a54 AS web
RUN corepack enable
WORKDIR /src/js
COPY js .
COPY examples/web ../examples/web
RUN --mount=type=cache,id=pnpm,target=/root/.local/share/pnpm/store pnpm install --frozen-lockfile
RUN BASE_PATH=/svelte pnpm --filter @urlq-demo/svelte build \
 && BASE_PATH=/react pnpm --filter @urlq-demo/react build \
 && mkdir -p /out \
 && cp -r ../examples/web/svelte/build /out/svelte \
 && cp -r ../examples/web/react/dist /out/react \
 && cp ../examples/web/index.html ../examples/web/svelte/static/favicon.svg /out/

FROM golang:1.27-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS server
WORKDIR /src
COPY . .
WORKDIR /src/examples/server
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server .

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=server /out/server /server
COPY --from=web /out /srv/web
ENV STATIC_DIR=/srv/web ADDR=:8080
USER nonroot:nonroot
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 CMD ["/server", "healthcheck"]
ENTRYPOINT ["/server"]
