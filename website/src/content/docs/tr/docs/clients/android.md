---
title: Android uygulaması
description: Yerel Cove Android istemcisini kurun ve sunucunuza bağlayın.
---

Android istemcisi yereldir (Kotlin ve Jetpack Compose). Mesajlaşmayı, sesli notları, grup aramalarını, Whisper'ı ve kaydırarak yanıtla ve ilet özelliklerini destekler.

## Kurulum

APK'yı [en son sürümden](https://github.com/cove-suite/cove-chat/releases/latest) indirin ve Android sorduğunda tarayıcınızdan veya dosya yöneticinizden kuruluma izin verin.

## Bağlanma

İlk açılışta sunucu seçme ekranında sunucu adresinizi girin, ardından oturum açın veya kaydolun. `chat.example.com` gibi çıplak bir alan adı yeterlidir: uygulama önce `https` dener. Önce bir göz atmak için `demo.covechat.dev` yazın. Ayrıntılar ve sorun giderme için bkz. [İstemciyi sunucuya bağlama](../connect/).

## Kendiniz derleyin

```bash
make android/compile     # fast Kotlin compile check
make android/build       # debug APK
make android/install     # install on a connected device or emulator
```

## Güncellemeler

GitHub'dan ya da indirilmiş bir APK'dan kurulan derlemeler kendilerini güncelleyebilir. Uygulama mağazasından gelen derlemeler bunun yerine mağaza tarafından güncellenir.

- **Kontrol.** Başlangıçtan sonra uygulama, sürüm manifestini kullanarak ve GitHub'a dönüş yaparak günde en fazla bir kez daha yeni bir APK arar. Kontrol, Cove oturumunuzu göndermez.
- **Nerede görünür.** Ayarlar'ın en üstünde rozetli bir **Güncelleme mevcut** kaydı ve sohbet listesinde bir kez gösterilen, kapatılabilir bir kart. Asla iletişim kutusu açmaz ve hiçbir şeyi engellemez.
- **İndirme.** **Ayarlar > Uygulama güncellemeleri** bölümünde notları okuyun ve **İndir** düğmesine dokunun. **Güncellemeleri otomatik indir** varsayılan olarak kapalıdır; açıkken yalnızca ölçülmeyen Wi-Fi üzerinde indirir.
- **Doğrulama.** APK, indirmeden sonra ve yükleyici açılmadan hemen önce manifestteki SHA-256 ile kontrol edilir. Eşleşmeyen dosya silinir.
- **Kurulum.** **Güncellemeyi kur** düğmesine dokunun. Android, Cove'dan uygulama kurması için izin ister ("bilinmeyen uygulamaları kur"); henüz izin verilmemişse Cove önce o ayarlar ekranını açar. Android ardından kendi onayını gösterir, böylece bir güncelleme asla sessizce kurulmaz.

:::caution
Android kurulum akışı yenidir ve yalnızca birim testleriyle kontrol edildi, henüz bir cihaz yelpazesinde denenmedi. Önce bir test kurulumunda deneyin. APK'yı her zaman [sürümler sayfasından](https://github.com/cove-suite/cove-chat/releases/latest) elle kurabilirsiniz.
:::
