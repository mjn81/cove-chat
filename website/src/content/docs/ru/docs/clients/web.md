---
title: Веб-клиент
description: Развертывание и использование веб-клиента Cove.
---

Веб-клиент — это статическое приложение на React. Ему нужно знать, где находится ваш API.

## Docker

Используйте образ `ghcr.io/cove-suite/covechat-webclient` и задайте `VITE_API_URL`. См. [Docker и Compose](../../self-hosting/docker/).

## Статический хостинг

```bash
make front/install
VITE_API_URL=https://chat.example.com make front/build
```

Загрузите `client-web/dist/` на любой статический хостинг. Настройте его так, чтобы для неизвестных путей он отдавал `index.html` (маршрутизация одностраничного приложения). Помните, что `server.frontend_origin` должен совпадать с origin, с которого раздается сайт.

## Требования к браузеру

Актуальные версии Chrome, Edge, Firefox и Safari. Для звонков, голосовых заметок и демонстрации экрана нужен HTTPS.

## Вход

Веб-сессии используют httpOnly cookie с защитой от CSRF, поэтому токены не хранятся в local storage.
