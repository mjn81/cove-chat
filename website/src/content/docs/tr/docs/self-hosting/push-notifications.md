---
title: Anlık bildirimler
description: Uygulama kapalıyken mesaj geldiğinde telefonları ve tarayıcıları Web Push ve UnifiedPush ile uyandırın; mesaj metni başkalarının sunucularından geçmez.
---

Anlık bildirimler, Cove kapalıyken yeni bir şey geldiğini kişinin cihazına haber verir. **Varsayılan olarak kapalıdır.**
Açtığınızda sunucu, kişinin kendi tarayıcısının ya da telefonunun kullandığı anlık bildirim servisi üzerinden küçük ve
şifreli bir uyandırma gönderir. Cihaz bunun üzerine sunucunuzla olağan bağlantısını kurar, yeni mesajı alır, elindeki
kanal anahtarıyla çözer ve bildirimi kendisi gösterir.

## Bir anlık bildirimde neler var

Bir anlık bildirim hiçbir zaman mesaj metni, gönderen adı, sohbet adı ya da dosya adı taşımaz. Gövdenin tamamı şudur:

```json
{ "type": "message", "channel_id": "…", "message_id": "…", "unread": 3 }
```

- `type` şimdilik her zaman `message` değerindedir.
- `channel_id` ve `message_id`, Cove'un adreslerinde zaten kullandığı anlamsız kimliklerdir. `message_id` olmayabilir.
- `unread`, kişinin o sohbette kaç yeni mesajı olduğuna dair bir ipucudur; böylece tek bir bildirim bir mesaj yığınını temsil
  edebilir.

Gövde, sunucunuzdan çıkmadan önce Web Push şemasıyla (RFC 8291) cihaza uçtan uca şifrelenir. Bu yüzden taşıyan anlık
bildirim servisi yalnızca anlamsız bir veri bloğunu, boyut sınıfını ve gönderim zamanını görür. Her Web Push ve
UnifiedPush uygulamasının yaptığı ödünleşim budur: servis bir cihaz için *bir* uyandırma yapıldığını anlayabilir, ama
neyle ilgili olduğunu asla.

Gizliliği koruyan diğer sınırlar:

- Yalnızca **çevrimdışı** kişiler uyandırılır. Uygulaması açık olan ya da canlı bağlantısı olan kişi mesajı her zamanki gibi
  o bağlantıdan alır.
- Kişinin sessize aldığı sohbetler, doğrudan bir @bahsetme dışında sessiz kalır. `@everyone` ve `@here`, kişi "Sessize
  alınmış sohbetlerde @everyone için bildir" ayarını açmadıkça sessize almayı izler.
- Bir kişiye bir sohbet için 10 saniyede en fazla bir bildirim gönderilir. Aradaki mesajlar, okunmamış sayısını taşıyan tek
  bir son bildirimde birleştirilir.
- Bildirimler mesaj yolundan ayrı bir kuyrukta işlenir; yavaş ya da bozuk bir anlık bildirim servisi bir sohbeti asla
  geciktiremez. Kuyruk doluysa düşen mesaj değil, uyandırmadır.
- Hatalar yalnızca sunucu hataları ve zaman aşımlarında, giderek uzayan aralıklarla (en çok 4 deneme) yeniden denenir.
  Anlık bildirim servisinden `404` ya da `410` gelmesi aboneliğin artık geçersiz olduğu anlamına gelir ve abonelik silinir.
- Sunucu, anlık bildirim adreslerini ve anahtarlarını günlüğüne asla yazmaz.
- Bir abonelik tek bir oturuma aittir. O oturum bittiğinde silinir: çıkış yapma, "oturumu sonlandır", "diğerlerini
  sonlandır", parola değişikliği ya da süre dolması.

## Açmak

`config.toml` dosyasına şunu ekleyip yeniden başlatın:

```toml
[push]
enabled = true
```

Olağan durum için hepsi bu kadar. İlk başlatmada sunucu bir **VAPID** anahtar çifti (Web Push servisleriyle kullandığı
kimlik) üretir, özel yarısını `security.master_password` değerinden türetilen bir anahtarla şifreler ve veritabanında
saklar. `vapid_public_key` ve `vapid_private_key` alanlarını boş bırakırsanız anahtar yeniden başlatmalarda korunur ve
yedeklerinizle birlikte taşınır. Kendi çiftinizi kullanmak isterseniz ikisini de dosyaya yazın (genel anahtar, sıkıştırılmamış
P-256 noktasının 87 karakterlik base64url biçimidir). Anahtarı değiştirirseniz her cihaz, uygulamayı bir sonraki açışında
kendiliğinden yeniden kaydolur.

