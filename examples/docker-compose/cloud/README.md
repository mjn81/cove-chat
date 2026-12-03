# Cove with PostgreSQL and S3 storage (single node)

This example runs Cove with its data in PostgreSQL 17 and its uploaded files in an S3 bucket served by SeaweedFS, instead of the default
embedded database and local disk.

```sh
cp .env.example .env     # edit the four values
docker compose up -d
```

Cove is then on port 4000. Put a reverse proxy with TLS in front of it for real use (see the self-hosting docs).

## What is where

| Data | Where | Note |
| --- | --- | --- |
| Accounts, messages, settings | PostgreSQL volume `pgdata` | Values are encrypted by Cove; keys are not (see "Database and file storage" in the docs) |
| Uploaded files | SeaweedFS volume `s3data`, bucket `cove`, keys `cove/<id>` | Files are encrypted by the clients before upload |
| Secrets | `.env` | Never commit it |

## Back up

- Database: use `pg_dump` (the values stay encrypted by Cove) or the admin panel's backup button (portable format).
- Files: mirror the bucket with `mc mirror`.
- Keep the master password: without it neither is readable.

## Moving an existing install here

Stop the old server, then on a machine with its `config.toml` and data directory:

```sh
cove-server migrate-db --to postgres --dsn "postgres://cove:...@host:5432/cove"
cove-server migrate-files --to s3
```

then switch `[database]` and `[storage]` as printed by the commands.

## Scaling note

This is one Cove node. The database and file layers can be shared, but Cove's live state (WebSocket connections,
calls, sessions) is per process, so do not run several nodes behind one load balancer yet.
