---
title: Emoji, çıkartmalar ve paketler
description: Emoji stilleri, özel emojiler, animasyonlu emojiler ve çıkartma paketleri. Sunucunun sundukları, nasıl önbellekleneceği ve zorunlu kıldığı kurallar.
---

Emoji stilleri, özel emojiler, animasyonlu emojiler ve çıkartmaların sunucu tarafı. Buradaki her şey [API standardına](../standard/) göre **eklemeye dayalıdır** (`api_version` değişmez) ve yetenekler üzerinden duyurulur, böylece eski istemciler yok sayar ve yeni istemciler bir sunucuda olup olmadığını anlayabilir.

Swagger (`backend/docs/`) alan alan başvurudur; bu sayfa, bir istemci geliştiricinin gereksinim duyduğu rehberdir: ne var, nasıl önbelleklenir ve sunucu hangi kuralları zorunlu kılar.

## Yetenekler

`GET /api/version` ve WebSocket `hello` listesi:

| Yetenek | Anlamı |
|---|---|
| `emoji_packs` | `GET /api/emoji/styles`, emoji stillerini sunar (sprite sayfaları). |
| `custom_emoji` | `GET /api/emoji/custom`, sunucunun özel emojilerini sunar; `:ad:` kısa kodları metin içinde çalışır. |
| `stickers` | `/api/packs` altındaki çıkartma paketleri ve `sticker` mesaj türü. |
| `animated_emoji` | `GET /api/emoji/animated`, animasyonlu emoji tablosunu sunar. |

## Bir istemcinin oturum açmadan önceye ihtiyacı olan

`GET /api/server-info` (herkese açık), giriş ekranı ve ilk başlatmanın bir stil seçebilmesi için üç alan kazandı:

```json
{ "emoji_styles": ["native", "noto", "twemoji"], "default_emoji_style": "noto", "user_stickers_enabled": true }
```

