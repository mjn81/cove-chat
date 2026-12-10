---
title: Masaüstü uygulaması
description: Cove masaüstü uygulamasını Windows, macOS ve Linux için yükleyin ve derleyin.
---

Masaüstü uygulaması, web istemcisi çevresinde bir [Wails](https://wails.io) kabuğudur. Herhangi bir Cove sunucusuna bağlanır ve aramaları ile ekran paylaşımını destekler. Çerezler yerine Bearer token ile kimlik doğrular.

## Kurulum

İşletim sisteminize uygun zip dosyasını [en son sürümden](https://github.com/cove-suite/cove-chat/releases/latest) indirin, çıkarın ve uygulamayı çalıştırın. İlk açılışta sunucunuzun adresini girin (`chat.example.com` gibi çıplak bir alan adı yeterlidir) ya da **Herkese açık demo sunucusunu kullan** düğmesine basın. Bkz. [İstemciyi sunucuya bağlama](../connect/).

## Kendiniz derleyin

Önkoşullar: Go, pnpm'li Node, Wails CLI ve platform araç zinciri (macOS'ta Xcode araçları, Windows'ta WebView2 ve bir C derleyicisi, Linux'ta GTK3 ve WebKit2GTK başlıkları).

```bash
make front/install
make front/build
make wails/build/windows   # or wails/build/mac, wails/build/linux
```

`make wails/dev`, geliştirme sırasında uygulamayı canlı yeniden yüklemeyle çalıştırır.

## Güncellemeler

Masaüstü uygulaması yeni sürümleri kendi kendine kontrol eder ama siz istemeden asla bir şey indirmez ya da yüklemez.

- **Kontrol.** İlk kontrol başlangıçtan kısa bir süre sonra, ardından her 6 saatte bir çalışır. **Ayarlar > Bildirimler > Güncellemeler** içinden kapatın.
- **Nerede görünür.** Daha yeni bir sürüm mevcut olduğunda, sol kenar çubuğunda profil kartınızın hemen üstünde noktalı küçük bir simge belirir (arama sırasında arama çubuğunun altında). Açılan penceresinde sürümü ve sürüm notlarını **İndir** ile gösterir; ardından bir ilerleme çubuğu ve **Güncellemek için yeniden başlat** gelir. **Ayarlar > Güncellemeler** aynı eylemleri artı **Şimdi kontrol et** sunar.
- **İsteğe bağlı indirme.** İndirmek bir tıklama gerektirir. **Güncellemeleri otomatik indir** varsayılan olarak kapalıdır; dosyanın arka planda getirilmesini isterseniz açın. Yükleme her zaman bir tıklama gerektirir ve bir arama sürüyorsa ya da bir sohbette gönderilmemiş bir taslak varsa uygulama önce sorar.
- **Doğrulama.** İndirme yazılırken hash'i hesaplanır ve sürüm manifestindeki (veya `SHA256SUMS`) SHA-256 ile karşılaştırılır. Eşleşmeyen dosya silinir. Dosya, yüklemeden hemen önce yeniden hash'lenir ve diskte değişmiş bir dosya reddedilir.
- **Yükleme ve geri alma.** Yeniden başlatmada uygulama, eski kopyayı `*.old` olarak adlandırarak (`Cove.exe`, `Cove` veya `Cove.app`) yerini değiştirir, yenisini başlatır ve yeni sürüm 60 saniye ayakta kalana kadar `*.old` dosyasını tutar. Yeni sürüm başlangıçta iki kez çökerse bir sonraki başlatma eskisini geri getirir.
- **Güncelleme kaynağı.** **Ayarlar > Güncellemeler > Güncelleme kaynağı** altından uygulamayı kendi manifest adresinize yönlendirebilirsiniz (varsayılan `https://covechat.dev/releases/manifest.json` olup GitHub yedektir). Manifest biçimi için bkz. [Sunucu güncellemeleri](../../administration/updates/#kendi-yansınızı-kullanın).
- **Salt okunur kurulumlar.** Uygulama kendini değiştiremeyeceği bir yerdeyse simge, sürüm sayfasına bağlantı verir.

:::caution
Yeniden başlatma ve takas mantığı yenidir. Testlerle kapsanmıştır ama her işletim sisteminde, imzasız bir `Cove.app` içeren macOS dahil, denenmemiştir. İlk güncellemeyi bir test kurulumunda deneyin ve elle rotayı aklınızda tutun: zip'i indirin, `sha256sum -c --ignore-missing SHA256SUMS` ile kontrol edin, uygulamayı değiştirin; bir güncellemeyi geri almak için uygulama kapalıyken `*.old` dosyasını geri adlandırın.
:::
