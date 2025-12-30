#!/usr/bin/env bash
set -e

PASSWORD="$1"
KEYS_DIR="$2"
BIN_DIR="$3"

if [ -z "$PASSWORD" ] || [ -z "$KEYS_DIR" ] || [ -z "$BIN_DIR" ]; then
  echo "Usage: bls_expect.sh <password> <keys_dir> <bin_dir>"
  exit 1
fi

mkdir -p "$KEYS_DIR"

expect <<EOF
spawn $BIN_DIR/geth bls account new --datadir $KEYS_DIR
expect "Password:"
send "$PASSWORD\r"
expect "Repeat password:"
send "$PASSWORD\r"
expect eof
EOF
