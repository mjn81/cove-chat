# shellcheck shell=bash
# Helpers for instance .env files and random secrets (source it, do not run it). Values are never echoed by these
# functions except env_get, which the caller uses for non-secret settings.

# env_get <file> <KEY>: prints the value of KEY= (first match), without quotes. Prints nothing when unset.
env_get() {
  local v
  v="$(sed -n "s/^$2=//p" "$1" 2>/dev/null | head -n1)"
  v="${v%\"}"
  v="${v#\"}"
  printf '%s' "$v"
}

# rand_alnum <n>: n random characters from a-z A-Z 0-9 (openssl when present, /dev/urandom otherwise).
rand_alnum() {
  local n="$1" out=""
  if command -v openssl > /dev/null 2>&1; then
    out="$(openssl rand -base64 $((n * 3)) 2> /dev/null | tr -dc 'A-Za-z0-9' | cut -c1-"$n")"
  fi
  if [ "${#out}" -lt "$n" ]; then
    out="$(od -An -N$((n * 3)) -tx1 /dev/urandom | tr -dc 'a-f0-9' | cut -c1-"$n")"
  fi
  [ "${#out}" -ge "$n" ] || return 1
  printf '%s' "$out"
}

# rand_hex <n>: n random lowercase hex characters.
rand_hex() {
  local n="$1" out=""
  out="$(od -An -N$((n + 4)) -tx1 /dev/urandom | tr -dc 'a-f0-9' | cut -c1-"$n")"
  [ "${#out}" -ge "$n" ] || return 1
  printf '%s' "$out"
}

# fill_template_value <value>: replaces __GENERATE__ (48 random characters) and __RAND6__ (6 random hex characters).
fill_template_value() {
  local v="$1" r
  case "$v" in
    __GENERATE__)
      rand_alnum 48 || return 1
      return 0
      ;;
    *__RAND6__*)
      r="$(rand_hex 6)" || return 1
      printf '%s' "${v//__RAND6__/$r}"
      return 0
      ;;
  esac
  printf '%s' "$v"
}
