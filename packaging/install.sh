#!/bin/sh
# Usage: curl -fsSL https://www.context.dev/install.sh | sh
# Or download, inspect and run with sh install.sh --client codex
set -eu
install_context_dev() (
  umask 077
  case "$(uname -s)" in Darwin) os=darwin;; Linux) os=linux;; *) echo 'Use install.ps1 on Windows.' >&2; exit 1;; esac
  case "$(uname -m)" in arm64|aarch64) arch=arm64;; x86_64|amd64) arch=amd64;; *) echo 'Unsupported CPU.' >&2; exit 1;; esac
  base=https://github.com/context-dot-dev/context-dev-cli/releases
  if [ -n "${CONTEXT_DEV_VERSION:-}" ]; then
    printf '%s\n' "$CONTEXT_DEV_VERSION" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$' || {
      echo 'CONTEXT_DEV_VERSION must be a release tag such as v2.1.0.' >&2; exit 2
    }
    base=$base/download/$CONTEXT_DEV_VERSION
  else
    base=$base/latest/download
  fi

  dir=$(mktemp -d)
  pid='' width=0
  # shellcheck disable=SC2317,SC2329 # The EXIT trap calls this.
  cleanup() {
    [ -z "$pid" ] || { kill "$pid" && wait "$pid"; } 2>/dev/null || :
    rm -rf "$dir"
  }
  say() {
    [ "$width" -eq 0 ] || printf '\r\033[2K  ' >&2
    printf '%s\n' "$1" >&2
  }
  stop() {
    say "$2 Nothing installed."
    exit "$1"
  }
  trap cleanup EXIT
  trap 'stop 129 Interrupted.' HUP
  trap 'stop 130 Cancelled.' INT
  trap 'stop 143 Interrupted.' TERM

  # Draw a bar only where setup would draw its own screen. Pipes and CI logs stay quiet.
  if [ -t 2 ]; then
    if [ -z "${NO_COLOR:-}" ] && [ "${TERM:-dumb}" != dumb ]; then
      cols=$(stty size <&2 2>/dev/null | awk '{print $2+0}')
      [ "${cols:-0}" -gt 0 ] || cols=80
      width=$((cols - 51))
      [ "$width" -le 24 ] || width=24
      [ "$width" -ge 4 ] || width=0
    fi
    [ "$width" -gt 0 ] || echo 'Downloading Context.dev...' >&2
  fi

  mb() {
    tenths=$((($1 + 50000) / 100000))
    printf '%s.%s' $((tenths / 10)) $((tenths % 10))
  }
  draw() { # BYTES TOTAL
    [ "$width" -gt 0 ] || return 0
    printf '\r\033[2K  Downloading Context.dev  ' >&2
    if [ "$1" -gt 0 ] && { [ "$2" -le 0 ] || [ "$1" -gt "$2" ]; }; then
      # The server sent no usable size.
      printf '%s MB' "$(mb "$1")" >&2
      return 0
    fi
    # Old bash versions read block characters as part of an unbraced name.
    i=0 fill='' rest='' percent=0
    while [ "$i" -lt "$width" ]; do
      if [ $((i * $2)) -lt $(($1 * width)) ]; then fill=${fill}█; else rest=${rest}░; fi
      i=$((i + 1))
    done
    [ "$2" -le 0 ] || percent=$(($1 * 100 / $2))
    printf '\033[38;5;69m%s\033[0m\033[2m%s\033[0m  %3d%%' "$fill" "$rest" "$percent" >&2
    [ "$2" -le 0 ] || printf '  \033[2m%s of %s MB\033[0m' "$(mb "$1")" "$(mb "$2")" >&2
  }
  fetch() { # NAME, then "bar" to follow its progress
    : >"$dir/$1"
    : >"$dir/headers"
    # Give up when no data arrives for a minute, so an unattended install cannot hang.
    curl -fsSL --proto '=https' --proto-redir '=https' --connect-timeout 60 --speed-limit 1 --speed-time 60 \
      -D "$dir/headers" "$base/$1" -o "$dir/$1" 2>"$dir/error" &
    pid=$!
    total=0
    while [ "$width" -gt 0 ] && [ "${2:-}" = bar ] && kill -0 "$pid" 2>/dev/null; do
      # Redirects and proxies add their own headers. Only the last response has the file's size.
      [ "$total" -gt 0 ] || total=$(awk '
        /^HTTP\// {code=$2; size=0}
        tolower($1)=="content-length:" {size=$2+0}
        END {print (code==200 ? size : 0)}' "$dir/headers")
      draw "$(($(wc -c <"$dir/$1")))" "$total"
      sleep 0.1 2>/dev/null || sleep 1
    done
    code=0
    wait "$pid" || code=$?
    pid=''
    if [ "$code" -ne 0 ]; then
      say "$(cat "$dir/error")"
      stop "$code" 'Download failed.'
    fi
  }
  verify() { # NAME
    expected=$(awk -v name="$1" '$2==name {print $1}' "$dir/checksums.txt")
    if command -v sha256sum >/dev/null; then
      actual=$(sha256sum "$dir/$1" | awk '{print $1}')
    else
      actual=$(shasum -a 256 "$dir/$1" | awk '{print $1}')
    fi
    if [ -z "$expected" ] || [ "$actual" != "$expected" ]; then stop 1 'Checksum mismatch.'; fi
  }

  name=context-dev-$os-$arch
  asset=$name
  draw 0 0
  fetch checksums.txt
  # Older releases have no compressed file.
  if command -v gzip >/dev/null && awk -v name="$name.gz" '$2==name {found=1} END {exit !found}' "$dir/checksums.txt"; then
    asset=$name.gz
  fi
  fetch "$asset" bar
  verify "$asset"
  if [ "$asset" != "$name" ]; then
    gzip -dc "$dir/$asset" >"$dir/$name" 2>"$dir/error" || { say "$(cat "$dir/error")"; stop 1 'Could not unpack the download.'; }
    verify "$name"
  fi
  chmod 700 "$dir/$name"
  if [ "$width" -gt 0 ]; then
    printf '\r\033[2K  \033[38;5;78m✓\033[0m Downloaded and verified \033[2m(%s MB)\033[0m\n' \
      "$(mb "$(($(wc -c <"$dir/$asset")))")" >&2
  fi

  # Setup handles Ctrl-C from here. Wait for it, then clean up and keep its exit status.
  trap : INT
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
trap : INT
install_context_dev "$@"
