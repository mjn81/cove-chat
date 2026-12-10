---
title: Database and file storage
description: Choose BadgerDB or PostgreSQL for the data and the local disk or any S3-compatible service for uploads; trade-offs, encryption, migration and backups.
---

Cove keeps two kinds of data: records (accounts, channels, messages, settings) in a **database**, and uploaded files in **file storage**. Both are chosen in `config.toml`. The defaults, BadgerDB and the local disk, need nothing installed and are what every existing install already uses. Every Cove feature works the same on every combination.

## Choosing

| | BadgerDB (default) | PostgreSQL |
|---|---|---|
| Setup | None; embedded in the server | A PostgreSQL 14+ server you run or rent |
| Best for | One server, small to medium communities, air-gapped installs | Managed databases, `pg_dump` backups, data beyond one disk, ops teams that already run Postgres |
| Backups | Files in `data/db` while stopped, or the admin backup | `pg_dump`, snapshots, point-in-time recovery, or the admin backup |
| Encryption at rest | Whole database encrypted by Cove | Every value encrypted by Cove, keys are not (see below) |

| | Local disk (default) | S3-compatible |
|---|---|---|
| Setup | None | A bucket on AWS S3, MinIO, Ceph, Cloudflare R2, Garage and similar |
| Best for | One server | Large uploads, several disks or regions, object-store backups and lifecycle rules |
| Downloads | Served by Cove | Served by Cove with Range support, or redirected to a presigned link |

## Configuration

```toml
[database]
driver = "badger"     # badger | postgres
path = "./data/db"    # badger
dsn = ""              # postgres; or COVE_DATABASE_DSN
max_conns = 20
schema = "public"

[storage]
backend = "local"     # local | s3
upload_dir = "./data/uploads"

[storage.s3]
endpoint = ""         # host[:port] or URL; empty means AWS
bucket = ""
region = ""
access_key = ""       # or COVE_S3_ACCESS_KEY
secret_key = ""       # or COVE_S3_SECRET_KEY
use_ssl = true
prefix = "cove/"
addressing = "auto"   # auto | path | virtual
presign_downloads = false
public_endpoint = ""  # where browsers reach the bucket, for presigned links
sse = ""              # "" | "AES256"
```

Step-by-step setup for AWS S3, MinIO, Cloudflare R2, Backblaze B2, Wasabi and Garage, with the permissions the key needs, is in [S3 file storage](/docs/self-hosting/s3-storage/).

The full list of keys is in the [configuration reference](/docs/configuration/reference/).

Secrets can come from the environment, which overrides the file: `COVE_DATABASE_DSN`, `COVE_S3_ACCESS_KEY`, `COVE_S3_SECRET_KEY` (and `COVE_S3_ENDPOINT`, `COVE_S3_BUCKET`, `COVE_S3_REGION`). Cove never logs a DSN, a password or a key.

At start-up Cove checks the settings and refuses to start with a clear message on a bad driver, a missing DSN, an unreachable database, or a bucket that does not exist, is unreachable or cannot be written to (it never creates the bucket). It also refuses to start when the configured database is **empty but the other backend holds Cove data**, which is what happens if you change `driver` without migrating; the message prints the migrate command. The admin overview shows which database and storage the server runs on, and `/readyz` checks both.

## Encryption

- **BadgerDB**: the whole database is encrypted at rest with the server's data key.
- **PostgreSQL**: Cove encrypts every **value** itself with AES-256-GCM under the same data key, with a random nonce per value and the key bound in as authenticated data, so a value copied onto another key does not decrypt. The data key is stored in the database wrapped by a key derived from the master password. **Keys stay in plaintext**: they hold only IDs and structure (for example `m:<channel id>:<message id>`), never message text, names or addresses. Someone with read access to the database can therefore see that records exist and how they relate, but not their contents. If that metadata is sensitive for you, also use disk encryption and restrict database access.
- **S3**: uploaded files are encrypted by the clients before they are sent, so the bucket only holds ciphertext. `sse = "AES256"` additionally asks the service to encrypt objects at rest.

## S3 details

- Objects are named `<prefix><id>` (a random file ID); user-supplied names are never used.
- With `presign_downloads = false` Cove streams files itself and supports Range and conditional requests. With `true`, a member who passes the usual session and channel-membership check is redirected to a presigned link valid for five minutes; the redirect is never cached. The clients must be able to reach the endpoint (set `public_endpoint` when they use another address than Cove) and the bucket must allow your app's origin with CORS.
- Deleting a message, channel or account deletes the stored files it carried.
- Video transcoding uses a temporary local copy; nothing temporary is shared between servers.

## Migrating an existing server

Stop the server first. Both commands read the source from your current `config.toml` and never change it.

**Database, BadgerDB to PostgreSQL**

```bash
cove-server migrate-db --to postgres --dsn "postgres://cove:...@host:5432/cove?sslmode=require"
```

Then set `driver = "postgres"` and the DSN in `config.toml` and start the server. The command streams every record, then checks the count and a SHA-256 over all pairs in the source and the target, and fails loudly if they differ. It is safe to run again; if it was interrupted, run it with `--resume` to continue from the last key.

The reverse, `cove-server migrate-db --to badger --path ./data/db`, reads from the PostgreSQL database in `config.toml`.

**Files, local disk to S3**

```bash
cove-server migrate-files --to s3
```

It copies every blob, verifies size and SHA-256, and keeps the originals; delete them yourself once you are happy. Then set `backend = "s3"`. `--to local` copies back. File records need no change: blobs are found by their ID.

## Backups per engine

| Engine | Admin panel backup (`.cove-backup`) | Other backups |
|---|---|---|
| BadgerDB | Badger stream format | Copy `data/db` while the server is stopped |
| PostgreSQL | Portable format (`COVEKV1`, checksummed) | `pg_dump` or snapshots; values stay encrypted |

A Badger-format backup cannot be restored into a PostgreSQL install directly: restore it on a BadgerDB install and run `migrate-db`. A PostgreSQL (portable) backup restores on either engine. Backups of uploaded files are the job of your storage: `rsync` for the local disk, bucket versioning or `mc mirror` for S3.

A complete example with PostgreSQL and MinIO is in `examples/docker-compose/cloud/`.
