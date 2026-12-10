---
title: اولین ربات خود را بسازید
description: در حدود ده دقیقه یک ربات بسازید، در یک کانال نصب کنید، به یک دستور اسلش پاسخ بدهید و دکمه اضافه کنید.
sidebar:
  order: 2
---

این راهنما شما را از هیچ به رباتی می‌رساند که به `/ping` پاسخ می‌دهد، با یک دکمه شمارنده نشان می‌دهد و منویی ارائه می‌کند که جای صفحه‌کلید را می‌گیرد. مرجع کامل [ربات‌ها](/fa/docs/api/bots/) است؛ نسخهٔ کامل و قابل اجرای این راهنما [ربات نمونه](https://github.com/cove-suite/cove-chat/tree/main/examples/bot-go) در مخزن است.

## 1. ربات را بسازید و توکن بگیرید

**تنظیمات > ربات‌ها > ساخت ربات** را باز کنید. روی سرور پیش‌فرض فقط مدیران می‌توانند ربات بسازند؛ مدیر می‌تواند با تنظیم `bots.creation = users` در پنل مدیریت این اجازه را به همه بدهد. یک نام با حروف کوچک مثل `pingbot` بدهید و توکنی را که ظاهر می‌شود کپی کنید: **یک بار** نمایش داده می‌شود. اگر آن را گم کردید، از تنظیمات ربات آن را بچرخانید.

توکن شبیه `<bot_id>.<secret>` است. هر درخواست آن را همراه دارد:

```http
Authorization: Bot <bot_id>.<secret>
```

```bash
curl -H "Authorization: Bot $TOKEN" https://chat.example.com/api/bots/me
```

## 2. آن را در یک کانال نصب کنید

در کانالی که مدیر آن هستید **تنظیمات کانال > ربات‌ها > افزودن ربات** را باز کنید، `pingbot` را انتخاب کنید و مشخص کنید چه کارهایی بتواند بکند. پیش‌فرض فقط **ارسال پیام** است. اگر ربات باید همهٔ پیام‌ها را ببیند و فقط پیام‌هایی که آن را منشن می‌کنند کافی نیست، **خواندن همهٔ پیام‌ها** را اضافه کنید، و برای دانستن اینکه چه کسی می‌پیوندد **دیدن اعضا** را. ربات‌ها هرگز مدیر نیستند.

## 3. یک دستور ثبت کنید

```bash
curl -X PUT -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/bots/me/commands \
  -d '{"commands":[{"name":"ping","description":"Check that the bot is alive"}]}'
```

در کانال `/` را تایپ کنید: ‏`/ping` در تکمیل خودکار ظاهر می‌شود.

## 4. رویدادها را دریافت کنید

یک WebSocket به `/gateway/bot` با همان هدر `Authorization` وصل کنید (یا در تنظیمات ربات یک وب‌هوک عمومی HTTPS بدهید و POSTهای امضاشده را مدیریت کنید). در Go:

```go
conn, _, err := websocket.Dial(ctx, "wss://chat.example.com/gateway/bot", &websocket.DialOptions{
	HTTPHeader: http.Header{"Authorization": {"Bot " + token}},
})
for {
	_, data, err := conn.Read(ctx)
	// data is {"id","type","bot_id","payload"}; "hello" comes first
}
```

وقتی کسی `/ping` را اجرا می‌کند این را دریافت می‌کنید:

```json
{ "type": "interaction_create", "payload": {
    "id": "7c1…", "token": "Qx…", "type": "command", "channel_id": "…",
    "user": { "id": "…", "username": "alice" }, "data": { "name": "ping", "options": {} } } }
```

## 5. پاسخ بدهید

```bash
curl -X POST -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/interactions/$ID/$INTERACTION_TOKEN/callback \
  -d '{"type":"message","text":"Pong!"}'
```

برای هر تعامل 15 دقیقه و دو پاسخ فرصت دارید (مثلاً الان `ack` و بعداً یک پیام).

## 6. دکمه اضافه کنید

```bash
curl -X POST -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/bots/me/channels/$CHANNEL/messages \
  -d '{"text":"Count: 0","buttons":[[{"label":"+1","style":"primary","custom_id":"inc"}]]}'
```

با فشردن دکمه، یک `interaction_create` با `type: "button"`، ‏`data.custom_id: "inc"` و `message_id` برایتان می‌آید. با `{"type":"update_message","text":"Count: 1","buttons":[…]}` پاسخ بدهید تا همان پیام ویرایش شود. دکمه‌های پیوند به‌جای `custom_id` از `"url": "https://…"` استفاده می‌کنند.

## 7. صفحه‌کلید را با یک منو جایگزین کنید

```bash
curl -X PUT -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/bots/me/channels/$CHANNEL/keyboard \
  -d '{"rows":[[{"label":"Roll d6","custom_id":"roll6"},{"label":"Roll d20","custom_id":"roll20"}]],"placeholder":"Pick an action","persistent":true}'
```

برای همهٔ اعضای کانال، کادر پیام با آن شبکهٔ دکمه‌ها جایگزین می‌شود، تا وقتی که صفحه‌کلید را با `DELETE` حذف کنید، کاربری به تایپ برگردد، یا (با `"one_time": true`) پس از اولین فشردن. فشردن‌ها به شکل تعامل‌های `keyboard` به ربات می‌رسند.

## نکاتی که باید بدانید

- **رمزنگاری.** هرگز با کلیدها سروکار ندارید. متن ساده را روی TLS می‌فرستید و دریافت می‌کنید؛ سرور برای کانال‌هایی که ربات در آن‌ها نصب است رمزنگاری و رمزگشایی می‌کند. کسانی که ربات شما را نصب می‌کنند باید بدانند که می‌توانید آنچه را دامنه‌های آن اجازه می‌دهد بخوانید.
- **محدودیت‌ها.** 5 پیام در ثانیه برای هر کانال، 4000 نویسه برای هر پیام، دکمه‌های 5×5، 100 دستور. جدول کامل در [ربات‌ها](/fa/docs/api/bots/) است.
- **برای راه‌اندازی مجدد آماده باشید.** گیت‌وی صف نیست: اگر نباید پیامی را از دست بدهید، پس از اتصال مجدد تاریخچه را بخوانید (`messages.read`). وب‌هوک‌ها فقط تا چند دقیقه دوباره تلاش می‌شوند.

## ربات نمونه را روی دستگاه خودتان امتحان کنید

مخزن یک ربات کارا (`examples/bot-go`) و یک seed دارد که یک سرور محلی را برای آن آماده می‌کند، تا در دو دقیقه با ربات‌ها کار کنید. هرگز خودش سرور راه نمی‌اندازد و هرگز رازی را کامیت نمی‌کند.

```bash
make dev-back          # your local server (leave it running)
make dev-seed-bots     # a public bot "covebot", channels #bot-lab and #bot-lab-2 with the bot installed, welcome messages
make dev-bot           # starts the bot (reads its token from examples/bot-go/.env.local)
```

**#bot-lab** را باز کنید: منوی کنشی ربات جای صفحه‌کلید را می‌گیرد و `/ping`، ‏`/roll 20`، ‏`/poll "Lunch?"`، ‏`/counter` و `/help` همه پاسخ می‌دهند. ربات در **کاوش > ربات‌ها** هم دیده می‌شود؛ با فشردن **پیام** گفتگو با آن شروع می‌شود (ربات به شما خوشامد می‌گوید و منوی خود را ارائه می‌کند).

نحوهٔ کار: اگر `COVE_SEED_USER` / `COVE_SEED_PASSWORD` تنظیم شده باشد seed با آن‌ها وارد می‌شود، وگرنه با حساب ذخیره‌شده در `.dev-seed.local`، وگرنه حساب جدیدی به نام `botdev` با رمز عبور تصادفی ثبت می‌کند (یک بار چاپ می‌شود و در `.dev-seed.local` ذخیره می‌شود). روی پایگاه دادهٔ تازه آن حساب مالک سرور می‌شود؛ روی پایگاه دادهٔ موجود، سرور باید اجازهٔ ساخت ربات به آن بدهد (پنل مدیریت > ربات‌ها، یا `bots.creation = "users"`). اجرای دوبارهٔ seed چیزی را تغییر نمی‌دهد. هر دو فایل در git نادیده گرفته می‌شوند.
