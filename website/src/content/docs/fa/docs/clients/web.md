---
title: کلاینت وب
description: کلاینت وب Cove را ارائه دهید و از آن استفاده کنید.
---

کلاینت وب یک برنامهٔ ایستای React است. باید بداند API شما کجاست.

## Docker

از تصویر `ghcr.io/cove-suite/covechat-webclient` استفاده کنید و `VITE_API_URL` را تنظیم کنید. [Docker و Compose](../../self-hosting/docker/) را ببینید.

## میزبانی ایستا

```bash
make front/install
VITE_API_URL=https://chat.example.com make front/build
```

پوشهٔ `client-web/dist/` را روی هر میزبان ایستا بارگذاری کنید. آن را طوری تنظیم کنید که برای مسیرهای ناشناخته به `index.html` بازگردد (مسیریابی برنامهٔ تک‌صفحه‌ای). به یاد داشته باشید `server.frontend_origin` باید با origin‌ای که سایت از آن ارائه می‌شود یکسان باشد.

## نیازمندی‌های مرورگر

نسخه‌های فعلی Chrome، Edge، Firefox و Safari. تماس‌ها، پیام‌های صوتی و اشتراک صفحه به HTTPS نیاز دارند.

## ورود

نشست‌های وب از کوکی httpOnly با حفاظت CSRF استفاده می‌کنند، پس هیچ توکنی در local storage ذخیره نمی‌شود.
