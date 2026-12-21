#!/usr/bin/env bash
set -euo pipefail
case "${1:-}" in
  pack)
    : "${BACKEND_IMAGE:?Set BACKEND_IMAGE to a published digest}"
    : "${EXTENSION_IMAGE:?Set EXTENSION_IMAGE to a published digest}"
    [[ "$BACKEND_IMAGE" =~ @sha256:[0-9a-f]{64}$ && "$EXTENSION_IMAGE" =~ @sha256:[0-9a-f]{64}$ ]]
    dest="${2:?Provide a new output directory}"
    mkdir "$dest"
    helm package charts/argoorbit --destination "$dest"
    for component in backend extension; do
      ref="$BACKEND_IMAGE"
      if [[ "$component" == extension ]]; then ref="$EXTENSION_IMAGE"; fi
      docker pull "$ref"
      tag="argoorbit-$component:transfer-${ref##*:}"
      docker tag "$ref" "$tag"
      printf '%s %s\n' "$tag" "$ref" >> "$dest/images.txt"
      docker save --output "$dest/$component.tar" "$tag"
    done
    cp "$0" README.md "$dest/"
    (cd "$dest" && sha256sum *.tgz *.tar images.txt offline.sh README.md > SHA256SUMS)
    ;;
  verify|import)
    cd "${2:?Provide the transfer directory}"
    sha256sum -c SHA256SUMS
    if [[ "$1" == import ]]; then
      docker load --input backend.tar
      docker load --input extension.tar
    fi
    ;;
  *) echo "Usage: bash offline.sh {pack|verify|import} DIRECTORY" >&2; exit 2 ;;
esac
