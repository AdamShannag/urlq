# syntax=docker/dockerfile:1

FROM node:24-alpine AS web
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

FROM golang:1.27-alpine AS server
WORKDIR /src
COPY . .
WORKDIR /src/examples/server
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=server /out/server /server
COPY --from=web /out /srv/web
ENV STATIC_DIR=/srv/web ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/server"]
