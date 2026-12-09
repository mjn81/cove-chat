---
title: إعداد بيئة التطوير
description: جهّز بيئة تطوير Cove محليًا وتعرّف على المستودع.
---

## جولة في المستودع

| المسار | ما هو |
|---|---|
| `backend/` | خادم Go: REST وWebSocket hub وWebRTC SFU وBadgerDB |
| `client-web/` | React 19 وVite وTypeScript وTailwind وShadcn وReact Query وZustand |
| `client-android/` | عميل Android الأصلي |
| `client-desktop/` | غلاف Wails لسطح المكتب |
| `website/` | هذا الموقع |
| `Makefile` | نقطة الدخول الوحيدة للبناء والاختبار والفحص. شغّل `make help` |

## التشغيل محليًا

```bash
make front/install
make dev          # backend and web client together
```

أو كلٌّ على حدة: `make dev-back` و`make dev-front`. يعمل عميل الويب على `http://localhost:5173`، وهو يطابق القيمة الافتراضية لـ `server.frontend_origin`.

يبني `make dev-back` الخادم إلى مسار ثابت (`backend/bin/cove-server-dev`، مع `.exe` على Windows) ويشغّل ذلك الملف. أما `go run` فيستخدم مسارًا مؤقتًا جديدًا في كل تشغيل، وكان جدار Windows Defender الناري سيطلب إذن الوصول إلى الشبكة في كل مرة. ومع مسار ثابت يسأل مرة واحدة ويتذكر إجابتك. ويضبط `make dev-back` أيضًا `COVE_BIND_HOST=127.0.0.1`، فيستمع خادم التطوير على loopback فقط (HTTP وWebRTC وخادم TURN المضمّن) ولا يعرض Windows أي مطالبة على الإطلاق.

يفعل `make test` الشيء نفسه لملفات الاختبار التنفيذية: يُنسخ كلٌّ منها إلى `backend/bin/test/<package>.test` (مع `.exe` على Windows) قبل تشغيله، عبر `scripts/go-test-exec.sh`. وكل مقبس اختبار يرتبط بـ `127.0.0.1`.

## الاصطلاحات

- استخدم أهداف `make` بدلًا من أوامر `go` أو `pnpm` الخام كلما وُجد هدف مناسب.
- يستخدم عميل الويب **pnpm فقط**. لا ترفع `package-lock.json` أو `yarn.lock`.
- ابحث عن الخطافات والأدوات والمساعدات الموجودة قبل كتابة جديدة.
- لا بيانات وهمية. إذا احتاجت الواجهة إلى نقطة نهاية غير موجودة، فابنِ مسار الواجهة الخلفية أولًا.

راجع [الاختبار والمعايير](../testing-and-standards/) قبل فتح طلب سحب.
