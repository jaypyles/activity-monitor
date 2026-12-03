#!/bin/sh
set -e

# Bind mounts are often root-owned on the host; ensure the runtime user can write SQLite.
runtime_user="${APP_USER:-app}"
data_dir="${DATA_DIR:-/data}"
mkdir -p "$data_dir"
chown -R "${runtime_user}:${runtime_user}" "$data_dir"

exec su-exec "${runtime_user}" "$@"