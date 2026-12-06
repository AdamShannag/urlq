#!/bin/sh
# Tags a release of the Go modules and versions the npm packages, all at one
# commit and one version.
#
#   scripts/release.sh v0.1.0
#
# Each adapter is its own Go module, so it gets its own tag
# (adapters/urlqgoqu/v0.1.0) and must require the core at the same version.
# The replace directives stay: they only apply inside this repository.
# Nothing is pushed; the script prints the push command. Pushing the v* tag
# starts the release workflow, which creates the GitHub release and publishes
# the npm packages.
set -eu

version=${1:-}
case $version in
v[0-9]*.[0-9]*.[0-9]*) ;;
*)
	echo "usage: $0 vMAJOR.MINOR.PATCH[-PRERELEASE]" >&2
	exit 2
	;;
esac

cd "$(dirname "$0")/.."
adapters="adapters/urlqgoqu adapters/urlqbob adapters/urlqjet adapters/urlqhuma"

if [ -n "$(git status --porcelain)" ]; then
	echo "the working tree has changes; commit or stash them first" >&2
	exit 1
fi
for tag in "$version" $(for m in $adapters; do echo "$m/$version"; done); do
	if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
		echo "tag $tag already exists" >&2
		exit 1
	fi
done

for m in $adapters; do
	(cd "$m" && go mod edit -require="github.com/AdamShannag/urlq@$version")
done
# These depend on the adapters, so they now need the new core version too.
for m in integration examples/server; do
	(cd "$m" && GOWORK=off go mod tidy)
done
for p in js/packages/*/; do
	(cd "$p" && npm pkg set version="${version#v}")
done
make lint test js

git commit -q -am "chore: release $version"
git tag -a "$version" -m "$version"
for m in $adapters; do
	git tag "$m/$version"
done

# GitHub ignores tag pushes with more than three tags, so the v* tag that
# starts the release workflow goes on its own, after the adapters.
echo "Tagged $version. Push with:"
echo "  git push origin HEAD $(for m in $adapters; do printf '%s/%s ' "$m" "$version"; done)"
echo "  git push origin $version"
