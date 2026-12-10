#!/usr/bin/env bash
# Start the Unicorn Proxy workspace.
#
#   ./run.sh                          # listen on :8080, database unicorn.db
#   UP_ADDR=127.0.0.1:9000 ./run.sh   # any environment override works
#
# The frontend is embedded in the binary, so the server can be started from
# any working directory.
set -e
cd "$(dirname "$0")"
exec go run ./cmd/server \
	-addr "${UP_ADDR:-:8080}" \
	-db "${UP_DB:-unicorn.db}" \
	-shared-port "${UP_SHARED_PORT:-18792}" \
	-port-start "${UP_PORT_START:-20000}" \
	-port-end "${UP_PORT_END:-20999}" \
	-idle-minutes "${UP_IDLE_MINUTES:-60}" \
	-per-user-limit "${UP_PER_USER_PORT_LIMIT:-200}"
