---
title: S3 file storage
description: Store uploaded files in AWS S3, MinIO, Cloudflare R2, Backblaze B2, Wasabi, Garage or any S3-compatible service. Setup, permissions, presigned downloads, migration and troubleshooting.
---

By default Cove keeps uploaded files on the server's disk. Set `storage.backend = "s3"` to keep them in an S3 bucket instead. You need this for a [cluster](/docs/self-hosting/clustering/), and it is useful when uploads outgrow one disk or you want the provider's replication and lifecycle rules.

Files are encrypted by the clients before they are uploaded, so the bucket only ever holds ciphertext. Objects are named `<prefix><random id>`; file names never reach the bucket.

## Before you start

1. **Create the bucket yourself.** Cove never creates it. Keep it private: no public ACL, no public bucket policy.
2. **Create an access key** that is limited to that bucket (see [permissions](#permissions)).
3. Decide on a `prefix`. The default `cove/` keeps Cove's objects in one folder, so the bucket can be shared with other things. Do not change it later: existing files are looked up under the prefix.

At start-up Cove connects to the bucket and writes and deletes a tiny test object. It refuses to start, and says why, when the bucket does not exist, the endpoint is unreachable, the keys are wrong, or the keys cannot write or delete.

## Settings

```toml
[storage]
backend = "s3"

[storage.s3]
endpoint = ""            # host[:port] or http(s)://host[:port]; empty means AWS S3
bucket = "my-cove-files"
region = "us-east-1"
access_key = ""          # or COVE_S3_ACCESS_KEY
secret_key = ""          # or COVE_S3_SECRET_KEY
use_ssl = true           # ignored when endpoint is a URL: its scheme wins
prefix = "cove/"
addressing = "auto"      # auto | path | virtual
presign_downloads = false
public_endpoint = ""     # see "Presigned downloads"
sse = ""                 # "" | "AES256"
```

Every key can be set in `config.toml`. The environment variables `COVE_S3_ENDPOINT`, `COVE_S3_BUCKET`, `COVE_S3_REGION`, `COVE_S3_ACCESS_KEY` and `COVE_S3_SECRET_KEY` override the file; put the keys there rather than in the file. See the [configuration reference](/docs/configuration/reference/) for every key.

- **endpoint**: a bare host (`minio:9000`) uses `use_ssl` to pick http or https. A URL (`http://minio:9000`) decides for itself. No path is allowed: `https://host/bucket` is refused.
- **region**: must be the region the bucket is in for AWS, Backblaze B2 and Wasabi, because requests are signed for it. MinIO accepts any name (`us-east-1`), R2 wants `auto`.
- **addressing**: `auto` uses virtual-hosted style (`bucket.host`) for AWS and path style (`host/bucket`) for everything else, which is what MinIO, R2, B2, Wasabi, Garage and Ceph need. Set `path` or `virtual` only if your service insists.

## AWS S3

```toml
[storage.s3]
bucket = "my-cove-files"
region = "eu-central-1"       # the bucket's region
prefix = "cove/"
# keys: COVE_S3_ACCESS_KEY / COVE_S3_SECRET_KEY
```

Leave `endpoint` empty. Create a bucket with *Block all public access* on, and an IAM user with this policy (replace the bucket name):

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["s3:ListBucket", "s3:GetBucketLocation", "s3:ListBucketMultipartUploads"],
      "Resource": "arn:aws:s3:::my-cove-files"
    },
    {
      "Effect": "Allow",
      "Action": ["s3:GetObject", "s3:PutObject", "s3:DeleteObject", "s3:AbortMultipartUpload", "s3:ListMultipartUploadParts"],
      "Resource": "arn:aws:s3:::my-cove-files/cove/*"
    }
  ]
}
```

The second `Resource` must match your `prefix` (`cove/*`). On EC2 or ECS you still need an access key: Cove does not use instance roles.

## MinIO

```toml
[storage.s3]
endpoint = "http://minio:9000"   # or "minio:9000" with use_ssl = false
bucket = "cove"
region = "us-east-1"
prefix = "cove/"
```

Create the bucket and a user with the console or `mc`:

```bash
mc alias set local http://minio:9000 ADMIN_USER ADMIN_PASSWORD
mc mb local/cove
mc admin user svcacct add local ADMIN_USER --access-key cove-access --secret-key 'change-me-at-least-8-chars'
```

(A service account inherits the parent's rights. For a stricter setup attach a policy that allows only the `cove` bucket.) A complete Docker example with PostgreSQL is in `examples/docker-compose/cloud/`.

## Cloudflare R2

```toml
[storage.s3]
endpoint = "https://<account-id>.r2.cloudflarestorage.com"
bucket = "cove"
region = "auto"
prefix = "cove/"
```

Create an R2 API token with *Object Read & Write* for the bucket; the token gives you the access key id and secret. Use the S3 API endpoint, not the public `r2.dev` URL.

## Backblaze B2, Wasabi, Garage and others

| Service | endpoint | region |
|---|---|---|
| Backblaze B2 | `https://s3.<region>.backblazeb2.com` | the `<region>` from that URL, for example `us-west-004` |
| Wasabi | `https://s3.<region>.wasabisys.com` | the bucket's region, for example `eu-central-1` |
| Garage | `http://garage:3900` | the `s3_region` of your Garage config (default `garage`) |
| Ceph RGW, SeaweedFS | your gateway URL | `us-east-1` |

For all of them leave `addressing = "auto"` (path style).

## Permissions

The access key needs, on the bucket: list, get, put and delete objects, and for large files the multipart actions (abort and list parts). It does not need to create or delete buckets, change policies, or touch other prefixes. Cove checks write and delete access at start-up.

Files are uploaded as a stream in 16 MiB parts, so a large upload never sits in the server's memory. If an upload fails halfway, the incomplete parts are aborted; add a lifecycle rule that aborts incomplete multipart uploads after a few days as a safety net.

## Downloads

By default Cove streams every download through the server after checking the session and channel membership. Range requests (seeking in videos), conditional requests and ETags work, so playback behaves like it does on local disk. Responses are `Cache-Control: private, no-cache`: a browser may reuse its copy, but only after revalidating.

### Presigned downloads

With `presign_downloads = true`, a member who passes the same session and membership check is redirected (HTTP 302, never cached) to a link that is valid for five minutes, and the bytes flow straight from the bucket. Someone who is not a member gets a 403 and no link. Use it to take download traffic off the server. It needs two things:

1. **Browsers must reach the bucket.** If Cove talks to `minio:9000` inside Docker, set `public_endpoint = "https://files.example.com"` to the address browsers use; links are then signed for that address. `public_endpoint` requires `region`.
2. **The bucket must allow your app's origin (CORS).** The web client and the desktop app fetch files with a script, so the bucket answers a cross-origin request. Example for MinIO and AWS (`cors.json`):

```json
[
  {
    "AllowedOrigins": ["https://chat.example.com"],
    "AllowedMethods": ["GET", "HEAD"],
    "AllowedHeaders": ["*"],
    "ExposeHeaders": ["Content-Length", "Content-Range", "ETag", "Accept-Ranges"],
    "MaxAgeSeconds": 3600
  }
]
```

If either is awkward, leave presigning off: nothing else is lost.

## When a message, channel or account is deleted

Deleting a message deletes the file it carried: the object in the bucket and its record. Deleting a channel deletes every file uploaded to it, including uploads that were never sent. Deleting an account deletes its profile pictures. Retention rules (`Retention` in a channel's settings) delete the files of expired messages the same way. Resetting the server from the admin panel removes every Cove object under the prefix (and, with no prefix set, only objects named like Cove files).

If a delete fails because the service is unreachable, the object is left and the problem is logged; nothing is silently reported as deleted.

## Moving files between local disk and S3

Stop the server, then:

```bash
cove-server migrate-files --to s3      # local disk -> bucket
cove-server migrate-files --to local   # bucket -> local disk
```

Each file is copied as a stream, then read back and compared by size and SHA-256. Nothing is deleted from the source. A file already in the target with identical content is skipped, so after an interruption you simply run the command again. When it ends, set `storage.backend` as the message says and start the server. Delete the old copies when you are happy.

## Clusters

Every node of a [cluster](/docs/self-hosting/clustering/) must use the same bucket, prefix and credentials. Cove refuses to start a cluster node on local storage.

## Troubleshooting

| Start-up message | Cause |
|---|---|
| `bucket "x" does not exist` | Create it; Cove never does. Check the name and `region`. |
| `The request signature we calculated does not match` | Wrong secret key, or a `region` that does not match the bucket (AWS, B2, Wasabi). |
| `Access Denied` while listing | The key may not list the bucket (`s3:ListBucket`). |
| `reachable but cannot be written to` | The key is read-only, or the policy does not cover the prefix. |
| `accepts uploads but not deletes` | Add `s3:DeleteObject`. |
| `http: server gave HTTP response to HTTPS client` | The service speaks plain http: use `http://` in `endpoint`, or `use_ssl = false`. |
| `endpoint ... must not have a path` | Put only the scheme and host in `endpoint`. |
| `x509: certificate signed by unknown authority` | The service uses a private CA: install it on the Cove host. |

The admin overview shows that the server runs on S3, and `/readyz` fails while the bucket is unreachable.
