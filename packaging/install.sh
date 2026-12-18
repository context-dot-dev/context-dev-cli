#!/bin/sh
# Usage: curl -fsSL https://www.context.dev/install.sh | sh
# Or download, inspect and run with sh install.sh --client codex
set -eu
install_context_dev() (
  umask 077
  case "$(uname -s)" in Darwin) os=darwin;; Linux) os=linux;; *) echo 'Use install.ps1 on Windows.' >&2; exit 1;; esac
  case "$(uname -m)" in arm64|aarch64) arch=arm64;; x86_64|amd64) arch=amd64;; *) echo 'Unsupported CPU.' >&2; exit 1;; esac
  name=context-dev-$os-$arch
  dir=$(mktemp -d)
  trap 'rm -rf "$dir"' EXIT
  base=https://github.com/context-dot-dev/context-dev-cli/releases
  if [ -n "${CONTEXT_DEV_VERSION:-}" ]; then
    printf '%s\n' "$CONTEXT_DEV_VERSION" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$' || exit 2
    base=$base/download/$CONTEXT_DEV_VERSION
  else
    base=$base/latest/download
  fi
  curl -fsSL --proto '=https' --proto-redir '=https' "$base/$name" -o "$dir/$name"
  curl -fsSL --proto '=https' --proto-redir '=https' "$base/checksums.txt" -o "$dir/checksums"
  expected=$(awk -v name="$name" '$2==name {print $1}' "$dir/checksums")
  if command -v sha256sum >/dev/null; then
    actual=$(sha256sum "$dir/$name" | awk '{print $1}')
  else
    actual=$(shasum -a 256 "$dir/$name" | awk '{print $1}')
  fi
  if [ -z "$expected" ] || [ "$actual" != "$expected" ]; then
    echo 'Checksum mismatch. Nothing installed.' >&2; exit 1
  fi
  chmod 700 "$dir/$name"
  if [ -t 0 ]; then
    "$dir/$name" init "$@"
  elif [ -t 2 ] && ( : </dev/tty ) 2>/dev/null; then
    "$dir/$name" init "$@" </dev/tty
  elif [ "$#" -eq 0 ]; then
    "$dir/$name" init --install-only --offline --yes
  else
    "$dir/$name" init "$@"
  fi
)
install_context_dev "$@"
