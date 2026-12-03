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
open(p, "w").write(s)
PY
