---
title: حزم الروبوتات
description: اكتب روبوتًا يرفعه مشرفو الخوادم كملف .covebot. صيغة الحزمة والبيان وحدود البيئة المعزولة وواجهة المضيف وحزمة Go SDK.
---

حزمة الروبوت هي ملف `.covebot` يرفعه مشرف الخادم من **Server admin > Uploaded bots**. يمكن أن تضم قواعد تصريحية، أو شيفرة تعمل في بيئة معزولة، أو الاثنين. يثبّتها المشرف بعد مراجعة ما تطلبه؛ انظر [الروبوتات المرفوعة](/ar/docs/administration/uploaded-bots/).

المواصفات الكاملة في الملف `docs/design/bot-packages.md` داخل المستودع. حزمة Go SDK في `packages/cove-bot-sdk`، ومثالان كاملان في `examples/bots` (`echo` و`github-releases`).

## الحزمة

ملف `.covebot` هو ملف zip مسطّح.

| الملف | متى | ماذا |
| --- | --- | --- |
| `manifest.json` | دائمًا | الهوية والأذونات والحدود والأوامر والإعدادات. |
| `rules.json` | النوع `rules` أو `rules+wasm` | القواعد نفسها التي يستخدمها سوق الروبوتات. |
| `bot.wasm` | النوع `wasm` أو `rules+wasm` | شيفرتك: وحدة reactor من WebAssembly (WASI preview 1). |
| الصورة الرمزية | اختياري | ملف PNG المذكور في `manifest.avatar`: مربع من 32 إلى 512 بكسل وبحد أقصى 256 كيلوبايت. |
| `checksums.sha256` و`checksums.sha256.sig` | اختياري | SHA-256 لكل ملف وتوقيع ed25519 لتلك القائمة. |

أي حقل غير معروف في البيان يُعدّ خطأً، فلا يُسقط خطأ إملائي إذنًا بصمت. مخطط JSON Schema للبيان في `backend/internal/botpkg/manifest.schema.json` ويقدمه الخادم على `GET /api/admin/bot-packages/manifest-schema`.

```json
{
  "schema": 1,
  "id": "dev.example.releases",
  "name": "GitHub releases",
  "version": "1.2.0",
  "description": "Posts new releases of a repository.",
  "author": "Example Ltd",
  "cove": "0.12.0",
  "avatar": "avatar.png",
  "username": "releases_bot",
  "kind": "wasm",
  "permissions": {
    "events": ["commands", "schedule"],
    "actions": ["send_message"],
    "network": { "allow": ["api.github.com"] },
    "storage": { "max_kb": 64 }
  },
  "limits": { "call_ms": 15000, "memory_mb": 32 },
  "commands": [{ "name": "releases", "description": "Show the latest release" }],
  "settings": [{ "key": "token", "type": "string", "label": "Token", "secret": true }]
}
```

- `id` اسم DNS معكوس بأحرف صغيرة وهو هوية الروبوت. `version` بصيغة semver؛ ويجب أن يكون التحديث أحدث.
- `cove` أقدم إصدار من الخادم يعمل معه الروبوت.
- `permissions.events`: ‏`messages` و`mentions` و`commands` و`member_join` و`reactions` و`schedule`.
- `permissions.actions`: ‏`send_message` و`react` و`edit_own_messages` و`delete_own_messages` و`manage_pins` و`create_sub_bots`.
- `permissions.network.allow`: أسماء المضيفين بلا عناوين IP. يمكن أن يبدأ المدخل بـ `*.` ليغطي كل النطاقات الفرعية لنطاق (`*.googleusercontent.com`، دون النطاق نفسه). يُرفض `*` وحده أو حرف البدل على لاحقة عامة مثل `*.com` أو `*.github.io`. يرى المشرف حرف البدل عند الموافقة.
- `limits`: ما تطلبه أنت. يمنحك الخادم الأصغر بين طلبك وحدّه الأقصى.
- `settings`: نموذج يملؤه المشرف. الأنواع `string` و`text` و`number` و`select` و`channel` و`bool`. الخيار `secret: true` يخفي القيمة نهائيًا.

