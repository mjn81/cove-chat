---
title: Kaynaktan derleme
description: Sunucuyu ve web istemcisini projenin Makefile'ı ile kendiniz derleyin.
---

## Önkoşullar

- Go 1.25
- Node 24 ve pnpm (`corepack enable`; sürüm `client-web/package.json` içinde sabitlenmiştir)
- `make`

## Derleme

```bash
git clone https://github.com/cove-suite/cove-chat.git
cd cove-chat

make build            # server binary: ./cove-server
make front/install    # pnpm install --frozen-lockfile
make front/build      # web client: client-web/dist/
```

`make help`, `test`, `lint`, `swagger`, `docker/build` ve Wails masaüstü derlemeleri dahil tüm hedefleri listeler.

## Çalıştırma

```bash
cp backend/config.toml.example config.toml
./cove-server
```

`client-web/dist/` dizinini herhangi bir statik barındırma hizmetiyle sunun. Web istemcisi API adresini derleme sırasında `VITE_API_URL` değerinden okur (Docker imajı bunun yerine başlatma sırasında yerleştirir).

## Sürüm derlemeleri

`make release`; Linux, macOS ve Windows için sunucuyu ve masaüstü uygulamalarını derler, ardından hepsini `release/dist/` altında zip'ler. Bkz. [Sürüm çıkarma](../../contributing/releasing/).
