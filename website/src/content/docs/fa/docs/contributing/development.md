---
title: راه‌اندازی محیط توسعه
description: یک محیط توسعهٔ محلی Cove را راه‌اندازی کنید و در مخزن راه خود را پیدا کنید.
---

## گشتی در مخزن

| مسیر | چیست |
|---|---|
| `backend/` | سرور Go: REST، WebSocket hub، WebRTC SFU، BadgerDB |
| `client-web/` | React 19، Vite، TypeScript، Tailwind، Shadcn، React Query، Zustand |
| `client-android/` | کلاینت بومی Android |
| `client-desktop/` | پوستهٔ دسکتاپ Wails |
| `website/` | همین سایت |
| `Makefile` | تنها نقطهٔ ورود برای ساخت، آزمون و lint. `make help` را اجرا کنید |

## اجرای محلی

```bash
make front/install
make dev          # backend and web client together
```

یا جداگانه: `make dev-back` و `make dev-front`. کلاینت وب روی `http://localhost:5173` اجرا می‌شود، که با `server.frontend_origin` پیش‌فرض مطابقت دارد.

`make dev-back` سرور را در یک مسیر ثابت می‌سازد (`backend/bin/cove-server-dev`، با `.exe` در Windows) و همان فایل را اجرا می‌کند. `go run` در هر راه‌اندازی یک مسیر موقت جدید به کار می‌برد، و فایروال Windows Defender هر بار دسترسی شبکه می‌پرسید. با مسیر ثابت، یک بار می‌پرسد و پاسخ شما را به خاطر می‌سپارد. `make dev-back` همچنین `COVE_BIND_HOST=127.0.0.1` را تنظیم می‌کند، پس سرور توسعه فقط روی loopback گوش می‌دهد (HTTP، WebRTC و سرور TURN توکار) و Windows هیچ پرسشی نشان نمی‌دهد.

`make test` همین کار را برای فایل‌های اجرایی آزمون انجام می‌دهد: هر کدام پیش از اجرا از طریق `scripts/go-test-exec.sh` در `backend/bin/test/<package>.test` (با `.exe` در Windows) کپی می‌شود. هر سوکت آزمون به `127.0.0.1` متصل می‌شود.

## قراردادها

- هر وقت یک هدف `make` وجود دارد، از آن استفاده کنید نه دستورهای خام `go` یا `pnpm`.
- کلاینت وب **فقط pnpm** را به کار می‌برد. `package-lock.json` یا `yarn.lock` را commit نکنید.
- پیش از نوشتن موارد جدید، دنبال hookها، ابزارها و کمکی‌های موجود بگردید.
- داده‌های ساختگی (mock) ممنوع. اگر رابط کاربری به نقطهٔ پایانی‌ای نیاز دارد که وجود ندارد، ابتدا مسیر backend را بسازید.

پیش از باز کردن pull request، [آزمون و استانداردها](../testing-and-standards/) را ببینید.
