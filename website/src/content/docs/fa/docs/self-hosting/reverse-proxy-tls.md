---
title: پراکسی معکوس و TLS
description: Cove را پشت Caddy یا nginx با HTTPS قرار دهید، و اینکه چه چیزی باید بیرون از پراکسی بماند.
---

مرورگرها برای میکروفون، دوربین و ضبط صفحه به HTTPS نیاز دارند، بنابراین هر کاربردی فراتر از localhost باید پشت TLS باشد.

## پراکسی چه چیزی را مدیریت می‌کند و چه چیزی را نه

| ترافیک | از پراکسی عبور می‌کند؟ |
|---|---|
| فایل‌های ایستای کلاینت وب | بله |
| REST API (`/api/*`) | بله |
| WebSocket (`/ws`) | بله، اما پراکسی باید هدرهای `Upgrade` را عبور دهد. این مسیر در `/ws` است، بیرون از `/api` |
| [فدراسیون](/fa/docs/self-hosting/federation/) (`/fed/*`، `/.well-known/cove/*`) | بله، فقط اگر آن را روشن کنید |
| رسانه‌ی WebRTC (UDP 50000-50100) | **خیر.** این پورت‌ها را مستقیم باز کنید |
| TURN (UDP 3478) | **خیر.** مستقیم باز کنید |

## Caddy

Caddy گواهی‌ها را خودکار می‌گیرد و WebSocket را بدون پیکربندی اضافه پراکسی می‌کند.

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

با این چیدمان، `VITE_API_URL=https://chat.example.com`، `server.frontend_origin = "https://chat.example.com"` و `server.trust_proxy_headers = true` را تنظیم کنید (Caddy مقدار `X-Forwarded-For` را بازنویسی می‌کند، پس IP واقعی کلاینت به محدودکننده‌ی نرخ می‌رسد). سپس کلاینت‌ها فقط با `chat.example.com` متصل می‌شوند؛ [اتصال کلاینت به سرور](/fa/docs/clients/connect/) را ببینید.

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

## فهرست بررسی

- `server.frontend_origin` دقیقاً با origin‌ای که کاربران در مرورگر باز می‌کنند، از جمله scheme، یکی باشد.
- `voice.public_ip` تنظیم شده باشد (یا `auto`) تا کلاینت‌ها نشانی رسانه‌ی در دسترس را دریافت کنند.
- محدودیت بارگذاری پراکسی دست‌کم برابر `server.max_file_size_mb` باشد.
- ورود را از طریق نشانی عمومی نهایی آزمایش کنید، چون کوکی‌های نشست به origin وابسته‌اند.
