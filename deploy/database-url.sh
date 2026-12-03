#!/bin/sh
# Builds DATABASE_URL from its parts so the password is percent-encoded.
#
# Orchestrators that inject the password as a separate variable (the Kubernetes
# operator) cannot embed it in a URL themselves: a password containing @ : / #
# or % would rewrite the URL. Does nothing when DATABASE_URL is already set or
# OPENFLAKE_DB_HOST is not.
#
#   POSTGRES_PASSWORD, OPENFLAKE_DB_HOST, OPENFLAKE_DB_USER, OPENFLAKE_DB_NAME
#   OPENFLAKE_DB_PORT (default 5432)

build_database_url() {
  [ -z "${DATABASE_URL:-}" ] && [ -n "${OPENFLAKE_DB_HOST:-}" ] || return 0
  encoded="$(python3 -c \
    'import os, urllib.parse; print(urllib.parse.quote(os.environ["POSTGRES_PASSWORD"], safe=""), end="")')" || return 1
  DATABASE_URL="postgresql+asyncpg://${OPENFLAKE_DB_USER}:${encoded}@${OPENFLAKE_DB_HOST}:${OPENFLAKE_DB_PORT:-5432}/${OPENFLAKE_DB_NAME}"
  export DATABASE_URL
}
