---
title: Docker وCompose
description: شغّل Cove بصور Docker المنشورة أو ابنِها من المصدر.
---

يتكوّن النشر من صورتين:

| الصورة | المحتوى | المنفذ |
|---|---|---|
| `ghcr.io/cove-suite/covechat-server` | خادم Go | 4000 ومنافذ UDP |
| `ghcr.io/cove-suite/covechat-webclient` | nginx يقدّم عميل الويب | 80 (مربوط بـ 3000) |

## ملف compose للإنتاج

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

- يحتوي `./data` على قاعدة البيانات والملفات المرفوعة. **انسخه احتياطيًا.**
- `./config.toml` هو ملف إعداداتك. ابدأ من [`config.toml.example`](../../configuration/reference/).
- يُستبدل `VITE_API_URL` داخل عميل الويب عند تشغيل الحاوية، لذا تعمل صورة واحدة مع أي نطاق.

## تثبيت الإصدارات

`latest` مناسب للتجربة. في الإنتاج ثبّت وسم إصدار محدد وقم بالترقية عن قصد. راجع [الترقية](../upgrading/).

## متغيرات البيئة

يمكنك إبقاء الأسرار خارج `config.toml`:

```yaml
    environment:
      - COVE_MASTER_PASSWORD=${COVE_MASTER_PASSWORD}
```

راجع [متغيرات البيئة](../../configuration/environment-variables/) للقائمة الكاملة.

## بناء الصور بنفسك

من نسخة مستنسخة من المستودع، يبني ملف `docker-compose.yml` في الجذر الصورتين من المصدر:

```bash
docker compose up -d --build
```
