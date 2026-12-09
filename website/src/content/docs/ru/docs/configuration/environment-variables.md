---
title: Переменные окружения
description: Переменные, которые читают сервер и контейнер веб-клиента.
---

## Сервер

| Переменная | Действие |
|---|---|
| `COVE_CONFIG` | Путь к файлу конфигурации вместо `./config.toml` |
| `COVE_MASTER_PASSWORD` | Переопределяет `security.master_password`, чтобы секрет не хранился в файле (стиль 12-factor) |
| `COVE_BACKUP_PASSPHRASE` | Парольная фраза, которую использует `cove-server restore <file>` |
| `COVE_DATABASE_DSN` | Переопределяет `database.dsn` (строка подключения PostgreSQL, содержащая пароль) |
| `COVE_S3_ACCESS_KEY`, `COVE_S3_SECRET_KEY` | Переопределяют `storage.s3.access_key` и `storage.s3.secret_key` |
| `COVE_REDIS_URL` | Переопределяет `cluster.redis_url`, что включает [кластеризацию](/ru/docs/self-hosting/clustering/) |
| `GO_ENV=development` или `NODE_ENV=development` | Режим разработки: дополнительное журналирование и Swagger UI по адресу `/api/docs/` |

## Контейнер веб-клиента

| Переменная | Действие |
|---|---|
| `VITE_API_URL` | Публичный URL API. Подставляется в собранный JavaScript при запуске контейнера |

Всё остальное настраивается в `config.toml`. См. [справочник](../reference/).
