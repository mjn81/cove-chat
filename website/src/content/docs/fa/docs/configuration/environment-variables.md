---
title: متغیرهای محیطی
description: متغیرهایی که سرور و کانتینر کلاینت وب می‌خوانند.
---

## سرور

| متغیر | اثر |
|---|---|
| `COVE_CONFIG` | مسیر فایل پیکربندی، به‌جای `./config.toml` |
| `COVE_MASTER_PASSWORD` | `security.master_password` را بازنویسی می‌کند، تا راز بتواند خارج از فایل بماند (سبک 12-factor) |
| `COVE_BACKUP_PASSPHRASE` | عبارت رمز مورد استفادهٔ `cove-server restore <file>` |
| `COVE_DATABASE_DSN` | `database.dsn` را بازنویسی می‌کند (رشتهٔ اتصال PostgreSQL که شامل رمز عبور است) |
| `COVE_S3_ACCESS_KEY`، `COVE_S3_SECRET_KEY` | `storage.s3.access_key` و `storage.s3.secret_key` را بازنویسی می‌کنند |
| `COVE_REDIS_URL` | `cluster.redis_url` را بازنویسی می‌کند، که [خوشه‌بندی](/fa/docs/self-hosting/clustering/) را روشن می‌کند |
| `GO_ENV=development` یا `NODE_ENV=development` | حالت توسعه: گزارش‌گیری بیشتر و Swagger UI در `/api/docs/` |

## کانتینر کلاینت وب

| متغیر | اثر |
|---|---|
| `VITE_API_URL` | نشانی عمومی API. هنگام راه‌اندازی کانتینر، درون JavaScript ساخته‌شده جایگزین می‌شود |

هر چیز دیگر در `config.toml` پیکربندی می‌شود. [مرجع](../reference/) را ببینید.
