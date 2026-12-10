---
title: البناء من المصدر
description: ابنِ الخادم وعميل الويب بنفسك باستخدام Makefile الخاص بالمشروع.
---

## المتطلبات المسبقة

- Go 1.25
- Node 24 وpnpm (`corepack enable`؛ الإصدار مثبّت في `client-web/package.json`)
- `make`

## البناء

```bash
git clone https://github.com/cove-suite/cove-chat.git
cd cove-chat

make build            # server binary: ./cove-server
make front/install    # pnpm install --frozen-lockfile
make front/build      # web client: client-web/dist/
```

يعرض `make help` كل الأهداف، بما فيها `test` و`lint` و`swagger` و`docker/build` وبناءات سطح المكتب بـ Wails.

## التشغيل

```bash
cp backend/config.toml.example config.toml
./cove-server
```

قدّم `client-web/dist/` من أي مضيف ثابت. يقرأ عميل الويب عنوان API الخاص به من `VITE_API_URL` وقت البناء (أما صورة Docker فتستبدله عند التشغيل).

## بناءات الإصدارات

يبني `make release` الخادم لأنظمة Linux وmacOS وWindows بالإضافة إلى تطبيقات سطح المكتب، ثم يضغطها في `release/dist/`. راجع [الإصدارات](../../contributing/releasing/).
