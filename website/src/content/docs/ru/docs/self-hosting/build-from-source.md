---
title: Сборка из исходного кода
description: Соберите сервер и веб-клиент самостоятельно с помощью Makefile проекта.
---

## Предварительные требования

- Go 1.25
- Node 24 и pnpm (`corepack enable`; версия закреплена в `client-web/package.json`)
- `make`

## Сборка

```bash
git clone https://github.com/cove-suite/cove-chat.git
cd cove-chat

make build            # server binary: ./cove-server
make front/install    # pnpm install --frozen-lockfile
make front/build      # web client: client-web/dist/
```

`make help` перечисляет все цели, включая `test`, `lint`, `swagger`, `docker/build` и сборки настольного приложения на Wails.

## Запуск

```bash
cp backend/config.toml.example config.toml
./cove-server
```

Раздавайте `client-web/dist/` с любого статического хоста. Веб-клиент читает адрес API из `VITE_API_URL` во время сборки (образ Docker подставляет его при запуске).

## Релизные сборки

`make release` собирает сервер для Linux, macOS и Windows, а также настольные приложения, после чего упаковывает их в zip в `release/dist/`. См. [Выпуск релизов](../../contributing/releasing/).
