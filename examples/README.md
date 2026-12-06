# urlq playground

A Go API over 20,000 generated posts in PostgreSQL, with the same UI written
twice: in SvelteKit with [shadcn-svelte](https://shadcn-svelte.com), and in
React with [shadcn/ui](https://ui.shadcn.com). Type a query string or build
one with the filter editor, sort and page the table, switch between goqu,
bob and jet, and see the parsed tree and the SQL each one writes.

## Run it

```sh
cd examples
docker compose up --build
```

Open http://localhost:8080 and pick a UI. The ports are configurable if
8080 or 55432 are taken:

```sh
URLQ_PORT=18080 URLQ_DB_PORT=15432 docker compose up --build
```

The database is seeded with a fixed random seed on first start, so
everyone sees the same rows. `docker compose down -v` throws it away.

## What's in here

| Path            | What it is                                                                 |
| --------------- | -------------------------------------------------------------------------- |
| `db/init.sql`   | Schema and seed data: authors, posts with a JSON `meta` column, comments   |
| `server/`       | The API: one urlq schema, rendered by goqu, bob and jet                    |
| `web/shared/`   | API client, filter-editor model and formatting both UIs use                |
| `web/svelte/`   | SvelteKit 3, Svelte 5, shadcn-svelte, `@tanstack/svelte-table`             |
| `web/react/`    | React 19, Vite, shadcn/ui, `@tanstack/react-table`                         |

The [server schema](server/schema.go) shows most of what urlq does: struct
tags, a joined table, a JSON expression (`city`), a computed column
(`title_length`), `Exists` fields over comments, enums, a default sort with
a tiebreak and limits on paging.

The API:

- `GET /api/schema` is the schema as JSON. The UIs build their editors from it.
- `GET /api/{goqu,bob,jet}/posts?<query>` returns the rows, the total, the
  page and count statements with their arguments, the parsed filter and the
  canonical query string. A rejected query gets a 400 with the field and the
  offset of the problem.

## In the browser, without a server

The same playground is published to GitHub Pages at
https://adamshannag.github.io/urlq/. For that build, [`pages.sh`](pages.sh)
compiles the server to WebAssembly (`GOOS=js GOARCH=wasm`). Parsing and SQL
rendering are the same Go code; [`wasm.go`](server/wasm.go) swaps the HTTP
handler for two functions the UIs call. The statements then run on
[PGlite](https://pglite.dev), PostgreSQL compiled to WebAssembly, seeded from
the same `db/init.sql` when the page opens.

```sh
make pages                                   # or BASE=/urlq examples/pages.sh
python3 -m http.server -d examples/dist      # http://localhost:8000
```

The UIs choose between the two at build time: with `VITE_URLQ_ENGINE` set they
load the engine from that path, otherwise they call `/api`.

## Develop

You need Go 1.27, Node 22.12 or later (22.17+ recommended) and pnpm.

```sh
docker compose up -d db                     # just Postgres

cd server && go run .                       # API on :8080

cd js && pnpm install                       # the workspace lives in js/
pnpm --filter @urlq-demo/svelte dev         # http://localhost:5173
pnpm --filter @urlq-demo/react dev          # http://localhost:5174
```

The dev servers proxy `/api` to `http://localhost:8080`; set `URLQ_API` to
point them elsewhere. The server reads `DATABASE_URL` (default
`postgres://urlq:urlq@localhost:55432/urlq`) and `ADDR` (default `:8080`).

Both UIs import the urlq packages from source through the pnpm workspace,
so a change in `js/packages/` shows up without a build.
