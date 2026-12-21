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
run_installer() {
  docker run --rm --network none --read-only --cap-drop ALL --security-opt no-new-privileges "$@" "$image"
}
run_installer --mount "type=bind,source=$workdir/target,target=/target"

bundle="$workdir/target/extension-argoorbit.js"
ARGOORBIT_TEST_BUNDLE="$bundle" node --test ui/test/extension.test.mjs
original_hash=$(sha256sum "$bundle" | cut -d ' ' -f 1)
test "$(stat -c '%u:%g %a' "$bundle")" = '65532:65532 644'
# A pod restart replaces the existing file. A symlink at the destination must
# be replaced without writing through it into another file on the volume.
run_installer --mount "type=bind,source=$workdir/target,target=/target"
test "$(sha256sum "$bundle" | cut -d ' ' -f 1)" = "$original_hash"
printf 'sentinel\n' > "$workdir/target/sentinel"
rm -- "$bundle"
ln -s sentinel "$bundle"
run_installer --mount "type=bind,source=$workdir/target,target=/target"
test ! -L "$bundle"
test "$(cat "$workdir/target/sentinel")" = sentinel
test "$(sha256sum "$bundle" | cut -d ' ' -f 1)" = "$original_hash"
# A non-writable destination must report a failure and retain the prior file.
if run_installer --mount "type=bind,source=$workdir/target,target=/target,readonly"; then
  printf 'Installer unexpectedly accepted a read-only target\n' >&2
  exit 1
fi
test "$(sha256sum "$bundle" | cut -d ' ' -f 1)" = "$original_hash"
ARGOORBIT_TEST_BUNDLE="$bundle" node --test ui/test/extension.test.mjs
docker image inspect "$image" --format 'Extension image ID {{.Id}}'
sha256sum "$bundle"
