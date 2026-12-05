#!/bin/sh
# Generates /data/homeserver.yaml once and switches its database from SQLite to the PostgreSQL service "db".
set -eu
if [ ! -f /data/homeserver.yaml ]; then
  /start.py generate
fi
python - <<'PY'
import re
p = "/data/homeserver.yaml"
s = open(p).read()
new = "database:\n  name: psycopg2\n  args:\n    user: synapse\n    password: synapse\n    database: synapse\n    host: db\n    cp_min: 5\n    cp_max: 10\n"
s = re.sub(r"database:\n  name: sqlite3\n  args:\n    database: [^\n]*\n", new, s)
# Load tests create many users and send fast from one address.
if "# bench limits" not in s:
    wide = "{per_second: 100000, burst_count: 100000}"
    s += "\n# bench limits\nfilter_timeline_limit: 5000\nenable_registration: true\nenable_registration_without_verification: true\n"
    s += "rc_message: %s\nrc_registration: %s\n" % (wide, wide)
    s += "rc_login:\n  address: %s\n  account: %s\n  failed_attempts: %s\n" % (wide, wide, wide)
    s += "rc_joins:\n  local: %s\n  remote: %s\nrc_joins_per_room: %s\n" % (wide, wide, wide)
    s += "rc_invites:\n  per_room: %s\n  per_user: %s\n  per_issuer: %s\n" % (wide, wide, wide)
open(p, "w").write(s)
PY
