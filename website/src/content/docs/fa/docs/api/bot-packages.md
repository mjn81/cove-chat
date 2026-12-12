---
title: بسته‌های ربات
description: رباتی بنویسید که مدیران سرور آن را به‌صورت فایل .covebot بارگذاری می‌کنند. قالب بسته، مانیفست، محدودیت‌های محیط ایزوله، API میزبان و Go SDK.
---

بستهٔ ربات یک فایل `.covebot` است که مدیر سرور آن را در **Server admin > Uploaded bots** بارگذاری می‌کند. می‌تواند قوانین اعلانی، کدی که در محیط ایزوله اجرا می‌شود، یا هر دو را داشته باشد. مدیر پس از بررسی آنچه می‌خواهد آن را نصب می‌کند؛ [ربات‌های بارگذاری‌شده](/fa/docs/administration/uploaded-bots/) را ببینید.

مشخصات کامل در مخزن، فایل `docs/design/bot-packages.md` است. Go SDK در `packages/cove-bot-sdk` قرار دارد و دو نمونهٔ کامل در `examples/bots` هست (`echo` و `github-releases`).

## بسته

`.covebot` یک فایل zip تخت است.

| فایل | چه وقت | چه چیزی |
| --- | --- | --- |
| `manifest.json` | همیشه | هویت، دسترسی‌ها، محدودیت‌ها، دستورها و تنظیمات. |
| `rules.json` | نوع `rules` یا `rules+wasm` | همان قوانینی که بازارچه استفاده می‌کند. |
| `bot.wasm` | نوع `wasm` یا `rules+wasm` | کد شما: یک ماژول reactor از WebAssembly (WASI preview 1). |
| آواتار | اختیاری | PNG که در `manifest.avatar` آمده: مربع، بین ۳۲ تا ۵۱۲ پیکسل، حداکثر ۲۵۶ کیلوبایت. |
| `checksums.sha256`، `checksums.sha256.sig` | اختیاری | SHA-256 هر فایل و امضای ed25519 همان فهرست. |

فیلد ناشناس در مانیفست خطاست، پس غلط املایی بی‌صدا یک دسترسی را از قلم نمی‌اندازد. JSON Schema مانیفست در `backend/internal/botpkg/manifest.schema.json` است و سرور آن را در `GET /api/admin/bot-packages/manifest-schema` می‌دهد.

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

- `id` نام DNS وارونهٔ حروف کوچک و هویت ربات است. `version` از نوع semver است؛ به‌روزرسانی باید جدیدتر باشد.
- `cove` قدیمی‌ترین نسخهٔ سروری است که ربات با آن کار می‌کند.
- `permissions.events`: ‏`messages`، ‏`mentions`، ‏`commands`، ‏`member_join`، ‏`reactions`، ‏`schedule`.
- `permissions.actions`: ‏`send_message`، ‏`react`، ‏`edit_own_messages`، ‏`delete_own_messages`، ‏`manage_pins`، ‏`create_sub_bots`.
- `permissions.network.allow`: نام میزبان‌ها، بدون نشانی IP. یک ورودی می‌تواند با `*.` شروع شود و همهٔ زیردامنه‌های یک دامنه را بپوشاند (`*.googleusercontent.com`، نه خود دامنه). `*` تنها یا علامت عمومی روی پسوند عمومی مثل `*.com` یا `*.github.io` رد می‌شود. مدیر هنگام تأیید علامت عمومی را می‌بیند.
- `limits`: آنچه شما می‌خواهید. سرور کمتر از این و سقف خودش را می‌دهد.
- `settings`: فرمی که مدیر پر می‌کند. نوع‌ها `string`، `text`، `number`، `select`، `channel` و `bool` هستند. `secret: true` مقدار را برای همیشه پنهان می‌کند.

مدیر هر دسترسی را می‌بیند و تأیید می‌کند. نسخهٔ بعدی که بیشتر بخواهد باید دوباره تأیید شود.

## سرور چه چیزی را بررسی می‌کند

