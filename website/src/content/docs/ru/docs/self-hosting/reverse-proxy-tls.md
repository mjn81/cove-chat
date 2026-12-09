---
title: Обратный прокси и TLS
description: Размещение Cove за Caddy или nginx с HTTPS и то, что должно оставаться вне прокси.
---

Браузерам нужен HTTPS для микрофона, камеры и захвата экрана, поэтому всё, что выходит за пределы localhost, должно работать через TLS.

## Что обрабатывает прокси, а что нет

| Трафик | Через прокси? |
|---|---|
| Статические файлы веб-клиента | Да |
| REST API (`/api/*`) | Да |
| WebSocket (`/ws`) | Да, но прокси должен пересылать заголовки `Upgrade`. Он находится по адресу `/ws`, вне `/api` |
| [Федерация](/ru/docs/self-hosting/federation/) (`/fed/*`, `/.well-known/cove/*`) | Да, только если вы её включите |
| Медиатрафик WebRTC (UDP 50000-50100) | **Нет.** Откройте эти порты напрямую |
| TURN (UDP 3478) | **Нет.** Откройте напрямую |

## Caddy

Caddy получает сертификаты автоматически и проксирует WebSocket без дополнительной настройки.

```text title="Caddyfile"
chat.example.com {
    @backend path /api/* /ws /fed/* /.well-known/cove/*
    handle @backend {
        reverse_proxy localhost:4000
    }
    handle {
        reverse_proxy localhost:3000
    }
}
```

При такой схеме задайте `VITE_API_URL=https://chat.example.com`, `server.frontend_origin = "https://chat.example.com"` и `server.trust_proxy_headers = true` (Caddy перезаписывает `X-Forwarded-For`, так что реальный IP клиента доходит до ограничителя частоты запросов). Клиенты тогда подключаются просто по `chat.example.com`; см. [Подключение клиента к серверу](/ru/docs/clients/connect/).

## nginx

```nginx title="/etc/nginx/conf.d/cove.conf"
server {
    listen 443 ssl http2;
    server_name chat.example.com;
    # ssl_certificate / ssl_certificate_key from certbot or your CA

    # The REST API, the WebSocket (/ws) and, for federation, /fed/ and /.well-known/cove/ go to the server.
    location ~ ^/(api/|ws$|fed/|\.well-known/cove/) {
        proxy_pass http://127.0.0.1:4000;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_read_timeout 3600s;   # keep long-lived WebSockets open
        client_max_body_size 110m;  # at least server.max_file_size_mb
    }

    location / {
        proxy_pass http://127.0.0.1:3000;
    }
}
```

## Контрольный список

- `server.frontend_origin` в точности совпадает с источником, который пользователи открывают в браузере, включая схему.
- Задан `voice.public_ip` (или `auto`), чтобы клиенты получали доступный адрес для медиатрафика.
- Лимит загрузки в прокси не меньше `server.max_file_size_mb`.
- Проверьте вход через окончательный публичный URL, так как cookie сессии привязаны к источнику.
