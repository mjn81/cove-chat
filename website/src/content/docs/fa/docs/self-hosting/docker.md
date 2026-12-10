---
title: Docker و Compose
description: Cove را با ایمیج‌های منتشرشده‌ی Docker اجرا کنید یا آن‌ها را از سورس بسازید.
---

یک استقرار از دو ایمیج تشکیل می‌شود:

| ایمیج | محتوا | پورت |
|---|---|---|
| `ghcr.io/cove-suite/covechat-server` | سرور Go | 4000 و پورت‌های UDP |
| `ghcr.io/cove-suite/covechat-webclient` | nginx که کلاینت وب را ارائه می‌کند | 80 (به 3000 نگاشت شده) |

## فایل compose برای محیط عملیاتی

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

- `./data` پایگاه‌داده و بارگذاری‌ها را نگه می‌دارد. **از آن پشتیبان بگیرید.**
- `./config.toml` پیکربندی شماست. از [`config.toml.example`](../../configuration/reference/) شروع کنید.
- `VITE_API_URL` هنگام راه‌اندازی کانتینر در کلاینت وب جایگزین می‌شود، بنابراین یک ایمیج برای هر دامنه‌ای کار می‌کند.

## نسخه‌ها را ثابت کنید

`latest` برای آزمایش راحت است. در محیط عملیاتی یک برچسب نسخه را ثابت کنید و ارتقا را آگاهانه انجام دهید. [ارتقا](../upgrading/) را ببینید.

## متغیرهای محیطی

می‌توانید رازها را از `config.toml` بیرون نگه دارید:

```yaml
    environment:
      - COVE_MASTER_PASSWORD=${COVE_MASTER_PASSWORD}
```

برای فهرست کامل، [متغیرهای محیطی](../../configuration/environment-variables/) را ببینید.

## ساخت ایمیج‌ها توسط خودتان

از یک کلون مخزن، فایل `docker-compose.yml` در ریشه هر دو ایمیج را از سورس می‌سازد:

```bash
docker compose up -d --build
```
