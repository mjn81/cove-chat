---
title: Environment variables
description: Variables read by the server and the web client container.
---

## Server

| Variable | Effect |
|---|---|
| `COVE_CONFIG` | Path to the config file, instead of `./config.toml` |
| `COVE_MASTER_PASSWORD` | Overrides `security.master_password`, so the secret can stay out of the file (12-factor style) |
| `COVE_BACKUP_PASSPHRASE` | Passphrase used by `cove-server restore <file>` |
| `COVE_DATABASE_DSN` | Overrides `database.dsn` (PostgreSQL connection string, which holds a password) |
| `COVE_S3_ACCESS_KEY`, `COVE_S3_SECRET_KEY` | Override `storage.s3.access_key` and `storage.s3.secret_key` |
| `COVE_S3_ENDPOINT`, `COVE_S3_BUCKET`, `COVE_S3_REGION` | Override `storage.s3.endpoint`, `storage.s3.bucket` and `storage.s3.region` |
| `COVE_REDIS_URL` | Overrides `cluster.redis_url`, which turns [clustering](/docs/self-hosting/clustering/) on |
| `GO_ENV=development` or `NODE_ENV=development` | Development mode: extra logging and Swagger UI at `/api/docs/` |

## Web client container

| Variable | Effect |
|---|---|
| `VITE_API_URL` | Public URL of the API. Replaced inside the built JavaScript when the container starts |

Everything else is configured in `config.toml`. See the [reference](../reference/).
