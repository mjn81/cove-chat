---
title: الوكيل العكسي وTLS
description: ضع Cove خلف Caddy أو nginx مع HTTPS، وما الذي يجب أن يبقى خارج الوكيل.
---

تحتاج المتصفحات إلى HTTPS للميكروفون والكاميرا والتقاط الشاشة، لذا يجب أن يعمل أي نشر يتجاوز localhost خلف TLS.

## ما يتولاه الوكيل وما لا يستطيع

| حركة المرور | عبر الوكيل؟ |
|---|---|
| الملفات الثابتة لعميل الويب | نعم |
| REST API (`/api/*`) | نعم |
| WebSocket (`/ws`) | نعم، لكن يجب أن يمرّر الوكيل ترويسات `Upgrade`. وهو موجود عند `/ws`، خارج `/api` |
| [الاتحاد](/ar/docs/self-hosting/federation/) (`/fed/*`، `/.well-known/cove/*`) | نعم، فقط إذا فعّلته |
| وسائط WebRTC (UDP 50000-50100) | **لا.** افتح هذه المنافذ مباشرة |
| TURN (UDP 3478) | **لا.** افتحه مباشرة |

## Caddy

يحصل Caddy على الشهادات تلقائيًا ويمرّر WebSocket دون أي إعداد إضافي.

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

مع هذا التخطيط اضبط `VITE_API_URL=https://chat.example.com` و`server.frontend_origin = "https://chat.example.com"` و`server.trust_proxy_headers = true` (يستبدل Caddy قيمة `X-Forwarded-For`، فيصل عنوان IP الحقيقي للعميل إلى محدِّد المعدل). عندها يتصل العملاء بـ `chat.example.com` فقط؛ راجع [ربط عميل بخادم](/ar/docs/clients/connect/).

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

## قائمة التحقق

- يطابق `server.frontend_origin` تمامًا الأصل الذي يفتحه المستخدمون في المتصفح، بما في ذلك البروتوكول.
- ضبط `voice.public_ip` (أو `auto`) حتى يتلقى العملاء عنوان وسائط يمكن الوصول إليه.
- حد الرفع في الوكيل لا يقل عن `server.max_file_size_mb`.
- اختبر تسجيل الدخول عبر عنوان URL العام النهائي، لأن ملفات تعريف ارتباط الجلسة مرتبطة بالأصل.
