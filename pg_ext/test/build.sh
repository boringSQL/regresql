#!/usr/bin/env bash
#
# Compile pg_regresql in throwaway postgres containers.
#
#   pg_ext/test/build.sh                     # 16 17 18 19
#   VERSIONS="19" pg_ext/test/build.sh
#   KEEP=1 pg_ext/test/build.sh              # keep the containers
#
# Needs docker and network access (image pull, apt). Exits non-zero on failure.

set -uo pipefail

EXT=$(cd "$(dirname "$0")/.." && pwd)
VERSIONS=${VERSIONS:-"16 17 18 19"}
KEEP=${KEEP:-0}
LOGDIR=$(mktemp -d "${TMPDIR:-/tmp}/regresql-build.XXXXXX")
FAILED=0

fail() { printf '  FAIL  %s\n' "$*"; FAILED=1; }
pass() { printf '  ok    %s\n' "$*"; }

for v in $VERSIONS; do
	c=regresql-build$v
	printf '== PostgreSQL %s (%s)\n' "$v" "$c"
	docker rm -f "$c" >/dev/null 2>&1
	docker run -d --name "$c" -e POSTGRES_PASSWORD=pw "postgres:$v" >/dev/null || { fail "start $c"; continue; }

	docker exec "$c" bash -c "apt-get update -qq && apt-get install -y -qq build-essential postgresql-server-dev-$v" >"$LOGDIR/apt$v.log" 2>&1 \
		|| { fail "apt install"; continue; }

	docker exec "$c" rm -rf /build
	docker exec "$c" mkdir /build
	(cd "$EXT" && COPYFILE_DISABLE=1 tar --no-xattrs --exclude='.DS_Store' --exclude='._*' \
		--exclude='*.zip' --exclude=test --exclude=prototypes --exclude='*.md' \
		--exclude='*.o' --exclude='*.so' --exclude='*.bc' -cf - .) | docker exec -i "$c" tar -xf - -C /build

	if docker exec "$c" bash -c "cd /build && make USE_PGXS=1" >"$LOGDIR/build$v.log" 2>&1; then
		pass "build"
	else
		fail "build (see $LOGDIR/build$v.log)"
		tail -20 "$LOGDIR/build$v.log" | sed 's/^/        /'
	fi
	if grep 'warning:' "$LOGDIR/build$v.log" | grep -v 'overriding recipe\|ignoring old recipe' | grep -q .; then
		fail "compiler warnings:"
		grep 'warning:' "$LOGDIR/build$v.log" | grep -v 'overriding recipe\|ignoring old recipe' | sed 's/^/        /'
	else
		pass "no compiler warnings"
	fi
	[ "$KEEP" = 1 ] || docker rm -f "$c" >/dev/null 2>&1
done

printf 'logs: %s\n' "$LOGDIR"
exit $FAILED