| Anahtar | Varsayılan | Anlamı |
| --- | --- | --- |
| `enabled` | `false` | Anlık bildirimleri açar. Yeniden başlatma gerekir. |
| `vapid_public_key`, `vapid_private_key` | boş | Kendi VAPID çiftiniz; boş bırakırsanız bir çift üretilir ve saklanır. |
| `subscriber` | `https://<server.domain>` | VAPID belirtecine konan iletişim adresi ya da `mailto:` adresi; servis işletmecisi size ulaşabilsin diye. |
| `allow_private_endpoints` | `false` | Sunucunun özel ağ adreslerine bildirim göndermesine izin verir. Aşağıya bakın. |

Genel anahtar, `GET /api/server-info` yanıtında `push.vapid_public_key` olarak, `push.unified_push` ile birlikte yayımlanır.
İstemciler anahtarı oradan okur; onlara kopyalanacak bir şey yoktur.

## Tarayıcılar (Web Push)

Sunucuda anlık bildirimler açıksa web uygulaması **Ayarlar > Bildirimler** altında **Anlık bildirimler** anahtarını
gösterir. Açtığınızda tarayıcıdan izin ister ve bir service worker (`/cove-sw.js`) kaydeder. Sekme kapalıyken tarayıcının
anlık bildirim servisi bu worker'ı uyandırır, o da genel bir "Yeni mesaj" bildirimi gösterir. Kanal anahtarları Cove
açıkken yalnızca bellekte durduğundan worker hiçbir şeyi çözemez, dolayısıyla metin gösteremez; bu da içeriği tarayıcı
sağlayıcısının altyapısından da uzak tutar. Bildirime tıklamak sohbeti açar. Cove zaten açık ve odaktaysa bildirim
gösterilmez.

Gereksinimler:

- Site **HTTPS** üzerinden sunulmalıdır (tarayıcılar service worker ve anlık bildirimi yalnızca güvenli bağlamda
  kabul eder; deneme için `localhost` istisnadır).
- `/cove-sw.js`, sitenin kökünden ve kendi `Cache-Control: no-cache` başlığıyla sunulmalıdır; böylece tarayıcılar yeni
  sürümü hemen görür. Web imajıyla gelen `nginx.conf` bunu zaten yapar. Önüne başka bir ters vekil koyarsanız bu tek
  dosyayı önbelleğe almayın ve yeniden yazmayın.
- Sunucunuzun, tarayıcıların kullandığı anlık bildirim servislerine (örneğin `fcm.googleapis.com`,
  `updates.push.services.mozilla.com`, `*.push.apple.com`, `*.notify.windows.com`) **dışarı doğru HTTPS** erişimi olmalıdır.
  Yeni bir gelen bağlantı noktası eklenmez.
- Masaüstü uygulaması Web Push kullanmaz; kendi bağlantısını açık tutar.

## Android (UnifiedPush)

