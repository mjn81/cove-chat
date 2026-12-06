---
title: Geliştirme ortamı
description: Yerel bir Cove geliştirme ortamı kurun ve depoda yolunuzu bulun.
---

## Depo turu

| Yol | Nedir |
|---|---|
| `backend/` | Go sunucusu: REST, WebSocket hub'ı, WebRTC SFU, BadgerDB |
| `client-web/` | React 19, Vite, TypeScript, Tailwind, Shadcn, React Query, Zustand |
| `client-android/` | Yerel Android istemcisi |
| `client-desktop/` | Wails masaüstü kabuğu |
| `website/` | Bu site |
| `Makefile` | Derlemeler, testler ve lint için tek giriş noktası. `make help` çalıştırın |

## Yerel çalıştırma

```bash
make front/install
make dev          # backend and web client together
```

Ya da ayrı ayrı: `make dev-back` ve `make dev-front`. Web istemcisi `http://localhost:5173` üzerinde çalışır; bu, varsayılan `server.frontend_origin` değeriyle aynıdır.

`make dev-back`, sunucuyu sabit bir yola derler (`backend/bin/cove-server-dev`, Windows'ta `.exe` uzantılı) ve o dosyayı çalıştırır. `go run` her başlangıçta yeni bir geçici yol kullanır ve Windows Defender Güvenlik Duvarı her seferinde ağ erişimi sorardı. Sabit bir yolda bir kez sorar ve yanıtınızı hatırlar. `make dev-back` ayrıca `COVE_BIND_HOST=127.0.0.1` ayarlar; böylece geliştirme sunucusu yalnızca loopback üzerinde dinler (HTTP, WebRTC ve gömülü TURN sunucusu) ve Windows hiç soru sormaz.

`make test` test ikililerinde aynısını yapar: her biri çalışmadan önce `scripts/go-test-exec.sh` aracılığıyla `backend/bin/test/<paket>.test` yoluna (Windows'ta `.exe` uzantılı) kopyalanır. Tüm test soketleri `127.0.0.1` adresine bağlanır.

## Kurallar

- Ne zaman bir `make` hedefi varsa ham `go` veya `pnpm` komutları yerine onu kullanın.
- Web istemcisi **yalnızca pnpm** kullanır. `package-lock.json` ya da `yarn.lock` işlemlenmez.
- Yeni hook, yardımcı fonksiyon ve yardımcı yazmadan önce mevcut olanları arayın.
- Mock veri yok. Arayüzün var olmayan bir uç noktaya ihtiyacı varsa önce arka plan rotasını yazın.

Bir pull request açmadan önce [Testler ve standartlar](../testing-and-standards/) sayfasına bakın.
