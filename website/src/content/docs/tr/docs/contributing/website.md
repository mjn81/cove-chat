---
title: Web sitesi, yol haritası ve çeviriler
description: Yol haritasını nasıl düzenleyeceğiniz ve bu siteyi nasıl çevireceğiniz.
---

Site `website/` dizininde yaşar (Astro ve Starlight). `make site/dev` ile çalıştırın, `make site/build` ile derleyin.

## Yol haritasını düzenleme

Giriş sayfasındaki ve yol haritası sayfasındaki her şey tek bir dosyadan gelir: `website/src/data/roadmap.yaml`.

```yaml
- id: markdown            # unique, lowercase, used for translations
  area: chat              # calls privacy admin clients chat i18n platform security files ops
  title: Markdown and link rendering
  note: Custom renderer with link highlighting.
```

- **Bir şey mi çıkardınız?** Bloğu kesin ve `shipped` aşamasının altına yapıştırın.
- **Bir şeye mi başladınız?** `now` altına taşıyın.
- **Yeni bir fikir mi?** Herhangi bir bloğu doğru aşamanın altına kopyalayın ve ona yeni bir `id` verin.
- Bir aşama durumu belirler (`shipped` bitti, `now` sürüyor, gerisi planlandı). Tek bir öğeyi `status: done | progress | planned` ekleyerek geçersiz kılın.
- İlerleme çubukları öğelerden hesaplanır, böylece güncellenecek yüzde yoktur.

Değişikliği işleyin. Deploy iş akışı siteyi yeniden derler.

## Siteyi çevirme

Giriş, indirme ve yol haritası sayfaları İngilizce, Farsça, Arapça, Rusça ve Türkçe olarak mevcuttur.

| Dosya | İçerdiği |
|---|---|
| `website/src/i18n/en.ts` | Tüm giriş metinleri. Gerçek kaynak |
| `website/src/i18n/fa.ts`, `ar.ts`, `ru.ts`, `tr.ts` | Çeviriler. Bir anahtar eksikse TypeScript derlemeyi başarısız kılar |
| `website/src/data/roadmap.fa.yaml`, `roadmap.ar.yaml`, `roadmap.ru.yaml`, `roadmap.tr.yaml` | Öğe `id` değerine göre yol haritası çevirileri. Eksik kimlikler İngilizceye döner |

Belge sayfaları önce İngilizcedir. Rusça ve Türkçede belge giriş sayfası, tanıtım ve hızlı başlangıç çevrilidir. Çevrilmemiş Farsça, Arapça, Rusça ve Türkçe adresleri (`/fa/docs/...`, `/ar/docs/...`, `/ru/docs/...`, `/tr/docs/...`), çeviri var olana kadar bir bildirimle İngilizce sayfayı gösterir. Bir sayfayı çevirmek için onu `website/src/content/docs/fa/docs/<aynı yol>` (ya da `ar/`, `ru/`, `tr/`) altına kopyalayın ve metni çevirin.
