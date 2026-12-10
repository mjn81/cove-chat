---
title: شروع سریع
description: سرور و کلاینت وب Cove خودتان را در حدود پنج دقیقه با Docker راه‌اندازی کنید.
---

:::caution[بتا]
Cove در مرحلهٔ بتا است. انتظار ایرادهای کوچک را داشته باشید، از داده‌ها و رمز عبور اصلی خود پشتیبان بگیرید و مشکلات را در [GitHub](https://github.com/cove-suite/cove-chat/issues) گزارش کنید.
:::

با این راهنما یک سرور و کلاینت وب فعال روی یک دستگاه خواهید داشت. به [Docker](https://docs.docker.com/get-docker/) همراه با Compose نیاز دارید.

## 1. پوشه‌ای بسازید و فایل‌ها را دریافت کنید

```bash
mkdir cove && cd cove
curl -O https://raw.githubusercontent.com/cove-suite/cove-chat/main/examples/docker-compose/production/docker-compose.yml
curl -o config.toml https://raw.githubusercontent.com/cove-suite/cove-chat/main/backend/config.toml.example
mkdir data
```

## 2. کلاینت وب را به سرور خود وصل کنید

فایل `docker-compose.yml` را باز کنید و `VITE_API_URL` را در سرویس `frontend` روی نشانی‌ای بگذارید که افراد برای دسترسی به API از آن استفاده می‌کنند، برای مثال `https://chat.example.com:4000`. برای یک آزمایش محلی، مقدار پیش‌فرض `http://localhost:4000` کار می‌کند.

سپس `frontend_origin` را در `config.toml` روی نشانی کلاینت وب بگذارید (برای مثال `http://localhost:3000`). سرور فقط درخواست‌های مرورگر از همین origin را می‌پذیرد.

## 3. راه‌اندازی

```bash
docker compose up -d
```

| درگاه | کاربرد |
|---|---|
| `3000/tcp` | کلاینت وب |
| `4000/tcp` | API و WebSocket |
| `3478/udp` | STUN/TURN توکار برای تماس‌ها |
| `50000-50100/udp` | رسانهٔ WebRTC |
| `9090/udp` | رسانهٔ UDP رمزنگاری‌شده (فقط برای `voice.mode = "raw_udp"`) |

## 4. حساب مالک را بسازید

`http://localhost:3000` را باز کنید و ثبت‌نام کنید. **اولین حساب روی یک سرور تازه، مالک می‌شود.** مالک‌ها و مدیران یک زبانهٔ *Server admin* در تنظیمات می‌بینند.

:::caution[از رمز عبور اصلی پشتیبان بگیرید]
در اولین راه‌اندازی، سرور یک رمز عبور اصلی تولید می‌کند و آن را در `config.toml` می‌نویسد. این رمز، کلید پایگاه داده را رمزنگاری می‌کند. اگر آن را گم کنید، داده‌ها قابل بازیابی نخواهند بود. همین حالا آن را در جای امنی کپی کنید.
:::

## گام‌های بعدی

- پشت HTTPS قرار دهید: [پروکسی معکوس و TLS](../../self-hosting/reverse-proxy-tls/)
- تماس از خارج از شبکهٔ خود را مجاز کنید: [صدا و تماس](../../configuration/voice-and-calls/)
- تعیین کنید چه کسانی می‌توانند ثبت‌نام کنند: [ثبت‌نام و دعوت‌نامه](../../configuration/registration-and-invites/)
- پشتیبان‌گیری را زمان‌بندی کنید: [پشتیبان‌گیری و بازیابی](../../self-hosting/backups-restore/)
