---
title: Çeviriler
description: Cove web istemcisine bir dil ekleyin ya da mevcut bir dili iyileştirin.
---

Çeviriler `client-web/src/i18n/locales/` altında `en.json`, `fa.json`, `ar.json`, `ru.json` ve `tr.json` olarak yaşar.

1. Anahtarı **beş dosyanın tümünde** ekleyin ya da değiştirin. İngilizce kopya değil, gerçek bir çeviri verin.
2. Anahtarları alana göre gruplandırın, örneğin `channels.create.title`.
3. `make front/test` çalıştırın. Bir dosyada anahtar eksikse `src/i18n/locales.test.ts` başarısız olur.

## Sağdan sola

Arapça sağdan sola işlenir; İngilizce, Rusça ve Türkçe soldan sağadır. Ürün kararıyla Farsça şu anda yalnızca metni çevirir ve soldan sağa kalır. Her iki yönün de çalışması için düzenleri mantıksal Tailwind sınıflarıyla yazın.

## Yeni bir dil eklemek

Önce yaklaşımın (dosya, yön, yazı tipleri) üzerinde anlaşılabilmesi için bir issue açın. Dil listesi ve yön yönetimi `client-web/src/i18n/index.ts` içinde yaşar.
