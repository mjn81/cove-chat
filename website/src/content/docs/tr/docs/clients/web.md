---
title: Web istemcisi
description: Cove web istemcisini sunun ve kullanın.
---

Web istemcisi statik bir React uygulamasıdır. API'nizin nerede olduğunu bilmesi gerekir.

## Docker

`ghcr.io/cove-suite/covechat-webclient` imajını kullanın ve `VITE_API_URL` değerini ayarlayın. Bkz. [Docker ve Compose](../../self-hosting/docker/).

## Statik barındırma

```bash
make front/install
VITE_API_URL=https://chat.example.com make front/build
```

`client-web/dist/` dizinini herhangi bir statik barındırıcıya yükleyin. Bilinmeyen yollar için `index.html` sayfasına dönmesi (tek sayfa uygulaması yönlendirmesi) için onu yapılandırın. `server.frontend_origin` değerinin sitenin sunulduğu origin ile aynı olması gerektiğini unutmayın.

## Tarayıcı gereksinimleri

Chrome, Edge, Firefox ve Safari'nin güncel sürümleri. Aramalar, sesli notlar ve ekran paylaşımı HTTPS gerektirir.

## Oturum açma

Web oturumları CSRF korumalı bir httpOnly çerezi kullanır, böylece yerel depolamada hiçbir token saklanmaz.
