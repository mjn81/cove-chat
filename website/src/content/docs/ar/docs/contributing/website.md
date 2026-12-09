---
title: الموقع وخارطة الطريق والترجمات
description: كيف تعدّل خارطة الطريق وتترجم هذا الموقع.
---

يوجد الموقع في `website/` (Astro وStarlight). شغّله بـ `make site/dev` وابنِه بـ `make site/build`.

## تعديل خارطة الطريق

كل ما في الصفحة الرئيسية وصفحة خارطة الطريق يأتي من ملف واحد: `website/src/data/roadmap.yaml`.

```yaml
- id: markdown            # unique, lowercase, used for translations
  area: chat              # calls privacy admin clients chat i18n platform security files ops
  title: Markdown and link rendering
  note: Custom renderer with link highlighting.
```

- **أنجزت شيئًا؟** اقتطع الكتلة والصقها تحت مرحلة `shipped`.
- **بدأت شيئًا؟** انقلها تحت `now`.
- **فكرة جديدة؟** انسخ أي كتلة تحت المرحلة المناسبة وأعطها `id` جديدًا.
- المرحلة تحدد الحالة (`shipped` منجز، و`now` قيد التنفيذ، والباقي مخطط). وتستطيع تجاوز عنصر واحد بإضافة `status: done | progress | planned`.
- تُحسب أشرطة التقدم من العناصر، فلا توجد نسب مئوية لصيانتها.

أودِع التغيير. يعيد سير عمل النشر بناء الموقع.

## ترجمة الموقع

الصفحة الرئيسية وصفحة التنزيل وصفحة خارطة الطريق متاحة بالإنجليزية والفارسية والعربية والروسية والتركية.

| الملف | ما يحتويه |
|---|---|
| `website/src/i18n/en.ts` | كل نصوص الصفحة الرئيسية. المصدر المرجعي |
| `website/src/i18n/fa.ts` و`ar.ts` و`ru.ts` و`tr.ts` | الترجمات. يفشل بناء TypeScript إذا نقص مفتاح |
| `website/src/data/roadmap.fa.yaml` و`roadmap.ar.yaml` و`roadmap.ru.yaml` و`roadmap.tr.yaml` | ترجمات خارطة الطريق مفهرسة بـ `id` العنصر. المعرّفات المفقودة تعود إلى الإنجليزية |

صفحات التوثيق بالإنجليزية أولًا. للروسية والتركية تُرجمت صفحة التوثيق الرئيسية والمقدمة والبدء السريع. وعناوين الفارسية والعربية والروسية والتركية غير المترجمة (`/fa/docs/...` و`/ar/docs/...` و`/ru/docs/...` و`/tr/docs/...`) تعرض الصفحة الإنجليزية مع إشعار إلى أن توجد ترجمة. ولترجمة صفحة، انسخها إلى `website/src/content/docs/fa/docs/<same path>` (أو `ar/` أو `ru/` أو `tr/`) وترجم النص.
