---
title: ساخت از سورس
description: سرور و کلاینت وب را خودتان با Makefile پروژه بسازید.
---

## پیش‌نیازها

- Go 1.25
- Node 24 و pnpm (`corepack enable`؛ نسخه در `client-web/package.json` ثابت شده است)
- `make`

## ساخت

```bash
git clone https://github.com/cove-suite/cove-chat.git
cd cove-chat

make build            # server binary: ./cove-server
make front/install    # pnpm install --frozen-lockfile
make front/build      # web client: client-web/dist/
```

`make help` همه‌ی هدف‌ها را فهرست می‌کند، از جمله `test`، `lint`، `swagger`، `docker/build` و ساخت‌های دسکتاپ Wails.

## اجرا

```bash
cp backend/config.toml.example config.toml
./cove-server
```

`client-web/dist/` را با هر میزبان ایستا ارائه کنید. کلاینت وب نشانی API خود را هنگام ساخت از `VITE_API_URL` می‌خواند (ایمیج Docker به‌جای آن، هنگام راه‌اندازی جایگزین می‌کند).

## ساخت نسخه‌ی انتشار

`make release` سرور را برای Linux، macOS و Windows به‌همراه برنامه‌های دسکتاپ می‌سازد و آن‌ها را در `release/dist/` فشرده می‌کند. [انتشار نسخه](../../contributing/releasing/) را ببینید.
