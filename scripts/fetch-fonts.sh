#!/bin/sh
# Copy the licensed MonoLisa webfont from the private nixicle-assets repo into the
# Git-ignored font folders. Never fails: without it, decks fall back to the next
# font in their monospace stack.
#
# Source, in order: $NIXICLE_ASSETS, ../nixicle-assets next to this repo, or a
# shallow clone using NIXICLE_ASSETS_TOKEN (read-only renovate-bot token).
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
targets="$root/content/slides/slidev-shared/styles/fonts/monolisa $root/static/slides/stylesheets/fonts/monolisa"
sub=fonts/MonoLisa-web

src=""
for dir in "${NIXICLE_ASSETS:-}" "$root/../nixicle-assets"; do
  if [ -n "$dir" ] && [ -f "$dir/$sub/woff2/0-normal.woff2" ]; then
    src="$dir/$sub"
    break
  fi
done

if [ -z "$src" ] && [ -n "${NIXICLE_ASSETS_TOKEN:-}" ]; then
  tmp=$(mktemp -d)
  if git clone -q --depth 1 --filter=blob:none --sparse \
    "https://renovate-bot:${NIXICLE_ASSETS_TOKEN}@forgejo.haseebmajid.dev/hmajid2301/nixicle-assets.git" "$tmp" &&
    git -C "$tmp" sparse-checkout set "$sub"; then
    src="$tmp/$sub"
  fi
fi

if [ -z "$src" ]; then
  echo "fetch-fonts: MonoLisa not available; decks use their fallback monospace fonts." >&2
  exit 0
fi

for target in $targets; do
  rm -rf "$target"
  mkdir -p "$target"
  cp -R "$src/woff2" "$src/LICENSE.md" "$target/"
done
echo "fetch-fonts: MonoLisa copied from $src"