يرى المشرف كل إذن ويوافق عليه. والإصدار اللاحق الذي يطلب أكثر يحتاج موافقة جديدة.

## ما يفحصه الخادم

قبل تخزين أي شيء يفحص الخادم الحجم وعدد الملفات والحجم بعد فك الضغط والنسبة (قنابل zip) وأسماء الملفات (لا `..` ولا مسارات مطلقة ولا حروف أقراص) والبيان والقواعد والصورة الرمزية والمجاميع الاختبارية والتوقيع، وأن `bot.wasm` يُترجم ولا يستورد إلا `cove_v1` وWASI ويصدّر المطلوب. لا يُفك ضغط ملف zip على القرص أبدًا.

## البيئة المعزولة

تعمل الشيفرة في [wazero](https://wazero.io) مع WASI preview 1 ودون نظام ملفات أو بيئة أو مقابس. المنفذ الوحيد إلى الخارج هو وحدة المضيف `cove_v1`.

- نسخة واحدة لكل روبوت. `limits.call_ms` هو الوقت الذي يمكن لحدث واحد أن يقضيه في تشغيل شيفرتك. لا يُحتسب وقت انتظار رد `http_fetch`، فلا تستنفده خدمة ذكاء اصطناعي بطيئة؛ وتُقتل الحلقة اللانهائية كما كان. أما الحد الأقصى للحدث كله مع الانتظار فيحدده مالك الخادم (الافتراضي 120 ثانية). تجاوز `limits.memory_mb` يسبب خطأ تنفيذ.
- ميزانيات في الدقيقة للأحداث ووقت التشغيل وطلبات HTTP. الحدث الزائد يُسقط.
- افتراضيًا خمسة إخفاقات في عشر دقائق توقف الروبوت وتُبلغ المشرفين. يستطيع مالك الخادم تغيير الرقمين.
- لا تصل الروبوتات رسائل كتبتها روبوتات أخرى، فلا يستطيع روبوتان إدخال أحدهما الآخر في حلقة.
- في العنقود يعمل كل روبوت على عقدة واحدة فقط، هي القائد.

احتفظ بالحالة في مخزن المفتاح والقيمة لا في الذاكرة: تُغلق النسخة بعد عشر دقائق من الخمول وقد تُنشأ من جديد في أي وقت.

## الأحداث

تستقبل دالتك `cove_on_event(ptr, len)` حدثًا واحدًا بصيغة JSON:

```json
{ "v": 1, "type": "command", "bot": { "id": "...", "username": "echo_bot" },
  "channel_id": "...", "user": { "id": "...", "username": "ann", "is_bot": false },
  "command": { "name": "echo", "args": "hello" }, "message": { "id": "...", "text": "/echo hello" } }
```

| `type` | حقول إضافية | المطلوب |
| --- | --- | --- |
| `command` | `command` و`message` | `commands` |
| `message` | `message` | `messages` (أو `mentions` عند ذكر الروبوت) |
| `member_join` | | `member_join` |
| `reaction` | `reaction` | `reactions` |
| `schedule` | `schedule: {name, payload}` | `schedule` |
| `start` | | لا شيء؛ يُرسل بعد التثبيت والتحديث والتشغيل وتغيير الإعدادات |

في تطبيق الويب يجب كتابة وسيط الأمر الذي فيه مسافات بين علامتي اقتباس، مثل `/echo "hello there"`.

## واجهة المضيف `cove_v1`

كل دالة مستوردة تأخذ `(req_ptr, req_len, out_ptr, out_cap)` وتعيد طولًا. الطلب JSON. والرد إما `{"ok":true,"result":...}` أو `{"ok":false,"error":{"code":"...","message":"..."}}`. إذا كان الرد أكبر من `out_cap` فاستدعِ `result` لقراءته. القيمة السالبة تعني أن مؤشرًا خرج عن النطاق.

| الدالة | الطلب | المطلوب |
| --- | --- | --- |
| `send_message` | `channel_id` و`text` و`reply_to?` | `send_message` |
| `edit_message` و`delete_message` | `channel_id` و`message_id` و`text?` | `edit_own_messages` و`delete_own_messages` |
| `react` | `channel_id` و`message_id` و`emoji` و`remove?` | `react` |
| `pin_message` | `channel_id` و`message_id` و`unpin?` | `manage_pins` |
| `create_sub_bot` | `username` و`description?` | `create_sub_bots` |
| `kv_get` و`kv_set` و`kv_delete` و`kv_list` | `key` و`value` و`prefix`... | `storage.max_kb` أكبر من 0 |
| `http_fetch` | `url` و`method?` و`headers?` و`body?` و`timeout_ms?` و`max_bytes?` | `network.allow` |
| `set_timer` و`cancel_timer` | `name` و`delay_ms` و`every_ms?` و`payload?` | `schedule` |
| `get_settings` و`get_info` و`log` | | |

رموز الأخطاء: `invalid_request` و`permission_denied` و`not_found` و`rate_limited` و`quota_exceeded` و`forbidden_host` و`network_error` و`not_in_channel` و`internal`.

الحدود: المفتاح 128 بايت كحد أقصى، والقيمة 64 كيبيبايت، و2000 إدخال، و20 مؤقتًا. الرسائل محدودة المعدل لكل محادثة.

تتحدث `http_fetch` عبر HTTPS فقط على المنفذ 443 ومع المضيفين الذين ذكرتهم فقط. يُفحص العنوان مرة أخرى عند إنشاء الاتصال، فتُرفض الأسماء التي تشير إلى عناوين خاصة أو حلقية أو محلية الارتباط أو عناوين البيانات الوصفية، ويُفحص كل تحويل (ثلاثة كحد أقصى) بالطريقة نفسها: **اذكر كل مضيف قد يقود إليه تحويل.** فتنزيلات Google Drive وDocs مثلًا تُحوَّل إلى `*.googleusercontent.com`، فاذكره أيضًا وإلا رُفض التحويل. افتراضيًا جسم الطلب 10 ميغابايت كحد أقصى والرد 25 ميغابايت والاستدعاء 60 ثانية، ويمكن لمالك الخادم تغيير ذلك. يجعل `max_bytes` الخادم يقطع الرد عند ذلك الحجم (ويصبح `truncated` صحيحًا). يُنسخ الرد إلى ذاكرتك ويُحلَّل فيها، لذا يقصّه الخادم أيضًا إلى نحو ثلث `limits.memory_mb`: روبوت بذاكرة 64 ميغابايت يقرأ حتى نحو 21 ميغابايت في الرد الواحد. للملفات الأكبر اقرأ على أجزاء بـ `max_bytes` وترويسة `Range`، أو اطلب ذاكرة أكبر.

## اكتب روبوتًا بلغة Go

تستخدم الحزمة أدوات Go القياسية: `GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared`. يسجّل الروبوت معالجه في `init()` وتبقى `main()` فارغة:

```go
package main

import covebot "github.com/cove-suite/cove-chat/packages/cove-bot-sdk/go"

func init() {
	covebot.OnEvent(func(ev *covebot.Event) error {
		if ev.Type == "command" && ev.Command.Name == "echo" {
			_, err := covebot.Reply(ev, ev.Command.Args)
			return err
		}
		return nil
	})
}

func main() {}
```

ثم ابنِه وغلّفه:

```
node packages/cove-bot-sdk/build.mjs examples/bots/echo
```

ينتج هذا الملف `examples/bots/echo.covebot` الجاهز للرفع. يوفر الأمر `covebot` (في `backend/cmd/covebot`) الأوامر `build` و`pack` و`check` و`keygen` للتوقيع. لكتابة روبوتات بلغات أخرى ترجمها إلى وحدة reactor من WASI تصدّر `memory` و`cove_alloc` و`cove_on_event` وتستورد `cove_v1`؛ وتُظهر حزمة Go SDK الشكل المطلوب. مسار JavaScript مخطط له ولم يصدر بعد.
