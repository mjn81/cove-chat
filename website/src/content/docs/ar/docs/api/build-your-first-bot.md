---
title: ابنِ أول بوت لك
description: أنشئ بوتًا، وثبّته في قناة، وأجب عن أمر شرطة مائلة وأضف أزرارًا، في نحو عشر دقائق.
sidebar:
  order: 2
---

يأخذك هذا الدليل من الصفر إلى بوت يجيب عن `/ping`، ويعرض عدّادًا بزر، ويقدّم قائمة تحل محل لوحة المفاتيح. المرجع الكامل هو [البوتات](/ar/docs/api/bots/)؛ ونسخة كاملة قابلة للتشغيل من هذا الدليل هي [البوت التجريبي](https://github.com/cove-suite/cove-chat/tree/main/examples/bot-go) في المستودع.

## 1. أنشئ البوت واحصل على رمز (token)

افتح **Settings > Bots > Create bot**. على الخادم الافتراضي يستطيع المشرفون فقط إنشاء بوتات؛ ويمكن لمشرف أن يسمح للجميع بالإعداد `bots.creation = users` في لوحة المشرف. امنحه اسمًا بأحرف صغيرة مثل `pingbot` وانسخ الرمز الذي يظهر: يُعرض **مرة واحدة**. إذا فقدته، فجدّده من إعدادات البوت.

يبدو الرمز هكذا `<bot_id>.<secret>`. يحمله كل طلب:

```http
Authorization: Bot <bot_id>.<secret>
```

```bash
curl -H "Authorization: Bot $TOKEN" https://chat.example.com/api/bots/me
```

## 2. ثبّته في قناة

في قناة تديرها افتح **channel settings > Bots > Add a bot**، واختر `pingbot` وحدد ما يُسمح له به. الافتراضي هو **Send messages** فقط. أضف **Read all messages** إذا كان على البوت أن يرى كل رسالة بدل تلك التي تشير إليه فقط، و**See members** ليعرف من ينضم. البوتات ليست مشرفين أبدًا.

## 3. سجّل أمرًا

```bash
curl -X PUT -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/bots/me/commands \
  -d '{"commands":[{"name":"ping","description":"Check that the bot is alive"}]}'
```

اكتب `/` في القناة: يظهر `/ping` في الإكمال التلقائي.

## 4. استقبل الأحداث

اتصل بـ WebSocket على `/gateway/bot` بترويسة `Authorization` نفسها (أو امنح البوت webhook عامًا بـ HTTPS في إعداداته وعالج طلبات POST الموقّعة). في Go:

```go
conn, _, err := websocket.Dial(ctx, "wss://chat.example.com/gateway/bot", &websocket.DialOptions{
	HTTPHeader: http.Header{"Authorization": {"Bot " + token}},
})
for {
	_, data, err := conn.Read(ctx)
	// data is {"id","type","bot_id","payload"}; "hello" comes first
}
```

عندما ينفّذ أحدهم `/ping` تتلقى:

```json
{ "type": "interaction_create", "payload": {
    "id": "7c1…", "token": "Qx…", "type": "command", "channel_id": "…",
    "user": { "id": "…", "username": "alice" }, "data": { "name": "ping", "options": {} } } }
```

## 5. أجب عنه

```bash
curl -X POST -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/interactions/$ID/$INTERACTION_TOKEN/callback \
  -d '{"type":"message","text":"Pong!"}'
```

لديك 15 دقيقة وإجابتان لكل تفاعل (مثلًا `ack` الآن ورسالة لاحقًا).

## 6. أضف أزرارًا

```bash
curl -X POST -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/bots/me/channels/$CHANNEL/messages \
  -d '{"text":"Count: 0","buttons":[[{"label":"+1","style":"primary","custom_id":"inc"}]]}'
```

الضغط على الزر يرسل إليك `interaction_create` مع `type: "button"` و`data.custom_id: "inc"` و`message_id`. أجب بـ `{"type":"update_message","text":"Count: 1","buttons":[…]}` لتعديل الرسالة نفسها. تستخدم أزرار الروابط `"url": "https://…"` بدل `custom_id`.

## 7. استبدل لوحة المفاتيح بقائمة

```bash
curl -X PUT -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/bots/me/channels/$CHANNEL/keyboard \
  -d '{"rows":[[{"label":"Roll d6","custom_id":"roll6"},{"label":"Roll d20","custom_id":"roll20"}]],"placeholder":"Pick an action","persistent":true}'
```

لكل من في القناة يُستبدل صندوق الرسائل بشبكة الأزرار تلك إلى أن تنفّذ `DELETE` على لوحة المفاتيح، أو يعود شخص إلى الكتابة، أو (مع `"one_time": true`) بعد أول ضغطة. تصل الضغطات إلى البوت كتفاعلات `keyboard`.

## أمور يجب معرفتها

- **التشفير.** لا تتعامل مع المفاتيح أبدًا. ترسل وتستقبل نصًا صريحًا عبر TLS؛ ويشفّر الخادم ويفك التشفير للقنوات التي ثُبّت فيها البوت. على من يثبّتون بوتك أن يعرفوا أنك تستطيع قراءة ما تسمح به صلاحياته.
- **الحدود.** 5 رسائل في الثانية لكل قناة، و4000 حرف لكل رسالة، وأزرار 5x5، و100 أمر. الجدول الكامل في [البوتات](/ar/docs/api/bots/).
- **كن مستعدًا لإعادة التشغيل.** البوابة (gateway) ليست طابورًا: بعد إعادة الاتصال، اقرأ السجل (`messages.read`) إذا كان لا يجوز أن تفوتك رسائل. تُعاد محاولة webhooks لبضع دقائق فقط.

## جرّب البوت التجريبي على جهازك

يأتي المستودع ببوت يعمل (`examples/bot-go`) وبذرة تجهّز خادمًا محليًا له، فيمكنك اللعب مع البوتات في دقيقتين. لا يشغّل لك خادمًا أبدًا ولا يُودِع سرًّا أبدًا.

```bash
make dev-back          # your local server (leave it running)
make dev-seed-bots     # a public bot "covebot", channels #bot-lab and #bot-lab-2 with the bot installed, welcome messages
make dev-bot           # starts the bot (reads its token from examples/bot-go/.env.local)
```

افتح **#bot-lab**: تحل قائمة إجراءات البوت محل لوحة المفاتيح، وتجيب `/ping` و`/roll 20` و`/poll "Lunch?"` و`/counter` و`/help` جميعها. يظهر البوت أيضًا تحت **Explore > Bots**؛ والضغط على **Message** يبدأ محادثة معه (يحييك البوت ويعرض قائمته).

كيف يعمل: تسجّل البذرة الدخول بـ `COVE_SEED_USER` / `COVE_SEED_PASSWORD` إن ضُبطا، وإلا بالحساب المحفوظ في `.dev-seed.local`، وإلا تسجّل حسابًا جديدًا `botdev` بكلمة مرور عشوائية (تُطبع مرة واحدة وتُحفظ في `.dev-seed.local`). في قاعدة بيانات جديدة يكون ذلك الحساب مالك الخادم؛ وفي قاعدة موجودة يجب أن يسمح له الخادم بإنشاء بوتات (لوحة المشرف > Bots، أو `bots.creation = "users"`). تشغيل البذرة مرة أخرى لا يغيّر شيئًا. كلا الملفين مستثنى من git.