پیش از ذخیرهٔ هر چیزی، سرور حجم، تعداد فایل‌ها، حجم پس از باز کردن و نسبت فشرده‌سازی (بمب zip)، نام فایل‌ها (بدون `..`، مسیر مطلق و حرف درایو)، مانیفست، قوانین، آواتار، مجموع‌های کنترلی و امضا را بررسی می‌کند و همچنین اینکه `bot.wasm` کامپایل شود، فقط `cove_v1` و WASI را وارد کند و آنچه لازم است را صادر کند. zip هرگز روی دیسک باز نمی‌شود.

## محیط ایزوله

کد در [wazero](https://wazero.io) با WASI preview 1 و بدون سیستم فایل، محیط و سوکت اجرا می‌شود. تنها راه بیرون رفتن، ماژول میزبان `cove_v1` است.

- برای هر ربات یک نمونه. `limits.call_ms` زمانی است که یک رویداد می‌تواند صرف اجرای کد شما کند. زمان انتظار برای پاسخ `http_fetch` حساب نمی‌شود، پس یک سرویس هوش مصنوعی کند آن را تمام نمی‌کند؛ حلقهٔ بی‌پایان همچنان متوقف می‌شود. سقف جداگانه‌ای برای کل رویداد با احتساب انتظار را مالک سرور تعیین می‌کند (پیش‌فرض ۱۲۰ ثانیه). فراتر رفتن از `limits.memory_mb` خطای اجرا می‌دهد.
- سهمیهٔ هر دقیقه برای رویداد، زمان اجرا و درخواست HTTP. رویداد اضافه حذف می‌شود.
- به‌طور پیش‌فرض پنج شکست در ده دقیقه ربات را خاموش می‌کند و به مدیران خبر می‌دهد. مالک سرور هر دو عدد را می‌تواند تغییر دهد.
- ربات‌ها پیام‌هایی را که ربات‌ها نوشته‌اند دریافت نمی‌کنند، پس دو ربات نمی‌توانند همدیگر را در حلقه بیندازند.
- در خوشه هر ربات فقط روی یک گره، یعنی گرهٔ رهبر، اجرا می‌شود.

وضعیت را در مخزن کلید-مقدار نگه دارید، نه در حافظه: نمونه پس از ده دقیقه بی‌کاری بسته می‌شود و هر لحظه ممکن است دوباره ساخته شود.

## رویدادها

تابع `cove_on_event(ptr, len)` شما یک رویداد JSON می‌گیرد:

```json
{ "v": 1, "type": "command", "bot": { "id": "...", "username": "echo_bot" },
  "channel_id": "...", "user": { "id": "...", "username": "ann", "is_bot": false },
  "command": { "name": "echo", "args": "hello" }, "message": { "id": "...", "text": "/echo hello" } }
```

| `type` | فیلدهای اضافه | لازم است |
| --- | --- | --- |
| `command` | `command`، `message` | `commands` |
| `message` | `message` | `messages` (یا `mentions` وقتی ربات نام برده شود) |
| `member_join` | | `member_join` |
| `reaction` | `reaction` | `reactions` |
| `schedule` | `schedule: {name, payload}` | `schedule` |
| `start` | | هیچ؛ پس از نصب، به‌روزرسانی، روشن شدن و تغییر تنظیمات فرستاده می‌شود |

در برنامهٔ وب آرگومان دستوری که فاصله دارد باید در گیومه نوشته شود، مثلاً `/echo "hello there"`.

## API میزبان `cove_v1`

هر import چهار مقدار `(req_ptr, req_len, out_ptr, out_cap)` می‌گیرد و یک طول برمی‌گرداند. درخواست JSON است. پاسخ `{"ok":true,"result":...}` یا `{"ok":false,"error":{"code":"...","message":"..."}}` است. اگر پاسخ از `out_cap` بزرگ‌تر باشد با فراخوانی `result` آن را بخوانید. مقدار منفی یعنی یک اشاره‌گر خارج از محدوده بوده است.

| Import | درخواست | لازم است |
| --- | --- | --- |
| `send_message` | `channel_id`، `text`، `reply_to?` | `send_message` |
| `edit_message`، `delete_message` | `channel_id`، `message_id`، `text?` | `edit_own_messages`، `delete_own_messages` |
| `react` | `channel_id`، `message_id`، `emoji`، `remove?` | `react` |
| `pin_message` | `channel_id`، `message_id`، `unpin?` | `manage_pins` |
| `create_sub_bot` | `username`، `description?` | `create_sub_bots` |
| `kv_get`، `kv_set`، `kv_delete`، `kv_list` | `key`، `value`، `prefix`... | `storage.max_kb` بیشتر از ۰ |
| `http_fetch` | `url`، `method?`، `headers?`، `body?`، `timeout_ms?`، `max_bytes?` | `network.allow` |
| `set_timer`، `cancel_timer` | `name`، `delay_ms`، `every_ms?`، `payload?` | `schedule` |
| `get_settings`، `get_info`، `log` | | |

کدهای خطا: `invalid_request`، `permission_denied`، `not_found`، `rate_limited`، `quota_exceeded`، `forbidden_host`، `network_error`، `not_in_channel`، `internal`.

محدودیت‌ها: کلید حداکثر ۱۲۸ بایت، مقدار ۶۴ کیلوبایت، حداکثر ۲۰۰۰ ورودی و حداکثر ۲۰ زمان‌سنج. پیام‌ها برای هر گفتگو محدودیت سرعت دارند.

`http_fetch` فقط با HTTPS روی درگاه ۴۴۳ و فقط با میزبان‌هایی که فهرست کرده‌اید کار می‌کند. نشانی هنگام برقراری اتصال دوباره بررسی می‌شود، پس نام‌هایی که به نشانی خصوصی، loopback، link-local یا فراداده اشاره کنند رد می‌شوند و هر تغییر مسیر (حداکثر سه بار) به همین شکل بررسی می‌شود: **همهٔ میزبان‌هایی را که یک تغییر مسیر می‌تواند به آن‌ها برسد فهرست کنید.** مثلاً دانلود از Google Drive و Docs به `*.googleusercontent.com` هدایت می‌شود، پس آن را هم فهرست کنید وگرنه تغییر مسیر رد می‌شود. به‌طور پیش‌فرض بدنهٔ درخواست حداکثر ۱۰ مگابایت، پاسخ حداکثر ۲۵ مگابایت و هر فراخوانی حداکثر ۶۰ ثانیه است؛ مالک سرور می‌تواند این‌ها را تغییر دهد. با `max_bytes` سرور پاسخ را در همان اندازه می‌برد (و `truncated` برابر true می‌شود). پاسخ در حافظهٔ شما کپی و تجزیه می‌شود، پس سرور آن را به حدود یک‌سوم `limits.memory_mb` هم محدود می‌کند: رباتی با ۶۴ مگابایت حافظه در هر پاسخ تا حدود ۲۱ مگابایت می‌خواند. برای فایل‌های بزرگ‌تر تکه‌تکه با `max_bytes` و سرایند `Range` بخوانید یا حافظهٔ بیشتر بخواهید.

## با Go بسازید

SDK از ابزار استاندارد Go استفاده می‌کند: `GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared`. ربات کنترل‌کننده‌اش را در `init()` ثبت می‌کند و `main()` خالی می‌ماند:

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

سپس آن را بسازید و بسته‌بندی کنید:

```
node packages/cove-bot-sdk/build.mjs examples/bots/echo
```

نتیجه `examples/bots/echo.covebot` است که آمادهٔ بارگذاری است. دستور `covebot` (در `backend/cmd/covebot`) برای امضا `build`، `pack`، `check` و `keygen` دارد. برای نوشتن ربات به زبان‌های دیگر آن را به یک reactor از WASI کامپایل کنید که `memory`، `cove_alloc` و `cove_on_event` را صادر و `cove_v1` را وارد کند؛ Go SDK شکل کار را نشان می‌دهد. مسیر JavaScript برنامه‌ریزی شده اما هنوز منتشر نشده است.
