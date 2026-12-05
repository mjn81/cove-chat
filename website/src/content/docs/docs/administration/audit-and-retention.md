---
title: Audit log and message retention
description: Verify and export the tamper-evident audit log, and delete old messages and their files automatically.
---

## Tamper-evident audit log

Every admin and policy action (invites, setting changes, role changes, backups, retention changes and purges) is written to the audit log. Each entry carries a `prev_hash` and a `hash`: the hex SHA-256 of the previous entry's hash followed by the canonical JSON of the entry itself. Changing an entry, or removing one from the middle, breaks every link after it. Entries written before this feature existed are chained, oldest first, the first time the server starts.

In **Admin > Overview**:

- **Verify chain** recomputes the whole chain on the server. It reports how many entries were checked, or the ID of the first entry that does not match. If entries were removed from the very end of the log the chain is still consistent, but it no longer ends at the stored head, and the check says so.
- **Export** downloads the log as JSON Lines, oldest first, together with a `.sha256` file in `sha256sum` format. The browser computes the checksum itself and compares it with the one the server sent before saving anything. The export is itself an audit entry.

Both are admin-only and also available over the API:

```bash
curl -H "Authorization: Bearer $TOKEN" https://chat.example.com/api/admin/audit/verify
# {"ok":true,"entries":128}

curl -OJ -D - -H "Authorization: Bearer $TOKEN" https://chat.example.com/api/admin/audit/export
# X-Cove-Audit-Head: <hash of the newest entry>
# X-Cove-Export-SHA256: <sha256 of the body>
```

Check an exported file later with `sha256sum -c cove-audit-….jsonl.sha256`. To make the log tamper-evident against someone who controls the server, keep the `X-Cove-Audit-Head` value (or the export) somewhere the server cannot change: the chain proves the log is internally consistent, an off-server copy proves it is the one you saw.

## Message retention

Retention is off by default. The owner sets the server default in **Admin > Settings > Message retention** ("Delete messages after", in days; 0 turns it off). Changing it needs the owner password, takes effect at the next hourly run without a restart, and is written to `config.toml`. You can also set it in the file directly:

```toml
[retention]
messages_days = 90   # 0 keeps everything
```

Channel owners and admins can choose a period for their own channel in **Channel settings > Message retention**: the server default, keep forever, or 30, 90, 180 or 365 days. **The stricter value always wins**, so a channel can shorten retention but never keep messages longer than the server default. "Keep forever" only has an effect when the server default is also 0.

A job runs at start-up and then every hour. It deletes expired messages in bounded batches together with their files (the stored blob, the file record and the Files-tab index entry), and it also removes files whose message is already gone and that are older than the period. Whisper chats are never stored and are not touched. Each run that deleted something writes one `retention.purge` audit entry with counts per channel only, never content or names. Channel retention changes are audited too, as `channel.retention`.

Channel info shows "Messages are deleted after N days" when a period applies, and **Admin > Overview** shows the server default. Lowering the period deletes older messages at the next run, and deleted messages cannot be recovered.

## Channel Files tab

Channel info has a **Files** tab with filters (All, Media, Audio, Documents), a media grid, a document list, a name search and **Load more**. File names, captions and thumbnails are inside the encrypted messages, so the client decrypts them; the server only lists files by channel (`GET /api/channels/{id}/files`, members only). A file disappears from the tab when its message is deleted or purged.
