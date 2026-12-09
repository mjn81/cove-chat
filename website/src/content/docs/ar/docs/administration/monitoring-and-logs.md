---
title: المراقبة والسجلات
description: قراءة سجل الخادم والتحقق من سلامة نسخة Cove.
---

## السجلات

يكتب الخادم أسطر سجل مهيكلة إلى الخرج القياسي. لا تُسجَّل الأسرار والرموز (tokens) والمفاتيح وكلمات المرور ونصوص الرسائل أبدًا؛ بل تشير الإدخالات إلى المعرّفات.

- Docker: `docker compose logs -f backend`
- systemd: `journalctl -u cove -f`

اضبط `NO_COLOR=1` لتعطيل ألوان ANSI في السجلات الملتقطة. ويضيف وضع التطوير (`GO_ENV=development`) تفاصيل إضافية.

## التعافي من قاعدة بيانات تالفة

قد يترك انقطاع الكهرباء أو إنهاء عملية بالقوة أحد ملفات جداول قاعدة البيانات (`data/db/main/*.sst`) مليئًا بالأصفار. عندها يرفض الخادم البدء ويقول السجل `table file 000011.sst is damaged (it contains only zeros)`.

افتراضيًا يصلح الخادم ذلك بنفسه عند التشغيل التالي (`auto_repair = true` ضمن `[database]`): يستمر في العمل، ويتلقى المالك والمشرفون رسالة من حساب Cove تذكر الملفات التي أُسقطت ومكان النسخة الأصلية. اضبط `auto_repair = false` إذا كنت تفضّل أن يتوقف ويترك القرار لك.

لفعل ذلك يدويًا، أوقف الخادم ونفّذ أمرًا واحدًا. يُسقط الملف التالف فقط، ويحتفظ بنسخة كاملة من الأصل بجواره، ويترك كل سجل آخر ومفاتيح التشفير كما هي:

```bash
./cove-server repair
```

مع Docker:

```bash
docker compose stop backend
docker compose run --rm backend ./cove-server repair
docker compose up -d
```

كل ما كان موجودًا في الملف التالف وحده، وهو عادةً أحدث التغييرات، يُفقد. إذا كانت لديك نسخة احتياطية من لوحة الإدارة وتحتاج إلى استرجاع تلك السجلات، فاستعدها بعد ذلك باستخدام `COVE_BACKUP_PASSPHRASE=... ./cove-server restore <file> --force`. أما قاعدة البيانات السليمة فيُبلَّغ بسلامتها ولا تُمس.

## فحوصات الصحة والمقاييس

ثلاث نقاط تشغيلية لا تحتاج جلسة، وهي مخصصة لموازنات الأحمال وفحوصات Kubernetes وأنظمة المراقبة:

| نقطة النهاية | الاستجابة |
| --- | --- |
| `GET /healthz` | `200` ما دامت العملية تعمل (liveness). |
| `GET /readyz` | `200` عند نجاح قراءة بسيطة من قاعدة البيانات وفحص التخزين. `503` أثناء إيقاف الخادم أو فشل فحص (readiness). |
| `GET /metrics` | بصيغة نص Prometheus. معطّلة افتراضيًا: `404` إلى أن تفعّلها. |

```bash
curl -fsS https://chat.example.com/healthz
curl -fsS https://chat.example.com/readyz
```

`GET /api/version` عامة أيضًا وما زالت تعمل كفحص بسيط.

### مقاييس Prometheus

فعّل نقطة النهاية في `config.toml`. عند ضبط `token`، يجب أن ترسل أدوات الجمع `Authorization: Bearer <token>`:

```toml
[metrics]
enabled = true
token = "a-long-random-string"
```

مهمة جمع مطابقة:

```yaml
scrape_configs:
  - job_name: cove
    authorization:
      credentials: a-long-random-string
    static_configs:
      - targets: ["chat.example.com:443"]
    scheme: https
```

تعرض نقطة النهاية أعدادًا فقط، ولا تعرض محتوى الرسائل أو بيانات شخصية أبدًا:

- `cove_ws_connections`: اتصالات WebSocket المفتوحة.
- `cove_messages_sent_total`: الرسائل المخزّنة منذ بدء العملية.
- `cove_call_rooms` و`cove_call_participants`: المكالمات النشطة والأشخاص المشاركون فيها.
- `cove_sfu_*`: الانضمامات والانضمامات المرفوضة والمسارات المنشورة والحزم والبايتات المُمرَّرة بواسطة خادم مكالمات WebRTC.
- `cove_udpmedia_packets_total{outcome}`: الحزم التي رآها موجّه وسائط UDP المشفّر (وضع العزل عن الشبكة)، حسب النتيجة.
- `go_*` و`process_*`: مقاييس بيئة Go والعملية.

أبقِ `/metrics` على شبكة خاصة أو قيّدها في [الوكيل العكسي](/ar/docs/self-hosting/reverse-proxy-tls/)، واضبط رمزًا (token) عندما يمكن الوصول إليها من مكان آخر.

## ما يستحق المراقبة

- استخدام القرص لمجلد `data/` (تنمو الملفات المرفوعة مع الوقت)
- منافذ UDP الحرة وعرض النطاق أثناء المكالمات المزدحمة
- استجابات `429` المتكررة، وتعني أن `rate_limit` يُبلَغ
- إعادات تشغيل الخادم بعد الترقيات أو تعديلات الإعدادات