`emoji_styles`, kullanıcıların seçebileceği stil kimlikleridir; `default_emoji_style`, başlanacak olandır (her zaman içlerinden biridir). `native`, cihazın kendi emoji yazı tipidir ve varlığı yoktur. Aşağıdaki her şey, diğer tüm uç noktalar gibi oturum açmış bir oturum gerektirir (çerez ya da masaüstü ve Android'de Bearer token).

## Emoji stilleri

Yerleşik stiller: **`noto`** (varsayılan), **`twemoji`**, **`blobmoji`**, **`fluent`** (Fluent Emoji Flat), **`fxemoji`**; ayrıca yalnızca istemcide olan **`native`**. Bunlar `make emoji/build` ile üretilir, sunucu ikili dosyasına gömülür ve çalışma zamanında internet erişimi gerektirmez, böylece internetten kopuk sunucular da çalışır. Yönetici hangilerinin sunulacağını ve varsayılanı seçer (`config.toml` içinde `emoji.enabled_styles`, `emoji.default_style` ya da yönetici paneli; canlı uygulanır).

`GET /api/emoji/styles`, etkin stilleri varlık adresleriyle döndürür:

```json
{
  "default_style": "noto",
  "enabled_styles": ["native", "noto", "twemoji"],
  "styles": [{
    "id": "noto", "name": "Noto Color Emoji", "license": "Apache-2.0", "version": "3fa9c1d2e4b7",
    "cell_size": 64, "width": 4096, "height": 3776, "count": 3750,
    "sheet_url": "/api/emoji/styles/noto/3fa9c1d2e4b7/sheet.webp",
    "index_url": "/api/emoji/styles/noto/3fa9c1d2e4b7/index.json",
    "sheet_bytes": 4552000, "index_bytes": 90000, "default": true
  }]
}
```

* **Sprite sayfası** (`sheet.webp`): tek bir WebP görüntü, `cell_size` px (64) kare hücrelerden oluşan bir ızgara, `width / cell_size` sütun.
* **Dizin** (`index.json`): `{"size": 64, "width": 4096, "height": 3776, "emoji": {"1f600": [x, y], ...}}`. Anahtar, emojinin kod noktalarıdır: küçük harf onaltılık, `-` ile birleştirilmiş, **her FE0F (variation selector-16) çıkarılmış**; değer ise hücresinin sol üst pikselidir (hücre `size` x `size`). İşlenmiş bir emojiden anahtarı üretmek için U+FE0F'ü atın, kalanı onaltılık kodlayın ve `-` ile birleştirin (`❤️` → `2764`, `👍🏽` → `1f44d-1f3fd`, `🇩🇪` → `1f1e9-1f1ea`).
* **Kapsam**: Noto ve Twemoji yaklaşık 3.750 ila 4.000 diziyi (cilt tonları, bayraklar, ZWJ aileleri) kapsar; Blobmoji yaklaşık 2.700; Fluent Flat yaklaşık 1.600 (yalnızca varsayılan cilt tonu); FxEmojis yaklaşık 1.000 (yalnızca tek kod noktaları). **Dizinde olmayan bir dizi cihaz yazı tipiyle çizilir** (istemci, özgün karakteri her zaman alt metin olarak tutar).
* **Önbellekleme**: her iki adres de içerik hash'i olan `version` içerir, böylece değişmezdirler: `Cache-Control: private, max-age=31536000,
  immutable` artı bir `ETag` (koşullu istekler 304 yanıtlar). Görselleri değişen yeni bir sunucu sürümü version değerini, dolayısıyla adresi değiştirir. Yöneticinin devre dışı bıraktığı bir stil ya da bayat bir sürüm `404` olur.
* **İstemci boyutu ilkesi**: uygulamaya en fazla varsayılan stili gömün ve diğerlerini isteğe bağlı olarak bu adreslerden indirin, sonra önbellekleyin (web'de IndexedDB, Android'de uygulama dosyaları). `sheet_bytes`, indirme boyutunu göstermenizi sağlar.
* Liste uç noktasının da bir `ETag`'i vardır (`Cache-Control: private, no-cache`), böylece her başlangıçta yenilemek tek bir ucuz koşullu istektir.

### Gerçek boyutlar

| Stil | Emoji | Sayfa |
|---|---|---|
| `noto` Noto Color Emoji (Apache-2.0) | 3.750 | 4,34 MB (dizin 108 KB) |
| `twemoji` Twemoji, jdecked fork (CC BY 4.0) | 4.009 | 4,57 MB (dizin 115 KB) |
| `blobmoji` Blobmoji (Apache-2.0) | 2.687 | 1,98 MB (dizin 69 KB) |
| `fluent` Fluent Emoji Flat (MIT) | 1.595 | 1,18 MB (dizin 32 KB) |
| `fxemoji` FxEmojis (CC BY 4.0) | 986 | 0,72 MB (dizin 18 KB) |

Beş sayfa birlikte 12,8 MB. Cove Basics 0,66 MB (48 çıkartma, en büyüğü 24 KB) ve Cove Moves 7,5 MB (72 animasyon, hiçbiri 150 KB'yi aşmıyor); `assets/` klasörünün tamamı 21,4 MB, bu da sunucu ikili dosyasını yaklaşık 22 MB büyütür (Windows amd64, stripped: 31,5 MB → 54,6 MB). Tüm varlıklar depoya işlenmiştir, böylece `go build` ve `make test` ağ gerektirmez. Satır sonları asla dönüştürülmez (`.gitattributes`), çünkü içerik hash'i her varlık adresinin parçasıdır.

## Animasyonlu emoji (büyük tek emoji)

`GET /api/emoji/animated`, istemcinin **tam olarak bir emoji** içeren bir mesajı büyük bir animasyon olarak göstermesi için kullandığı tabloyu döndürür (web, masaüstü ve Android aynı kuralı izler):

```json
{ "version": "9a8b7c6d5e4f", "items": [
  { "sequence": "1f680", "id": "rocket", "url": "/api/emoji/animated/9a8b7c6d5e4f/rocket.webp" } ] }
```

`sequence`, stil dizinleriyle aynı anahtar kuralını kullanır (küçük harf onaltılık kod noktaları, `-` ile birleştirilmiş, FE0F çıkarılmış). Görseller 256 px animasyonlu WebP'dir ("Cove Moves" animasyonları, CC BY 4.0), sayfalar gibi değişmez ve sürümlüdür. Mesaj kabloda düz Unicode olarak kalır; yeni bir mesaj türü yoktur. Burada kaydı olmayan tek bir emoji ya da iki ila üç emoji, etkin stilin büyük statik bir görseli olarak gösterilir; dört ya da daha fazlası sıradan metindir.

## Özel emojiler

Yönetici emojileri yükler (`POST /api/admin/emoji`); kullanıcılar bunları **sıradan metin içinde `:ad:` olarak** gönderir (mesaj türü yok). `GET /api/emoji/custom` seti döndürür:

```json
{ "version": "v3", "items": [
  { "name": "party_parrot", "url": "/api/packs/custom-emoji/items/3f2a…/file", "file_id": "…", "animated": true,
    "width": 128, "height": 128 } ] }
```

* **Kısa kod kuralı**: `[a-z0-9_]{2,32}`, küçük harf, sunucuda özgün. Yükleme formu `:Ad:` kabul eder ve normalleştirir. Metni `:([a-z0-9_]{2,32}):` ile token'lara ayırın; listede olmayan bir ad yazıldığı gibi gösterilir.
* **Görüntüler**: PNG, WebP veya GIF; en fazla 128x128 ve 256 KB'e normalleştirilir (bkz. [yüklemeler](#yüklemeler)). Değişmez adresler.
* Set her değiştiğinde `version` değişir ve yanıt bir `ETag` taşır; başlangıçta ve bir mesaj bilinmeyen bir `:ad:` kullandığında yenileyin.

## Çıkartma paketleri

Bir paketin `id`, `kind` (`sticker`), `scope`, `name`, `version`, lisans/atıf, `enabled`, `default`, `order` alanları vardır.

| Kapsam | Nerede yaşar | Kim görür |
|---|---|---|
| `builtin` | ikili dosyaya gömülü (kimlikler `cove-basics`, `cove-moves`) | etkin olduğu sürece herkes |
| `server` | veritabanı, yöneticiler tarafından yönetilir | etkin olduğu sürece herkes |
| `user` | veritabanı, tek bir kullanıcıya ait | sahibi ve eklemiş olan kullanıcılar |

**Cove Basics**: 48 statik çıkartma (Fluent Emoji 3D, MIT), 512 px WebP. **Cove Moves**: 72 animasyonlu çıkartma (Noto Emoji animasyonları, CC BY 4.0), 256 px animasyonlu WebP. Yönetici paketleri etkinleştirebilir, devre dışı bırakabilir, yeniden sıralayabilir, varsayılanı ayarlayabilir ve kendi sunucu paketlerini ekleyebilir.

### Uç noktalar (hepsi kimlik doğrulamalı; `protect`)

| Yöntem ve yol | Amaç |
|---|---|
| `GET /api/packs` | Çağıranın seçicisi: etkin yerleşik ve sunucu paketleri artı sahip olunan ya da eklenmiş kullanıcı paketleri, önce varsayılan paket. Öğe içermez (`item_count`, `cover_url` kullanın). `quota` içerir. |
| `GET /api/packs/{id}` | `items` ile tek bir paket. Yerleşik, sunucu (etkinken) ya da herhangi bir kullanıcı paketi (tahmin edilemeyen kimlik paylaşım bağlantısıdır). |
| `PUT /api/packs/{id}/install` | Bir kullanıcı paketini çağıranın seçicisine ekler (paylaşım kartında "Ekle"). İdempotent. Yerleşik ve sunucu paketleri için 400. |
| `DELETE /api/packs/{id}/install` | Tekrar çıkarır. Kendi paketiniz için 400 (onun yerine silin). |
| `POST /api/packs` | Bir kullanıcı paketi oluşturur `{name, description?}`. |
| `PATCH /api/packs/{id}` | Yeniden adlandırır (sahip). |
| `DELETE /api/packs/{id}` | Tüm çıkartmalarıyla ve saklanan görüntüleriyle siler (sahip). |
| `POST /api/packs/{id}/items` | Bir çıkartma yükler (multipart `file`, isteğe bağlı `emoji`). Sahip. |
| `DELETE /api/packs/{id}/items/{item}` | Bir çıkartmayı kaldırır (sahip). |
| `PUT /api/packs/{id}/order` | `{item_ids: [...]}` her kimlik tam olarak bir kez (sahip). |
| `GET /api/packs/{id}/items/{item}/file` | Saklanan bir çıkartma ya da özel emoji görüntüsü (değişmez, `ETag`). |
| `GET /api/stickers/builtin/{pack}/{version}/{file}` | Yerleşik bir çıkartma (`<id>.webp`), değişmez. |
| `GET /api/packs/attribution` | Dağıtılan her görsel set için atıflar (Hakkında sayfası için). |

Öğe DTO'su: `{id, name?, emoji?, animated, url, file_id?, width?, height?, bytes, order}`. `url` değerini olduğu gibi kullanın (API tabanına göre görecelidir). `file_id`, bir sunucu ya da kullanıcı çıkartmasının saklanan görüntüsüdür ve bir çıkartma mesajının taşıdığı şeydir; yerleşik çıkartmalarda yoktur. Bir `PackResponse` ayrıca `installed`, `editable`, `owner_id`/`owner_name` (kullanıcı paketleri) ve `version` taşır (saklanan paketler için `v<n>`, yerleşik olanlar için bir içerik hash'i; içerik her değiştiğinde değişir).

Yönetici yönetimi (`protectAdmin`; sahip yönetici sayılır):

| Yöntem ve yol | Amaç |
|---|---|
| `GET /api/admin/packs` | Yönetim ve moderasyon için sunucudaki her paket (yerleşik, sunucu, tüm kullanıcı paketleri). |
| `POST /api/admin/packs` | Bir sunucu paketi oluşturur. |
| `PATCH /api/admin/packs/{id}` | Sunucu paketleri: `name`, `description`, `enabled`, `default`, `order`. Yerleşik paketler: `enabled`, `default`, `order`. Kullanıcı paketleri: yalnızca `name`, `description`. Aynı anda yalnızca bir paket varsaylandır. |
| `DELETE /api/admin/packs/{id}` | Herhangi bir sunucu ya da kullanıcı paketini kaldırır (sahibiyle birlikte `pack.delete` olarak denetlenir). Yerleşik paketler onun yerine devre dışı bırakılır. |
| `POST /api/admin/packs/{id}/items`, `DELETE …/items/{item}`, `PUT …/order` | Kullanıcı rotalarıyla aynı, herhangi bir saklanan paket üzerinde ve kullanıcı kotaları olmadan. |
| `POST /api/admin/emoji` | Özel bir emoji ekler (multipart `name`, `file`). |
| `DELETE /api/admin/emoji/{name}` | Birini kaldırır. |

Her yönetici paket değişikliği denetim günlüğüne yazılır (`pack.create`, `pack.update`, `pack.delete`, `pack.item.add`,
`pack.item.delete`, `pack.reorder`, `emoji.add`, `emoji.delete`).

## Yüklemeler

Yükleme, `file` bölümü olan bir multipart istektir. Kurallar, sırayla:

1. En fazla 4 MB okunur (üstünde `413 payload_too_large`).
2. Tür **magic bytes** ile belirlenir: çıkartmalar için PNG, JPEG, GIF veya WebP; özel emoji için PNG, GIF veya WebP.
   **SVG ve diğer her şey reddedilir** (`400 image_invalid`), dosya adı ya da iddia edilen içerik türü ne derse desin.
3. 4096 px üzerindeki bir kaynak kenarı, herhangi bir kod çözmeden önce reddedilir (sıkıştırma bombası koruması).
4. **Normalleştirme.** `ffmpeg` mevcutsa (`server.ffmpeg_path`) görüntü, sınırdan büyük olmayan bir WebP olarak yeniden kodlanır (çıkartmalar için 512x512, özel emoji için 128x128); bu aynı zamanda üst veriyi de soyar; animasyonlar animasyonlu kalır (en fazla 10 sn). ffmpeg yoksa ya da ffmpeg dosyayı okuyamıyorsa (örneğin animasyonlu bir WebP), **katı yedek** özgün baytları yalnızca zaten sınırlara uyuyorsa saklar; aksi hâlde `400 image_invalid` (çok fazla piksel) ya da `413` (çok fazla bayt). Sonuç sınırları: çıkartmalar 512 KB, özel emoji 256 KB.
5. Aynı anda en fazla dört görüntü normalleştirilir; meşgul bir sunucu `503 service_unavailable` yanıt verir.

### Sınırlar ve yönetici anahtarı (yalnızca kullanıcı paketleri)

| Ayar (`config.toml`, yönetici paneli) | Varsayılan | Anlamı |
|---|---|---|
| `packs.user_uploads_enabled` | `true` | Kapalıyken: kullanıcılar paket oluşturamaz ve yükleyemez (`403 pack_uploads_disabled`). Mevcut paketler çalışmaya devam eder ve silinebilir. |
| `packs.max_packs_per_user` | 10 | Ötesinde `409 pack_limit_reached`. |
| `packs.max_stickers_per_pack` | 60 | `409 pack_limit_reached`. |
| `packs.max_user_storage_mb` | 20 | Bir kullanıcının tüm çıkartmalarının toplam boyutu; `409 pack_limit_reached`. |

`GET /api/packs`, çağıranın `quota` değerini döndürür (sınırlar, mevcut kullanım ve görüntü başına sınırlar). Sunucu paketleri ve özel emojiler bu kotalara tabi değildir. Bir paketi ya da çıkartmayı silmek saklanan görüntüyü siler; bir hesabı silmek paketlerini ve görüntülerini siler.

### Gizlilik ödünleşimi

Çıkartma ve özel emoji görüntüleri **şifrelenmez ve bir kanala bağlı değildir**. Avatarlar gibi, kanalsız dosyalardır ve tahmin edilemeyen kimlikleri bilen, oturum açmış herhangi bir kullanıcı okuyabilir (`GET /api/files/{id}` ve öğe dosya rotası). Saklanan tek bir görüntünün, kanal başına yeniden şifrelenmeden her konuşmada gösterilmesini sağlayan şey budur. Bir çıkartmaya atıfta bulunan *mesaj* her mesaj gibi şifrelenir; yalnızca görüntünün kendisi paylaşımdır. Bir çıkartmanın içine özel bir şey koymayın.

## `sticker` mesajı

Yeni mesaj `type`: `sticker` (`models.MessageTypeSticker`; [API standardında](../standard/) 5. bölümde listelenir). Gövde her mesaj gibi şifrelenir ve JSON'a çözülür:

```json
{ "pack_id": "cove-basics", "sticker_id": "rocket", "file_id": "" }
```

Sunucu onun şifresini çözer (sunucuya güvenen model) ve şu koşullar sağlanmadıkça mesajı bir `message_error` olayıyla, `sticker_invalid` koduyla reddeder:

* `pack_id` ve `sticker_id` mevcut (her biri en fazla 128 karakter) ve `compression` `none`;
* **yerleşik paket**: etkindir, `sticker_id` değerini içerir ve `file_id` boştur ya da `sticker_id` değerine eşittir;
* **sunucu ya da kullanıcı paketi**: vardır, bir çıkartma paketidir (sunucu paketi etkin olmalı), `sticker_id` değerini içerir ve `file_id`, o çıkartmanın saklanan görüntüsüdür (öğe DTO'sundan `file_id`).

Var olan herhangi bir kullanıcı paketi, kimliğine sahip her üye tarafından kullanılabilir: kimlik, bir dosya kimliği kadar tahmin edilemezdir ve bu, paketi önce kurmadan alınan bir çıkartmayı **iletmenin** çalışmasını sağlar. Çıkartma mesajları düzenlenemez. Her mesaj için olduğu gibi gönderen, kanalın aktif bir üyesi olmalıdır. `pack_id`/`sticker_id` ile çizin: yerleşik →
`/api/stickers/builtin/{pack}/{version}/{id}.webp` (sürüm, paket ayrıntısından), saklanan → öğe `url`. Türü bilmeyen bir istemci, bilinmeyen mesaj türleri için genel yer tutucuyu gösterir.

## Hata kodları

`internal/apistd` içine eklendi (kararlı; mesaj metni insanlar içindir):

| Kod | Durum | Ne zaman |
|---|---|---|
| `pack_not_found` | 404 | Paket, öğe ya da özel emoji yok ya da görünmüyor. |
| `pack_limit_reached` | 409 | Kullanıcı başına paket, paket başına çıkartma ya da toplam depolama kotası doldu. |
| `emoji_name_taken` | 409 | Başka bir özel emoji kısa kodu kullanıyor. |
| `pack_uploads_disabled` | 403 | Yönetici kullanıcı yüklemelerini kapattı. |
| `image_invalid` | 400 | PNG/JPEG/GIF/WebP değil ya da çok fazla piksel. |
| `sticker_invalid` | (WebSocket `message_error`) | Bir çıkartma mesajı paketiyle uyuşmuyor. |

Artı genel olanlar: `unauthorized` (401), `forbidden` (403, örneğin başkasının paketini düzenlemek),
`validation_failed` (400), `payload_too_large` (413), `rate_limited` (429) ve `service_unavailable` (503).

## Varlıkları üretmek

`make emoji/build`, `backend/internal/packs/assets/` dizinini (sprite sayfaları, dizinler, çıkartma WebP dosyaları, lisans metinleri,
`ATTRIBUTION.md`, `manifest.json`) `scripts/emoji/build.mjs` ile yeniden üretir. Git, ağ erişimi (üst depolar
`scripts/emoji/.cache/` içine sparse-clone edilir), Node 20+ ve `scripts/emoji/` içinde `pnpm install` gerektirir (`sharp` kütüphanesi
libwebp ve librsvg'yi paketler, böylece ffmpeg, cwebp veya ImageMagick gerekmez). Üst kaynaklar: `googlefonts/noto-emoji`,
`jdecked/twemoji`, `C1710/blobmoji`, `microsoft/fluentui-emoji`, `mozilla/fxemoji` ve `fonts.gstatic.com` içindeki Noto
animasyonlu emojileri. OpenMoji dahil değildir.
