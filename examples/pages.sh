#!/bin/sh
# Builds the static playground into examples/dist: the landing page, both
# UIs, and the Go API compiled to WebAssembly. The UIs run its SQL on PGlite,
# Postgres in the browser, so the site needs no server.
#
#   examples/pages.sh                 # served from /
#   BASE=/urlq examples/pages.sh      # served from /urlq/, as on github.io
#
# Preview with: python3 -m http.server -d examples/dist
set -eu

cd "$(dirname "$0")"
base=${BASE:-}
out=$PWD/dist

if [ -e "$out" ]; then rm -r "$out"; fi
mkdir -p "$out/engine"

(cd server && GOWORK=off GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o "$out/engine/urlq.wasm" .)
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/engine/"

cd ../js
pnpm install --frozen-lockfile
export VITE_URLQ_ENGINE=../engine/
BASE_PATH=$base/svelte pnpm --filter @urlq-demo/svelte build
BASE_PATH=$base/react pnpm --filter @urlq-demo/react build

cp -r ../examples/web/svelte/build "$out/svelte"
cp -r ../examples/web/react/dist "$out/react"
cp ../examples/web/index.html ../examples/web/svelte/static/favicon.svg "$out/"
# GitHub Pages runs Jekyll otherwise, which drops SvelteKit's _app folder.
touch "$out/.nojekyll"

echo "Built $out"
