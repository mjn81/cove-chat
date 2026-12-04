---
title: Ortam değişkenleri
description: Sunucunun ve web istemcisi kapsayıcısının okuduğu değişkenler.
---

## Sunucu

| Değişken | Etkisi |
|---|---|
| `COVE_CONFIG` | `./config.toml` yerine yapılandırma dosyasının yolu |
| `COVE_MASTER_PASSWORD` | `security.master_password` değerini geçersiz kılar; böylece sır dosyanın dışında kalabilir (12-factor tarzı) |
| `COVE_BACKUP_PASSPHRASE` | `cove-server restore <file>` komutunun kullandığı parola |
| `COVE_DATABASE_DSN` | `database.dsn` değerini geçersiz kılar (parola taşıyan PostgreSQL bağlantı dizesi) |
| `COVE_S3_ACCESS_KEY`, `COVE_S3_SECRET_KEY` | `storage.s3.access_key` ve `storage.s3.secret_key` değerlerini geçersiz kılar |
| `COVE_REDIS_URL` | `cluster.redis_url` değerini geçersiz kılar; bu da [kümelemeyi](../../self-hosting/clustering/) açar |
| `GO_ENV=development` veya `NODE_ENV=development` | Geliştirme modu: `/api/docs/` altında ekstra günlükler ve Swagger arayüzü |

## Web istemcisi kapsayıcısı

| Değişken | Etkisi |
|---|---|
| `VITE_API_URL` | API'nin genel adresi. Kapsayıcı başladığında derlenmiş JavaScript'in içinde değiştirilir |

Diğer her şey `config.toml` içinde yapılandırılır. Bkz. [başvuru](../reference/).
