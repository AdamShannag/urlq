#!/bin/sh
# Releases the Go modules and the npm packages together, at one version.
# main only takes pull requests, so a release is two steps:
#
#   scripts/release.sh v0.2.0       # open the release pull request
#   scripts/release.sh tag v0.2.0   # after it is merged: tag main
#
# The first step points every adapter at the new core version, sets the
# version of every npm package, runs the checks, and pushes the change on a
# release/v0.2.0 branch with a pull request. The second tags the merged
# commit: the core (v0.2.0) and each adapter, which is its own Go module
# (adapters/urlqgoqu/v0.2.0). It prints the push commands; pushing the v* tag
# starts the release workflow, which publishes the GitHub release and the npm
# packages. The replace directives stay: they only apply inside this
# repository.
set -eu

cd "$(dirname "$0")/.."
adapters="adapters/urlqgoqu adapters/urlqbob adapters/urlqjet adapters/urlqhuma"

usage() {
	echo "usage: $0 [tag] vMAJOR.MINOR.PATCH[-PRERELEASE]" >&2
	exit 2
}

step=prepare
if [ "${1:-}" = tag ]; then
	step=tag
	shift
fi
version=${1:-}
case $version in
v[0-9]*.[0-9]*.[0-9]*) ;;
*) usage ;;
esac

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

git fetch -q origin main

if [ "$step" = prepare ]; then
	git switch -q -c "release/$version" origin/main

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
	git push -q -u origin "release/$version"
	gh pr create --base main --title "chore: release $version" \
		--body "Points every adapter at the core's $version and sets the npm packages to ${version#v}. After merging, run \`scripts/release.sh tag $version\`."
	exit 0
fi

commit=$(git rev-parse origin/main)
for m in $adapters; do
	if ! git show "$commit:$m/go.mod" | grep -q "github.com/AdamShannag/urlq $version\$"; then
		echo "$m on main doesn't require the core at $version; merge the release pull request first" >&2
		exit 1
	fi
done

git tag -a "$version" -m "$version" "$commit"
for m in $adapters; do
	git tag "$m/$version" "$commit"
done

# GitHub ignores tag pushes with more than three tags, so the v* tag that
# starts the release workflow goes on its own, after the adapters.
echo "Tagged $commit as $version. Push with:"
echo "  git push origin $(for m in $adapters; do printf '%s/%s ' "$m" "$version"; done)"
echo "  git push origin $version"
