---
title: Bağlantı önizlemeleri
description: Cove'un bir bağlantının altında başlık, açıklama ve görseli, sunucu ya da diğer üyeler bağlantıyı öğrenmeden ve ziyaret etmeden nasıl gösterdiği; ve bunu değiştiren tek isteğe bağlı ayar.
---

Bir mesajın ilk bağlantısının önizlemesi varsa, mesajı okuyanlar küçük bir kart görür: site adı, sayfa başlığı, kısa bir açıklama ve bir küçük resim. Cove bu kartı, **sunucunun hangi bağlantıları paylaştığınızı asla öğrenmeyeceği** ve **diğer üyelerin siteyle hiç iletişime geçmeyeceği** şekilde oluşturur.

## Nasıl çalışır

1. **Uygulamanız önizlemeyi göndermeden önce oluşturur.** Sayfayı kendisi alır, yalnızca `<head>` bölümünü okur (OpenGraph, Twitter kartı, başlık ve açıklama) ve görseli küçük bir JPEG'e (en fazla yaklaşık 100 KB) indirir.
2. **Önizleme şifreli mesajın içinde taşınır.** Başlık, açıklama (en çok 300 karakter), site adı, bağlantı ve görsel, tıpkı mesaj metni gibi sohbetin anahtarıyla şifrelenir. Küçük resim şifreli bir dosya olarak yüklenir. Sunucu yalnızca anlamsız bir veri bloğu saklar ve hiçbirini okuyamaz.
3. **Okuyanlar kartı çözdükleri veriden çizer.** Bağlantıyı hiç getirmezler; bu yüzden bir mesaj siteyi andı diye site onların IP adresini göremez. Karta tıklamak bağlantıyı `noopener noreferrer nofollow` ile açar.

Bir mesajda yalnızca **ilk bağlantı** önizleme alır. Whisper odalarında hiç önizleme olmaz. Önizlemeyi bilmeyen eski uygulamalar ek veriyi yok sayar ve mesajı eskisi gibi gösterir.

## Sayfa nerede alınır

| Uygulama | Sayfa nasıl alınır | Sunucu ne görür |
| --- | --- | --- |
| Masaüstü ve Android | Kendi cihazınızda, uygulamanın kendisi tarafından | Hiçbir şey |
| Web tarayıcısı | Tarayıcılar başka sitelerin sayfalarını alamaz; web uygulaması sunucunuzdan ister (`POST /api/link-preview`), **yalnızca yönetici açtıysa** | Yalnızca açıksa bağlantı |
| Web tarayıcısı, seçenek kapalı (varsayılan) | Alınmaz; mesaj önizlemesiz gider | Hiçbir şey |

Cihazda ya da sunucuda her getirme aynı şekilde sınırlıdır: yalnızca `http` ve `https`, en fazla 1 MB okuma, 5 saniye, en fazla 3 yönlendirme (her biri yeniden denetlenir), çerez yok, genel bir `User-Agent` ve **özel, loopback, link-local, çok noktaya yayın ya da bulut meta veri adreslerine bağlantı yok**. Adres denetimi gerçekten bağlanılan IP üzerinde yapılır; bu yüzden aramalar arasında yanıtını değiştiren bir ad (DNS rebinding) ağınıza ulaşamaz.

## Sunucudan getirmeyi açmak

Varsayılan olarak **kapalıdır**, çünkü açmak sunucunun her web kullanıcısının önizlediği her bağlantıyı görmesi demektir. Sunucu bunları asla kaydetmez, sonuçları yalnızca birkaç dakika bellekte tutar ve her hesabı dakikada 20 önizlemeyle sınırlar. Açmak için `config.toml` dosyasına ekleyip yeniden başlatın:

```toml
[link_preview]
enabled = true
rate_per_minute = 20
```

`GET /api/server-info` bundan sonra `"link_preview": true` bildirir ve web uygulaması uç noktayı çağırabileceğini bilir. Kapalıyken uç nokta `404` yanıtlar ve web uygulaması mesajları önizlemesiz gönderir. Masaüstü ve Android kullanıcıları her iki durumda da etkilenmez.

## Sizin kontrolünüz

- **Ayarlar > Gizlilik > Bağlantı önizlemeleri oluştur** (varsayılan açık) o cihazda önizlemeleri kapatır. Kapalıyken hiçbir şey getirilmez.
- Mesaj kutusunun üstündeki önizleme çipindeki küçük **x**, o tek mesaj için önizlemeyi kaldırır.
