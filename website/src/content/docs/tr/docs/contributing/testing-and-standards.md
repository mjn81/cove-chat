---
title: Testler ve standartlar
description: Değişikliklerin nasıl test edileceği ve Cove'un uyduğu kodlama standartları.
---

## Pull request açmadan önce

| Alan | Komutlar |
|---|---|
| Arka plan | `make test` (race dedektörü açık), `make lint`, işleyici açıklamaları değiştiyse `make swagger` |
| Web istemcisi | `make front/typecheck`, `make front/lint`, `make front/test` |
| Web sitesi | `make site/typecheck`, `make site/build` |

## Arka plan

- Önce `backend/tests/` içinde (paket `tests`) başarısız bir test yazın, sonra uygulayın.
- Geçici bir dizinde gerçek BadgerDB ile dışa açık API'ler üzerinden test edin. Depoyu mock'lamayın.
- Her işleyici değişikliği; mutlu yolu, doğrulama hatasını, kimliksiz durumu (401) ve yetersiz rolü (403) kapsar.
- Her rota en azından kimlik doğrulamalıdır. Herkese açık rotalar istisnadır ve açık onay gerektirir.
- Her işleyicinin `**Access:**` satırı olan tam bir Swagger bloğu vardır. `make swagger` ile yeniden üretin.
- Projenin `logger` paketini kullanın, asla `fmt.Print` değil. Asla sır, token ya da mesaj gövdesi günlüğe yazılmaz.

## Web istemcisi

- Önce Shadcn bileşenleri, yalnızca tema token'ları (ham renk yok), lucide simgeleri.
- Kullanıcıya bakan her metin i18n'den geçer ve `en.json`, `fa.json`, `ar.json`, `ru.json` ve `tr.json` dosyalarında bulunur.
- Sağdan sola düzenin çalışması için mantıksal Tailwind sınıfları kullanın (`ms-*`, `ps-*`, `start-*`).
- Sunucu durumu React Query'de, arayüz durumu Zustand'da yaşar.
- `any` yok. `unknown` kullanın ve daraltın.

## Commit ve inceleme

Pull request'leri odaklı tutun. Yalnızca farkı değil davranış değişikliğini anlatın ve doğrulayamadığınız her şeyi not edin.
