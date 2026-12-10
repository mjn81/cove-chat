---
title: Создайте своего первого бота
description: Создайте бота, установите его в канал, ответьте на слэш-команду и добавьте кнопки примерно за десять минут.
sidebar:
  order: 2
---

Это руководство проведет вас от нуля до бота, который отвечает на `/ping`, показывает счетчик с кнопкой и предлагает меню, заменяющее клавиатуру. Полный справочник — [Боты](/ru/docs/api/bots/); полная работающая версия этого руководства — [пример бота](https://github.com/cove-suite/cove-chat/tree/main/examples/bot-go) в репозитории.

## 1. Создайте бота и получите токен

Откройте **Settings > Bots > Create bot**. На сервере по умолчанию создавать ботов могут только администраторы; администратор может разрешить это всем, задав в панели администратора параметр `bots.creation = users`. Дайте боту имя строчными буквами, например `pingbot`, и скопируйте появившийся токен: он показывается **один раз**. Если вы его потеряете, выпустите новый в настройках бота.

Токен выглядит как `<bot_id>.<secret>`. Его содержит каждый запрос:

```http
Authorization: Bot <bot_id>.<secret>
```

```bash
curl -H "Authorization: Bot $TOKEN" https://chat.example.com/api/bots/me
```

## 2. Установите его в канал

В канале, которым вы управляете, откройте **channel settings > Bots > Add a bot**, выберите `pingbot` и укажите, что ему разрешено. По умолчанию включено только **Send messages**. Добавьте **Read all messages**, если боту нужно видеть каждое сообщение, а не только те, где его упоминают, и **See members**, чтобы знать, кто присоединяется. Боты никогда не бывают администраторами.

## 3. Зарегистрируйте команду

```bash
curl -X PUT -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/bots/me/commands \
  -d '{"commands":[{"name":"ping","description":"Check that the bot is alive"}]}'
```

Введите `/` в канале: `/ping` появится в автодополнении.

## 4. Получайте события

Подключите WebSocket к `/gateway/bot` с тем же заголовком `Authorization` (или укажите боту в настройках публичный HTTPS-вебхук и обрабатывайте подписанные POST). На Go:

```go
conn, _, err := websocket.Dial(ctx, "wss://chat.example.com/gateway/bot", &websocket.DialOptions{
	HTTPHeader: http.Header{"Authorization": {"Bot " + token}},
})
for {
	_, data, err := conn.Read(ctx)
	// data is {"id","type","bot_id","payload"}; "hello" comes first
}
```

Когда кто-то выполняет `/ping`, вы получаете:

```json
{ "type": "interaction_create", "payload": {
    "id": "7c1…", "token": "Qx…", "type": "command", "channel_id": "…",
    "user": { "id": "…", "username": "alice" }, "data": { "name": "ping", "options": {} } } }
```

## 5. Ответьте на него

```bash
curl -X POST -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/interactions/$ID/$INTERACTION_TOKEN/callback \
  -d '{"type":"message","text":"Pong!"}'
```

У вас есть 15 минут и два ответа на одно взаимодействие (например, `ack` сейчас и сообщение позже).

## 6. Добавьте кнопки

```bash
curl -X POST -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/bots/me/channels/$CHANNEL/messages \
  -d '{"text":"Count: 0","buttons":[[{"label":"+1","style":"primary","custom_id":"inc"}]]}'
```

Нажатие кнопки отправляет вам `interaction_create` с `type: "button"`, `data.custom_id: "inc"` и `message_id`. Ответьте `{"type":"update_message","text":"Count: 1","buttons":[…]}`, чтобы изменить то же сообщение. Кнопки-ссылки используют `"url": "https://…"` вместо `custom_id`.

## 7. Замените клавиатуру меню

```bash
curl -X PUT -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/bots/me/channels/$CHANNEL/keyboard \
  -d '{"rows":[[{"label":"Roll d6","custom_id":"roll6"},{"label":"Roll d20","custom_id":"roll20"}]],"placeholder":"Pick an action","persistent":true}'
```

Для всех в канале поле ввода сообщения заменяется этой сеткой кнопок, пока вы не выполните `DELETE` для клавиатуры, человек не переключится обратно на набор текста или (при `"one_time": true`) после первого нажатия. Нажатия доходят до бота как взаимодействия `keyboard`.

## Что нужно знать

- **Шифрование.** Вы никогда не работаете с ключами. Вы отправляете и получаете открытый текст по TLS; сервер шифрует и расшифровывает для каналов, в которых установлен бот. Люди, устанавливающие вашего бота, должны знать, что вы можете читать то, что позволяют его области доступа.
- **Ограничения.** 5 сообщений в секунду на канал, 4000 символов на сообщение, кнопки 5x5, 100 команд. Полная таблица приведена в разделе [Боты](/ru/docs/api/bots/).
- **Будьте готовы к перезапускам.** Шлюз не является очередью: после переподключения прочитайте историю (`messages.read`), если нельзя пропускать сообщения. Вебхуки повторяются только в течение нескольких минут.

## Попробуйте пример бота на своей машине

В репозитории есть работающий бот (`examples/bot-go`) и скрипт начальных данных, который готовит для него локальный сервер, так что с ботами можно поиграть за две минуты. Он никогда не запускает сервер за вас и никогда не фиксирует секрет в коммите.

```bash
make dev-back          # your local server (leave it running)
make dev-seed-bots     # a public bot "covebot", channels #bot-lab and #bot-lab-2 with the bot installed, welcome messages
make dev-bot           # starts the bot (reads its token from examples/bot-go/.env.local)
```

Откройте **#bot-lab**: меню действий бота заменяет клавиатуру, а `/ping`, `/roll 20`, `/poll "Lunch?"`, `/counter` и `/help` все отвечают. Бот также появляется в **Explore > Bots**; нажатие **Message** начинает чат с ним (бот здоровается и предлагает своё меню).

Как это работает: скрипт входит с `COVE_SEED_USER` / `COVE_SEED_PASSWORD`, если они заданы, иначе с аккаунтом, сохраненным в `.dev-seed.local`, иначе регистрирует новый аккаунт `botdev` со случайным паролем (выводится один раз и сохраняется в `.dev-seed.local`). В новой базе данных этот аккаунт становится владельцем сервера; в существующей сервер должен разрешать ему создавать ботов (панель администратора > Bots или `bots.creation = "users"`). Повторный запуск скрипта ничего не меняет. Оба файла исключены из git.
