---
title: عميل الويب
description: قدّم عميل الويب لـ Cove واستخدمه.
---

عميل الويب تطبيق React ثابت. يحتاج إلى معرفة مكان واجهة API الخاصة بك.

## Docker

استخدم صورة `ghcr.io/cove-suite/covechat-webclient` واضبط `VITE_API_URL`. راجع [Docker وCompose](../../self-hosting/docker/).

## الاستضافة الثابتة

```bash
make front/install
VITE_API_URL=https://chat.example.com make front/build
```

ارفع `client-web/dist/` إلى أي مضيف ثابت. اضبطه ليعود إلى `index.html` للمسارات غير المعروفة (توجيه التطبيق ذي الصفحة الواحدة). تذكّر أن `server.frontend_origin` يجب أن يطابق الأصل الذي يُقدَّم منه الموقع.

## متطلبات المتصفح

الإصدارات الحالية من Chrome وEdge وFirefox وSafari. تتطلب المكالمات والرسائل الصوتية ومشاركة الشاشة HTTPS.

## تسجيل الدخول

تستخدم جلسات الويب ملف تعريف ارتباط httpOnly مع حماية CSRF، لذا لا تُخزَّن أي رموز (tokens) في التخزين المحلي.
