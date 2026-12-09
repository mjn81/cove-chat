---
title: إصدار نسخة
description: كيف يبني المشرفون على المشروع إصدار Cove وينشرونه.
---

## بناء الملفات

```bash
make release
```

يبني هذا الخادم لأنظمة Linux وWindows وmacOS (Intel ومعالجات Apple)، ويبني تطبيقات سطح المكتب، ويضغط كل شيء في `release/dist/` عبر `scripts/package_release.sh`.

## النشر

1. ضع وسمًا على الإيداع: `git tag v0.1.0 && git push origin v0.1.0`.
2. أنشئ إصدار GitHub للوسم واكتب الملاحظات.
3. ارفع الملفات من `release/dist/`:
   - `cove-server-linux-amd64.zip` و`cove-server-windows-amd64.zip` و`cove-server-darwin-*.zip`
   - `cove-desktop-mac-universal.zip` و`cove-desktop-windows-amd64.zip` و`cove-desktop-linux-amd64.zip`
   - ملف APK لنظام Android وملف `SHA256SUMS`
4. ادفع صور Docker: `make docker/build-multi DOCKER_USER=<name>`.

## الموقع

تقرأ صفحة التنزيل أحدث إصدار وقت البناء، وتطابق أسماء الملفات بنمط، لذا حافظ على التسمية أعلاه. أعد بناء الموقع بعد النشر (يفعل ذلك سير عمل النشر تلقائيًا عند `release: published`).

## بيان التحديث

يغذّي كل إصدار أيضًا نظام التحديث التلقائي. ينشر بناء الموقع `/releases/manifest.json` (نقطة التحكم التي تقرؤها الخوادم وتطبيق سطح المكتب وتطبيق Android أولًا، مع واجهة GitHub releases API كاحتياطي) إضافةً إلى نسخة لكل إصدار على `/releases/<version>.json`. والأجزاء:

- يجلب `website/src/lib/release-manifests.ts` أحدث عشرة إصدارات غير مسودة من واجهة GitHub API وقت البناء، وملف `SHA256SUMS` لكل إصدار.
- يحوّل `website/src/lib/release-manifest.ts` الإصدار إلى صيغة البيان. ويُستبعد أي ملف لا مجموع اختباري له في `SHA256SUMS`، لذا ارفع `SHA256SUMS` دائمًا وحافظ على أسماء الملفات أعلاه.
- يقدّم `website/src/pages/releases/manifest.json.ts` بيان أعلى إصدار وفق semver؛ ويقدّم `[version].json.ts` كل إصدار.
- تنتهي مهمة `publish` في سير عمل الإصدار بتشغيل سير عمل الموقع (`gh workflow run website.yml`)، فيُعاد بناء البيان بعد كل إصدار.

إذا تعذّر الوصول إلى GitHub أثناء بناء الموقع، يُنشر `manifest.json` بصيغة `{"error": ...}`. يعامل العملاء ذلك على أنه "لا بيان" ويعودون إلى GitHub، لذا لا يعطّل بناء فاشل التحديثات أبدًا، لكن افحص الملف المنشور بعد الإصدار: `curl https://covechat.dev/releases/manifest.json`.

صيغة البيان وقواعد التحديث موصوفة في [تحديثات الخادم](/ar/docs/administration/updates/). ولأن أول إصدار بعد شحن المحدِّث هو أيضًا أول تشغيل حقيقي له، فتعامل معه كاختبار للمحدِّث نفسه: حدّث خادمًا تجريبيًا وتطبيق سطح مكتب وتثبيت Android منه قبل الإعلان عنه.
