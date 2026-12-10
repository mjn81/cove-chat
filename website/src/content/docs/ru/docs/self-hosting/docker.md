---
title: Docker и Compose
description: Запуск Cove из опубликованных образов Docker или их сборка из исходного кода.
---

Развертывание состоит из двух образов:

| Образ | Содержимое | Порт |
|---|---|---|
| `ghcr.io/cove-suite/covechat-server` | Сервер на Go | 4000 и UDP-порты |
| `ghcr.io/cove-suite/covechat-webclient` | nginx, раздающий веб-клиент | 80 (проброшен на 3000) |

## Файл compose для продакшена

```yaml title="docker-compose.yml"
services:
  backend:
    image: ghcr.io/cove-suite/covechat-server:latest
    ports:
      - "4000:4000"
      - "3478:3478/udp"
      - "50000-50100:50000-50100/udp"
      - "9090:9090/udp"
    volumes:
      - ./data:/app/data
      - ./config.toml:/app/config.toml
    restart: unless-stopped

  frontend:
    image: ghcr.io/cove-suite/covechat-webclient:latest
    ports:
      - "3000:80"
    environment:
      - VITE_API_URL=https://chat.example.com
    depends_on:
      - backend
    restart: unless-stopped
```

- В `./data` хранятся база данных и загрузки. **Делайте её резервную копию.**
- `./config.toml` — ваша конфигурация. Начните с [`config.toml.example`](../../configuration/reference/).
- `VITE_API_URL` подставляется в веб-клиент при запуске контейнера, поэтому один образ подходит для любого домена.

## Закрепление версий

`latest` удобен для пробного запуска. В продакшене закрепите тег релиза и обновляйтесь осознанно. См. [Обновление](../upgrading/).

## Переменные окружения

Секреты можно не хранить в `config.toml`:

```yaml
    environment:
      - COVE_MASTER_PASSWORD=${COVE_MASTER_PASSWORD}
```

Полный список см. в разделе [Переменные окружения](../../configuration/environment-variables/).

## Самостоятельная сборка образов

Из клона репозитория корневой `docker-compose.yml` собирает оба образа из исходного кода:

```bash
docker compose up -d --build
```
