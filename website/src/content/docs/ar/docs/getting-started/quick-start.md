---
title: البدء السريع
description: شغّل خادم Cove وعميل الويب الخاصين بك باستخدام Docker في نحو خمس دقائق.
---

:::caution[بيتا]
Cove في مرحلة بيتا. توقّع بعض الخشونة، وانسخ بياناتك وكلمة المرور الرئيسية احتياطيًا، وأبلغ عن المشكلات على [GitHub](https://github.com/cove-suite/cove-chat/issues).
:::

يمنحك هذا خادمًا وعميل ويب يعملان على جهاز واحد. تحتاج إلى [Docker](https://docs.docker.com/get-docker/) مع Compose.

## 1. أنشئ مجلدًا واجلب الملفات

```bash
mkdir cove && cd cove
curl -O https://raw.githubusercontent.com/cove-suite/cove-chat/main/examples/docker-compose/production/docker-compose.yml
curl -o config.toml https://raw.githubusercontent.com/cove-suite/cove-chat/main/backend/config.toml.example
mkdir data
```

## 2. وجّه عميل الويب إلى خادمك

افتح `docker-compose.yml` واضبط `VITE_API_URL` في الخدمة `frontend` على العنوان الذي سيستخدمه الناس للوصول إلى واجهة API، مثل `https://chat.example.com:4000`. للتجربة المحلية يكفي الافتراضي `http://localhost:4000`.

ثم اضبط `frontend_origin` في `config.toml` على عنوان عميل الويب (مثل `http://localhost:3000`). لا يقبل الخادم طلبات المتصفح إلا من هذا الأصل.

## 3. شغّله

```bash
docker compose up -d
```

| المنفذ | الاستخدام |
|---|---|
| `3000/tcp` | عميل الويب |
| `4000/tcp` | واجهة API وWebSocket |
| `3478/udp` | STUN/TURN المدمج للمكالمات |
| `50000-50100/udp` | وسائط WebRTC |
| `9090/udp` | وسائط UDP المشفّرة (فقط عند `voice.mode = "raw_udp"`) |

## 4. أنشئ حساب المالك

افتح `http://localhost:3000` وسجّل. **أول حساب على خادم جديد يصبح المالك.** يحصل المالكون والمشرفون على تبويب *Server admin* في الإعدادات.

:::caution[انسخ كلمة المرور الرئيسية احتياطيًا]
عند أول تشغيل يولّد الخادم كلمة مرور رئيسية ويكتبها في `config.toml`. وهي تشفّر مفتاح قاعدة البيانات. إذا فقدتها فلا يمكن استرداد البيانات. انسخها إلى مكان آمن الآن.
:::

## الخطوات التالية

- ضعه خلف HTTPS: [الوكيل العكسي وTLS](../../self-hosting/reverse-proxy-tls/)
- اسمح بالمكالمات من خارج شبكتك: [الصوت والمكالمات](../../configuration/voice-and-calls/)
- حدّد من يمكنه التسجيل: [التسجيل والدعوات](../../configuration/registration-and-invites/)
- جدول النسخ الاحتياطية: [النسخ الاحتياطي والاستعادة](../../self-hosting/backups-restore/)
