#!/bin/sh
set -e

# Bind mounts are often root-owned on the host; normalize to 1000:1000 for shared volumes.
uid="${APP_UID:-1000}"
gid="${APP_GID:-1000}"
data_dir="${DATA_DIR:-/data}"
mkdir -p "$data_dir"
chown -R "${uid}:${gid}" "$data_dir"

exec su-exec "${uid}:${gid}" "$@"