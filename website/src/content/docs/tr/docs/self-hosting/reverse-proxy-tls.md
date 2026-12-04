---
title: Ters proxy ve TLS
description: Cove'u Caddy veya nginx arkasına HTTPS ile alın ve proxy'nin dışında kalması gerekenleri öğrenin.
---

Tarayıcılar mikrofon, kamera ve ekran görüntüsü almak için HTTPS'e ihtiyaç duyar, bu yüzden localhost ötesinde her şey TLS arkasında olmalıdır.

## Proxy'nin üstlendiği ve üstlenemediği

| Trafik | Proxy üzerinden mi? |
|---|---|
| Web istemcisi statik dosyaları | Evet |
| REST API (`/api/*`) | Evet |
| WebSocket (`/ws`) | Evet, ancak proxy `Upgrade` başlıklarını iletmeli. `/api` dışında, `/ws` yolunda bulunur |
| [Federasyon](../federation/) (`/fed/*`, `/.well-known/cove/*`) | Evet, yalnızca açtıysanız |
| WebRTC medyası (UDP 50000-50100) | **Hayır.** Bu bağlantı noktalarını doğrudan açın |
| TURN (UDP 3478) | **Hayır.** Doğrudan açın |

## Caddy

Caddy sertifikaları otomatik olarak alır ve WebSockets proxy'sini ek yapılandırma olmadan halleder.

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

Bu düzende `VITE_API_URL=https://chat.example.com`, `server.frontend_origin = "https://chat.example.com"` ve `server.trust_proxy_headers = true` ayarlayın (Caddy `X-Forwarded-For` üzerine yazar, böylece gerçek istemci IP'si hız sınırlandırıcıya ulaşır). İstemciler daha sonra yalnızca `chat.example.com` ile bağlanır; bkz. [İstemciyi sunucuya bağlama](../../clients/connect/).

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

## Yapılacaklar listesi

- `server.frontend_origin`, kullanıcıların tarayıcıda açtığı origin ile şeması dahil birebir aynı olmalı.
- İstemcilerin erişilebilir bir medya adresi alması için `voice.public_ip` ayarlanmış olsun (veya `auto`).
- Proxy'nin yükleme sınırı en az `server.max_file_size_mb` kadar olmalı.
- Son genel URL üzerinden oturum açmayı test edin, çünkü oturum çerezleri origin'e bağlıdır.