[UnifiedPush](https://unifiedpush.org), kullanıcının uyandırmaları kimin ileteceğini seçmesini sağlar: telefonda ntfy ya da
Nextcloud Push gibi bir dağıtıcı uygulama, kullanıcının seçtiği (herkese açık ya da kendi) bir anlık bildirim sunucusuyla
konuşur. Android için Cove'da Google hizmetleri yoktur; gün boyu açık bağlantı tutmaktan bu yolla kurtulur.

**Ayarlar > Bildirimler** altında "Cove kapalıyken bana bildir" anahtarının bir **Arka plan bağlantısı** seçimi vardır:

- **Otomatik** (varsayılan): sunucuda anlık bildirim açıksa ve bir dağıtıcı kuruluysa UnifiedPush kullanılır, değilse kalıcı
  bağlantıya dönülür.
- **UnifiedPush**: aynısı, ama seçim açıktır.
- **Kalıcı bağlantı**: eski davranış. Bir ön plan servisi soketi açık tutar (sessiz bildirimiyle birlikte). Hiçbir anlık
  bildirim servisi olmadan çalışır ve daha çok pil harcar.

Kalıcı bağlantı, sunucu cihazın kaydını onaylayana kadar çalışmaya devam eder; böylece geçiş sırasında hiçbir şey kaçmaz, sonra
durdurulur. Sunucu cihazın adresini reddederse (aşağıya bakın) ya da dağıtıcı kaydı bırakırsa uygulama kendiliğinden kalıcı
bağlantıya döner.

**Gelen aramalar:** anlık bildirim yalnızca mesaj uyandırmasını taşır, çalan bir aramayı değil. UnifiedPush tek arka plan
kipiyken gelen arama kapalı uygulamada çalmaz. Cove kapalıyken aramaların çalmasını istiyorsanız **Kalıcı bağlantı**yı seçin.

### Adres güvenliği (SSRF)

Bir UnifiedPush adresini **cihaz** verir ve sunucunuz o adrese POST yapar. Birinin bunu sunucunuza iç hizmetleri çağırtmak
için kullanmasını önlemek amacıyla sunucu yalnızca şu adresleri kabul eder:

- `https` kullanan (düz `http` yok, adreste kimlik bilgisi yok, en çok 2048 karakter) ve
- **genel** bir adrese çözülen adresler. Geri döngü, özel aralıklar, bağlantı-yerel adresler ve bulut meta veri adresleri
  (`169.254.169.254` gibi) bağlantı kurulurken reddedilir; yani sonradan ağınızın içini gösteren bir ad da engellenir.
  Yönlendirmeler hiçbir zaman izlenmez.

UnifiedPush sunucunuz kendi ağınızdaysa (örneğin VPN'inizin ardındaki `10.0.0.5` üzerinde bir ntfy), `allow_private_endpoints = true`
yapın. Bu, adres denetimini kapatır; yalnızca kayıt olabilenlere güveniyorsanız kullanın.

## Ters vekil notları

- API için özel bir şey gerekmez: `POST`/`DELETE /api/push/subscriptions` olağan kimlik doğrulamalı çağrılardır (web'de
  CSRF başlıklı çerez oturumu, Android uygulamasında Bearer belirteci).
- `/cove-sw.js` dosyasını önbelleksiz ve kökte tutun (yukarıya bakın). Tarayıcılar worker dosyasını kendileri de günde en az bir
  kez yeniden denetler.
- Giden güvenlik duvarları, sunucunun anlık bildirim servislerine 443 numaralı bağlantı noktasından ulaşmasına izin vermelidir.
  Anlık bildirimler için giden trafik vekili kullanılmaz; ağınız bir vekili zorunlu kılıyorsa, doğrudan erişime izin verilene kadar
  anlık bildirimler çalışmaz.
- Birden çok düğümle (kümeleme) bir mesajı alan düğüm bildirimlerini gönderir. Kimin "çevrimdışı" sayıldığı tüm küme genelinde
  belirlenir; yani herhangi bir düğüme bağlı kişi uyandırılmaz.

## Neler yok

- **Android için Firebase Cloud Messaging (FCM).** Uyandırmaları Google üzerinden geçirirdi. Yapılmadı, çünkü UnifiedPush yolu
  Google hizmetleri olmadan zaten çalışıyor. Gelecekte isteğe bağlı bir ek olarak eklenebilir.
- **Masaüstü anlık bildirimi.** Masaüstü uygulaması kendi bağlantısını açık tutar.
- **Web'de kapalıyken bildirimde mesaj metni.** Tarayıcı sağlayıcısına anahtarları vermeden mümkün değildir. Bildirim bilerek
  geneldir.

## Geliştiriciler için

Uç noktalar [REST API](/docs/api/rest/) başvurusunda `push` başlığı altında listelenir. Bir abonelik
`{ "provider": "webpush" | "unifiedpush", "endpoint": "https://…", "keys": { "p256dh": "…", "auth": "…" }, "notify_all_in_muted": false }`
biçimindedir, oturum başına bir tanedir; aynı oturumdan ikinci bir `POST` onu değiştirir. `keys`, `webpush` için zorunlu,
`unifiedpush` için isteğe bağlıdır (anahtarsız durumda sunucu düz JSON gövdeyi gönderir; bu yalnızca kendi çalıştırdığınız bir
dağıtıcıyla işe yarar). `GET /api/push/subscriptions`, `{ "subscribed", "provider", "notify_all_in_muted" }` döndürür ve adresi
asla geri yansıtmaz. Özellik kapalıyken üçü de `404 apiErrors.push_disabled` yanıtı verir.
