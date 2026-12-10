#!/usr/bin/env bash
# Runs the Go queue worker on the "go" queue, where scalpels/graft sends the
# PHP jobs marked #[Ported].
set -euo pipefail
cd "$(dirname "$0")"
export PHPRC="$PWD/php.ini"
exec ./app queue:work --sleep 1
