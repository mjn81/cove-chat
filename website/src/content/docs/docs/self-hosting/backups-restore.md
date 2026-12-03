---
title: Backups and restore
description: What to back up, how the owner downloads an encrypted backup, and how to restore it.
---

## What to back up

| Item | Why |
|---|---|
| `data/` (database in `data/db`, uploads in `data/uploads`) | All server state |
| `config.toml` | Includes the master password and TURN secret generated on first start |
| PostgreSQL database (when `database.driver = "postgres"`) | Take a `pg_dump`; see [Database and file storage](/docs/configuration/database-and-storage/) |
| S3 bucket (when `storage.backend = "s3"`) | Uploaded files live there, not in `data/uploads` |

:::danger
Without the master password the database cannot be decrypted. Store it in a password manager, separately from the data backups.
:::

## Admin panel backup

The server owner can download an **encrypted backup** from the *Server admin* tab. It asks for the owner's password and a backup passphrase you choose. The file ends in `.cove-backup`.

On BadgerDB the file holds Badger's stream format; on PostgreSQL it holds a portable, checksummed format. A PostgreSQL backup restores on either engine. A Badger backup cannot be restored into a PostgreSQL install directly: restore it on a BadgerDB install and run `cove-server migrate-db --to postgres`. The backup contains records only; uploaded files are backed up separately (disk or bucket).

## Restore

Stop the server, then restore into an empty data directory:

```bash
COVE_BACKUP_PASSPHRASE='your passphrase' ./cove-server restore file.cove-backup
```

If the database already has data the command refuses to run. Add `--force` to merge the backup into existing data.

## File-level backups

For disk snapshots or `rsync`, stop the server (or snapshot the filesystem atomically) so BadgerDB files are consistent.

## Lost owner login

Set `admin.owner_username` in `config.toml` to an existing username and restart. That account becomes the owner and the previous owner becomes an admin.
