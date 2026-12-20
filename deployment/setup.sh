#!/bin/sh
set -eu
cd "$(dirname "$0")"
umask 077
mkdir credentials
cd credentials
openssl rand -hex 32 > admin
openssl rand -hex 32 > runtime
printf 'postgres://postgres:%s@db/sealr?sslmode=disable\n' "$(cat admin)" > admin.dsn
printf 'postgres://sealr:%s@db/sealr?sslmode=disable\n' "$(cat runtime)" > runtime.dsn
# Containers use distinct UIDs. Parent directory stays private on the host.
chmod 444 admin runtime admin.dsn runtime.dsn
