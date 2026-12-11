#!/usr/bin/env bash
# Sets the version in the VERSION file to $1. Hermes keeps its version nowhere
# else: the program embeds that file, and the release is named after it.
set -euo pipefail

new=$1
if ! [[ "$new" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "::error::Not a version: $new"
  exit 1
fi

echo "$new" > VERSION

git diff --stat
