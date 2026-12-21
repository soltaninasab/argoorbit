#!/usr/bin/env bash
set -euo pipefail

image=argoorbit-extension:ci
workdir=$(mktemp -d)
trap 'rm -rf -- "$workdir"' EXIT
# The container's non-root user writes only to this disposable bind mount.
install -d -m 0777 "$workdir/target"

docker build --file images/extension.Dockerfile --tag "$image" .
user=$(docker image inspect "$image" --format '{{.Config.User}}')
test "$user" = 65532:65532
docker run --rm --network none --read-only --cap-drop ALL --security-opt no-new-privileges \
  --mount "type=bind,source=$workdir/target,target=/target" "$image"

bundle="$workdir/target/extension-argoorbit.js"
ARGOORBIT_TEST_BUNDLE="$bundle" node --test ui/test/extension.test.mjs
docker image inspect "$image" --format 'Extension image ID {{.Id}}'
sha256sum "$bundle"
