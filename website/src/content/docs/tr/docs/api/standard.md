---
title: API standardı
description: Eski istemcilerin sunucu büyürken çalışmaya devam etmesi ve tersi için her Cove istemcisinin ve sunucusunun uyduğu kurallar.
---

Bu sayfa, entegrasyon ya da kendi Cove istemcisini geliştirenler içindir. İstemciler (web, masaüstü, Android) ile sunucu arasındaki sözleşmeyi tanımlar. MUST, SHOULD ve MAY anahtar sözcükleri RFC 2119'daki anlamda kullanılmıştır. Uç nokta başına liste [REST API başvurusundadır](../rest/).

Amaç: sunucu özellik kazandığında eski bir istemci asla çökmesin ya da tüm erişimini kaybetmesin; yeni bir istemci eski bir sunucuya karşı zarif şekilde geriye düşsün.

## Sürümler

- `api_version`, iletişim sözleşmesini tanımlayan tek bir **tamsayıdır**. Yalnızca **uyumluluğu bozan bir değişiklikte** (bir alanın kaldırılması veya türünün değişmesi, bir değerin anlamının değişmesi, bir uç nokta ya da olayın kaldırılması) yükseltilir. Eklemeye dayalı değişiklikler onu asla yükseltmez. Geçerli değer `2`'dir (bkz. [Sürüm geçmişi](#sürüm-geçmişi)).
- Uygulama sürümü ayrı bir semantik sürümdür (örneğin `0.9.9`). Bir derlemeyi tanımlar. Bir özelliğin var olup olmadığına karar vermek için onu kullanmayın; [yetenekleri](#yetenekler) kullanın.

## Başlıklar (header)

| Başlık | Yön | Değer |
|---|---|---|
| `X-Cove-Client` | istemciden sunucuya, her istekte | `<platform>/<semver> (api <n>)`, örneğin `web/0.10.0 (api 2)`. Platformlar: `web`, `desktop`, `android` |
| `X-Cove-API-Version` | sunucudan istemciye, her yanıtta (hatalar ve 404 dahil) | tamsayı |
| `X-Cove-Server-Version` | sunucudan istemciye, her yanıtta | sunucu semver |
| `X-Cove-Client-Outdated` | sunucudan istemciye | arayan, `min_client_version` altındayken ve sunucu yalnızca uyarırken `1` |

- İstemciler `X-Cove-Client` göndermeli (MUST). Sunucu, eksik ya da bozuk olmasını tolere eder (eski istemciler, `curl`) ve bundan ötürü isteği başarısız kılmaz; [zorlayıcı bir alt sınır](#minimum-istemci-sürümü) hariç.
- Sunucunun istemcinkinden yüksek bir `api_version` değeri, istemcinin özellikleri kaçırıyor olabileceği anlamına gelir (yumuşak bir banner gösterin). Düşük olması, sunucunun özellikleri eksik olabileceği anlamına gelir (yeteneklere göre kapılayın).

## Sürüm uç noktası

`GET /api/version` herkese açıktır, asla minimum istemci kontrolüyle engellenmez ve özgün alanlarını korur.

```json
{
  "version": "0.9.9",
  "udp_port": 9090,
  "api_version": 2,
  "min_client_version": "0.10.0",
  "capabilities": ["invite_messages", "whisper", "webrtc_sfu"]
}
```

`min_client_version`, yönetici hiçbir şey belirlemediyse `""` olur. Alanlara yalnızca ekleme yapılır.

## Hata zarfı

Her 2xx olmayan JSON yanıtı şu şekildedir:

```json
{ "error": "<human message>", "code": "<stable_machine_code>", "details": {} }
```

- `error` insanlar içindir ve sürümler arasında değişebilir. İstemciler onu gösterebilir (MAY) ama ona göre dallanmamalıdır (MUST NOT).
- Kullanıcıya bakan işleyicilerde `error`, `apiErrors.<name>` biçiminde bir i18n anahtarıdır; ardından isteğe bağlı olarak `: detay` gelir (örneğin `apiErrors.file_too_large: 10`). İstemciler onu çevirir ve başka her metni olduğu gibi gösterir.
- `code` programlar içindir ve kararlıdır. Bilmediği bir kod gören istemci HTTP durumuna döner.
- `details` isteğe bağlıdır ve koda özeldir (örneğin `min_client_version`).
- Bir işleyici özel bir kod vermediğinde sunucu durumdan bir kod türetir.

| kod | Tipik durum | Anlamı |
|---|---|---|
| `client_outdated` | 426 | İstemci zorunlu alt sınırın altında. `details.min_client_version` ayarlıdır |
| `server_outdated` | herhangi biri | Sunucunun `api_version` değeri ihtiyacının altındayken **istemcinin** ürettiği |
| `feature_unsupported` | 400, 501 | Sunucuda isteğin gerektirdiği yetenek yok |
| `unauthorized` | 401 | Eksik veya geçersiz oturum |
| `forbidden` | 403 | Oturum açık ama izin yok |
| `not_found` | 404 | Kaynak yok (varlığın sızdırılmaması için de kullanılır) |
| `validation_failed` | 400, 422 | Bozuk girdi |
| `rate_limited` | 429 | Yavaşlayın |
| `conflict` | 409 | Durum çatışması (kopya, bayat) |
| `payload_too_large` | 413 | Gövde veya dosya bir sınırın üzerinde |
| `method_not_allowed` | 405 | Yanlış HTTP yöntemi |
| `service_unavailable` | 503 | Geçici olarak kapalı |
| `invite_not_allowed` | WebSocket | Bir `invite` mesajı, gönderenin davet edemeyeceği bir kanalı işaret ediyor |
| `sticker_invalid` | WebSocket | Bir `sticker` mesajı, eşleşmeyen bir paket, çıkartma veya dosya adlandırıyor ya da devre dışı bir paketi işaret ediyor |
| `pack_not_found` | 404 | Bir çıkartma paketi, çıkartma veya özel emoji yok ya da arayan tarafından görünmüyor |
| `pack_limit_reached` | 409 | Bir kullanıcının paket kotası (paketler, paket başına çıkartmalar, toplam boyut) doldu |
| `emoji_name_taken` | 409 | Başka bir özel emoji bu kısa kodu zaten kullanıyor |
| `pack_uploads_disabled` | 403 | Yönetici kullanıcı çıkartma yüklemelerini kapattı |
| `bots_disabled` | 403 | Yönetici Bot API'sini kapattı |
| `bot_limit_reached` | 409 | Hesap zaten yöneticinin izin verdiği en fazla bota sahip |
| `bot_install_required` | 400/403 | Bir bot sıradan bir üye gibi eklenemez; yetki alanlarıyla kurulmalıdır ([Botlar](../bots/)) |
| `bot_contact_required` | 403 | Bir bot yalnızca onu daha önce kullanmış kullanıcılara mesaj atabilir |
| `command_invalid` | 400 | Bir slash komutu tanımı ya da çağrımı tanımıyla uyuşmuyor |
| `webhook_url_invalid` | 400 | Bir bot webhook adresi kabul edilebilir bir HTTPS adresi değil |
| `interaction_expired` | 404 | Bir bot, bilinmeyen, süresi dolmuş ya da tükenmiş bir token ile bir etkileşimi yanıtladı |
| `pin_unsupported` | 409 | Sabitlenmiş mesajlar bir sunucuya özgüdür; bu yüzden başka bir sunucuyla paylaşılan sohbet bunları reddeder |
| `pin_limit_reached` | 409 | Sohbette zaten 50 sabitlenmiş mesaj var |
| `internal` | 5xx | Sunucu hatası. Ayrıntılar günlüğe yazılır, asla döndürülmez |

Yeni kodlar eklemeye dayalıdır. Bir kod asla başka bir anlam için yeniden kullanılmaz.

## Eklemeye dayalı değişiklikler ve ileriye dönük uyumluluk

- Yeni JSON alanları, uç noktalar, WebSocket olayları ve mesaj türleri **uyumluluğu bozmaz**.
- İstemciler bilinmeyen JSON alanlarını yok saymalı (MUST) ve eksik isteğe bağlı alanları ile bilinmeyen enum değerlerine katlanmalıdır (MUST).
- İstemciler bilinmeyen WebSocket olay türlerini yok saymalıdır (MUST) (çökme yok, bağlantı kopma yok).
- Bugüne kadarki mesaj türleri: `text`, `file`, `voice`, `video`, `invite`, `sticker` ([ayrıntılar](../packs/#sticker-mesajı)) ve `bot` (bir bottan gelen düğmeler, [ayrıntılar](../bots/#7-mesajlar-ve-düğmeler)). Özel emoji bir tür değildir: sıradan metin içinde `:ad:` olarak yol alır.
- **Bağlantı önizlemeleri**, `text` mesajlarında isteğe bağlı ve eklemeli bir `preview` alanıdır (base64); istemcinin gönderdiği WebSocket `message` yükünde ve sunucunun döndürdüğü her Message nesnesinde bulunur. Sunucu için opaktır (olduğu gibi saklanır ve döndürülür, en fazla 16 KiB, başka türlerde ve düzenlemelerde asla kabul edilmez): `nonce(12 bayt) || AES-256-GCM(sohbet anahtarı, nonce, UTF-8 JSON)`; JSON `{v:1, url, site?, title?, desc? (<=300 karakter), img?: {file_id, nonce, mime, w?, h?}}`. `img`, sohbet anahtarıyla şifrelenip `channel_id` ile `POST /api/files` üzerinden yüklenmiş bir JPEG'i (<= 320 px, <= 100 KB) gösterir. Önizlemeyi göndericinin istemcisi oluşturur (cihazda ya da varsayılan olarak kapalı olan ve `GET /api/server-info` içinde `link_preview` olarak bildirilen isteğe bağlı `POST /api/link-preview` ile); alıcılar çözer ve URL'yi asla getirmez. İstemci kartı yalnızca metnin ilk bağlantısı `url` ile aynıyken gösterir; bilinmeyen `v` ya da herhangi bir çözme/ayrıştırma hatası kart yok demektir. Eski istemciler alanı yok sayar. Bkz. [Bağlantı önizlemeleri](/tr/docs/security/link-previews/).
- **Anlık bildirimler** (varsayılan olarak kapalı), `GET /api/server-info` yanıtına eklemeli bir parça getirir: yalnızca yönetici anlık bildirimi açtığında bulunan `push` nesnesi `{vapid_public_key, unified_push}`. İstemciler `POST /api/push/subscriptions` ile kaydolur (`{provider: "webpush"|"unifiedpush", endpoint, keys?: {p256dh, auth}, notify_all_in_muted?}`, oturum başına bir tane, öncekinin yerini alır), aynı yolda `GET` ile okur ve `DELETE` ile kaldırır; anlık bildirim kapalıyken üçü de 404 `apiErrors.push_disabled` döndürür. Sunucu yalnızca çevrimdışı üyeleri, kullanıcı ve sohbet başına 10 sn'de en fazla bir kez, mesaj metni, gönderen ya da sohbet adı taşımayan şifreli (RFC 8291) bir gövdeyle `{type: "message", channel_id, message_id?, unread}` uyandırır; mesajı cihaz kendisi alır ve çözer. Adresler `https` ve genel olmalıdır (bağlantı kurulurken denetlenir), aksi halde istek 400 `apiErrors.push_invalid_endpoint` ile başarısız olur. Oturum bittiğinde ya da anlık bildirim servisi 404/410 döndürdüğünde abonelik silinir.
- İstemciler bilinmeyen bir mesaj türünü bir yer tutucu olarak göstermeli (MUST) ("Bu mesaj daha yeni bir Cove sürümü gerektiriyor") ve onu zaman çizelgesinde tutmalıdır.
- Sunucu, isteğe bağlı alanları eksik istekleri kabul eder, bilinmeyenleri yok sayar ve istemcilerden gelen bilinmeyen WebSocket olay türlerini bağlantıyı kapatmadan yok sayar.
- Bu kurallara uymayan bir değişiklik uyumluluğu bozandır: `api_version` değerini yükseltin ve [kullanımdan kaldırma ilkesini](#kullanımdan-kaldırma-ilkesi) izleyin.

## Yetenekler

Sunucu desteklediği isteğe bağlı özellikleri `capabilities: string[]` olarak, `/api/version` içinde ve WebSocket `hello` olayında listeler. Arayüzü sürüm karşılaştırmalarıyla değil `capabilities.includes("x")` ile kapılayın. Eksik bir `capabilities` alanını (eski sunucu) "isteğe bağlı özellik yok" olarak değerlendirin ve bilmediğiniz adları yok sayın.

| Yetenek | Anlamı |
|---|---|
| `invite_messages` | Sohbette davet kartları |
| `whisper` | Uçtan uca şifreli [Whisper](../../security/whisper/) sohbetleri |
| `webrtc_sfu` | WebRTC grup aramaları ve ekran paylaşımı (varsayılan ses modu) |
| `raw_udp_voice` | UDP aramaları (internetten kopuk ses modu; `webrtc_sfu` yerine raporlanır) |
| `emoji_packs` | Sunucunun sunduğu emoji stilleri ([Emoji ve çıkartmalar](../packs/)) |
| `custom_emoji` | Sıradan metinde `:ad:` olarak gönderilen özel emojiler |
| `stickers` | Çıkartma paketleri ve `sticker` mesaj türü |
| `animated_emoji` | Büyük animasyonlu tek emojili mesajların arkasındaki tablo |
| `bots` | Bot API'si: bot hesapları, slash komutları, etkileşimli mesajlar, bot ağ geçidi ([Botlar](../bots/)) |
| `raw_udp_media` | İnternetten kopuk aramalar, yalnızca yerel istemcilerin konuşabildiği şifreli UDP medya protokolünü kullanır (ses, video, ekran paylaşımı); web istemcileri arama düğmelerini devre dışı bırakır |

## Minimum istemci sürümü

`config.toml` dosyasının `[server]` bölümündeki iki anahtar bunu kontrol eder:

```toml
[server]
min_client_version = "0.9.0"
enforce_min_client = false   # default
```

- **Yumuşak** (`enforce_min_client = false`): sunucu asla reddetmez. `min_client_version` değerini duyurur ve bilinen, altında kalan bir istemci `X-Cove-Client-Outdated: 1` alır. İstemciler kapatılabilir bir banner gösterir ve kullanılabilir kalır.
- **Katı** (`enforce_min_client = true`): alt sınırın altındaki bir istemciden gelen ya da hiç `X-Cove-Client` başlığı taşımayan bir istek, `code: "client_outdated"` ve `details.min_client_version` ile **HTTP 426** alır. İstemciler sorunu açıklayan engelleyici bir ekran gösterir.
- Katı moddayken bile asla engellenmez: `GET /api/version`, `GET /api/server-info`, `/api/` dışındaki her şey (statik dosyalar), CORS ön uçuşları ve WebSocket yükseltmesi. `/api/login` dahil diğer API rotaları 426 döndürür, böylece oturum açma ekranı sorunu açıklayabilir.

Boş bir `min_client_version` kontrolü devre dışı bırakır.

## WebSocket el sıkışması

Her WebSocket bağlantısının ilk çerçevesi bir `hello` olayıdır:

```json
{ "type": "hello", "payload": { "version": "0.9.9", "api_version": 2, "min_client_version": "0.10.0", "capabilities": ["invite_messages", "whisper", "webrtc_sfu"] } }
```

`/api/version` ile aynı bloğu taşır, böylece bir istemci ek isteği atlayabilir. Öncesindeki istemciler onu yok sayar; yukarıdaki kurallar bunu gerektirir.

Tepkiler (reactions) bir mesajın yanında tutulan üst verilerdir (şifreli gövdenin içinde asla değil). Bir tepki, bir emoji anahtarıdır (unicode emoji ya da `:ad:` biçiminde özel emoji) ve bir kullanıcı kümesine aittir. İstemciler `{ "type": "reaction_add" | "reaction_remove", "payload": { "channel_id", "message_id", "emoji" } }` gönderir; yalnızca kanalın aktif üyeleri tepki verebilir, mesaj o kanalda bulunmalıdır; sistem hesabıyla ya da sizi engelleyen biriyle olan doğrudan sohbette hiçbir şey olmaz. Sunucunun denetlediği sınırlar: mesaj başına en fazla **20** farklı emoji ve kullanıcı başına mesaj başına en fazla **3** farklı emoji. Gerçekten olan bir değişiklik, tepki verenle birlikte kanalın tüm üyelerine ve tüm düğümlere `{ "type": "reaction_update", "payload": { "channel_id", "message_id", "emoji", "user_id", "added", "count" } }` olarak gönderilir (`count` = değişiklikten sonra o emojiyi kullanan kişi sayısı; 0 emojinin kalmadığı anlamına gelir). Bir ekleme tekrarı ya da olmayan bir tepkiyi kaldırma hiçbir şeyi değiştirmez ve olay göndermez; bu yüzden istemciler iyimser güncelleme yapmaz, olayı bekler. Reddedilen bir istek yalnızca isteyene `{ "type": "reaction_error", "payload": { "channel_id", "message_id", "emoji", "code" } }` ile yanıtlanır; `code`: `invalid_emoji`, `not_found`, `forbidden`, `reaction_limit`, `reaction_user_limit`, `reaction_unsupported`. `GET /api/channels/{id}/messages`, tepkisi olan her mesaja `reactions` ekler: `[{ "emoji", "count", "me", "user_ids" }]`; emojiler ilk kullanım sırasıyla gelir, `me` okuyan kullanıcı içindir, `user_ids` ilk 10 kişidir (`count` her zaman eksiksizdir). Düzenleme (`message_update`) `reactions` taşımaz; istemciler elindekini korur. Bir mesaj silinince tepkileri de silinir. **Federasyon:** tepkiler şimdilik bir sunucuya özeldir ve diğer sunuculara aktarılmaz; bu yüzden federe (paylaşılan) bir kanal, iki sunucunun birbirinden ayrışmaması için tepkileri `reaction_unsupported` ile reddeder.


Anketler `poll` türündeki mesajlardır. Soru ve seçenekler mesaj içeriğidir: istemci `{ "q": "soru", "o": ["seçenek 1", "seçenek 2"] }` gövdesini kanal anahtarıyla bir metin mesajı gibi şifreler, sunucu bunları hiç okumaz. Gönderen, şifreli metnin yanına sunucunun oyları doğrulamak için kullandığı açık ayarları ekler: `"poll": { "options": 2-10, "multiple": bool, "anonymous": bool, "closes_at": "RFC 3339, isteğe bağlı, gelecekte ve bir yıl içinde" }` (`options` gövdedeki seçenek sayısıdır). Geçersiz ayar `message_error` olayıyla `poll_invalid` koduyla, federe (paylaşılan) kanaldaki anket `poll_unsupported` ile reddedilir. Anketler düzenlenemez. Sunucu oyları üst veri olarak seçenek **sırasına** göre tutar (`{ seçenek_sırası -> kullanıcı kimlikleri }`), seçenek metnine göre asla. İstemciler `{ "type": "poll_vote", "payload": { "channel_id", "message_id", "option_indexes": [0, 2] } }` gönderir: kullanıcının önceki seçimini değiştiren yeni seçimin tamamı (boş liste oyu geri çeker; tek seçimli ankette en fazla bir sıra, sıralar var olmalı ve birbirinden farklı olmalıdır). Anketin sahibi ya da kanal yöneticisi/sahibi anketi `{ "type": "poll_close", "payload": { "channel_id", "message_id" } }` ile erken kapatır. Kapalı bir anket (erken ya da `closes_at` geçince) geri çekme dahil her oyu reddeder. Yalnızca aktif üyeler oy verebilir veya kapatabilir; sistem hesabıyla ya da sizi engelleyen biriyle olan doğrudan sohbette hiçbir şey olmaz; Kayıtlı Mesajlar çalışır. Gerçekten olan bir değişiklik, tüm düğümlerde kanalın bütün üyelerine `{ "type": "poll_update", "payload": { "channel_id", "message_id", "counts": [..], "total_voters", "closed" } }` olarak gönderilir; **anonim olmayan** ankette ayrıca `voter_id` ve `voter_options` (o kişinin yeni seçimi, geri çekildiyse boş) taşır. Oy verenin kendi bağlantıları (her düğümde) ek olarak `{ "type": "poll_me", "payload": { "channel_id", "message_id", "my_votes": [..] } }` alır; bir izleyicinin kendi oyları asla yayınlanmaz. Reddedilen istek yalnızca isteyene `{ "type": "poll_error", "payload": { "channel_id", "message_id", "code" } }` ile yanıtlanır; `code`: `poll_invalid`, `not_found`, `forbidden`, `poll_closed`, `poll_unsupported`. `GET /api/channels/{id}/messages` her anket mesajına `poll` (ayarlar) ve `poll_state` ekler: `{ "counts", "total_voters", "closed", "my_votes", "voters" }`; `voters` (seçenek başına ilk 100 kullanıcı) yalnızca anonim olmayan ankette bulunur. Anket mesajı silinince oyları da silinir. **Anonimlik:** anonim ankette hiçbir API yanıtı ya da olay, anketi oluşturan dahil kimseye oy verenlerin kimliğini içermez; istemciler yalnızca sayıları ve kendi oylarını alır. Sunucu kimin neye oy verdiğini yine de saklar (çift oyu önlemek ve oyu değiştirmek ya da geri çekmek için gerekir), bu yüzden **sunucu işletmecisi oyları veritabanında okuyabilir**; anonimlik kullanıcılara karşıdır, işletmeciye karşı değil.

**Sabitlenmiş mesajlar.** Sabitlemeler (pins) bir sohbetin mesajlarının yanında tutulan üst verilerdir (şifreli gövdenin içinde asla değil): mesaj kimlikleri, `pinned_by` ve `pinned_at`. WebSocket ile değil REST ile değiştirilir: `POST /api/channels/{id}/pins/{messageId}` sabitler, `DELETE` kaldırır (ikisi de idempotent: yanıt `{ "status", "changed", "pinned_by", "pinned_at" }`). Kim yapabilir: doğrudan mesajda ve Kayıtlı Mesajlar'da sohbetteki herkes; grup kanalında yöneticiler ve sahip (rol >= 10), sade üyeler ise yalnızca kanalın `members_can_pin` ayarı açıksa (yöneticiler `PATCH /api/channels/{id}` ve `{ "members_can_pin": true }` ile açar; varsayılan kapalı; `ChannelResponse` içinde, çağıranın yapabildiğini gösteren `can_pin` ile birlikte gelir). Diğer herkes 403 `forbidden` alır. Bir sohbette en fazla **50** sabitleme olur: 51.si 409 `pin_limit_reached` ile reddedilir. Başka bir sunucuyla paylaşılan sohbet 409 `pin_unsupported` ile reddeder (sabitlemeler aktarılmaz; istemciler eylemi orada gizler). `GET /api/channels/{id}/pins` `{ "items": [{ "message_id", "pinned_by", "pinned_at", "message" }] }` döndürür; en son sabitlenen önce gelir, mesaj geçmişteki gibidir (gövde hâlâ şifreli); çağıranın kendi geçmişinden temizlediği mesajların sabitlemeleri listelenmez. Gerçekten olan bir değişiklik, tüm üyelere ve tüm düğümlere `{ "type": "pins_update", "payload": { "channel_id", "message_id", "pinned", "pinned_by", "pinned_at", "actor_id" } }` olarak gönderilir (`actor_id` işlemi yapandır; kaldırmada `pinned_by` onu sabitleyendir). Sabitlemeyi ya da kaldırmayı tekrarlamak hiçbir şey göndermez. Bir mesaj silinince sabitlemesi de kalkar (istemciler `message_delete` ile düşürür); kendi geçmişinizi temizlemek başkaları için sabitlemeyi kaldırmaz. Grup ayarı değişikliği istemcilere `channel_update` içinde (`members_can_pin`) ulaşır. Sohbetteki "X bir mesaj sabitledi" satırı saklanan bir mesaj **değildir**: istemciler onu sabitleme listesinden (`pinned_by`, `pinned_at`) kendileri çizer; bu yüzden mesaj sabitlemeden çıkarılınca kaybolur.

Anmalar (mentions), şifreli gövdenin yanında duran üst verilerdir: sunucu metni okuyamaz, ancak yazarın istemcisi mesajın kimleri andığını ona bildirir, böylece onlara bildirim gönderebilir. Bir `message` ve bir `message_edit` olayı `mentions` (üye kullanıcı kimlikleri, en fazla **50**), `mention_everyone` ve `mention_here` taşıyabilir. Sunucu bunları doğrular ve bunlar yüzünden mesajı asla reddetmez: kanalın aktif üyesi olmayan kimlikler, göndericinin kendi kimliği ve tekrarlar atılır; gönderen kullanamıyorsa `mention_everyone` / `mention_here` temizlenir (en çok **10** üyeli bir sohbette, doğrudan mesajlar dahil, herkes kullanabilir; daha büyük bir sohbette yalnızca yöneticiler ve sahip). Yalnızca `text` ve `file` mesajları anmaları korur. Doğrulanmış `mentions`, `mention_everyone` ve `mention_here` (boşsa yazılmaz) `message` / `message_update` olaylarında ve `GET /api/channels/{id}/messages` yanıtında geri gelir. Kimin anıldığı bu yüzden gönderen ve alıcılar gibi sunucuya görünür; metin görünmez. `mentions` içindeki her üyenin, `mention_everyone` için her üyenin ve `mention_here` için mesaj geldiğinde çevrimiçi olan her üyenin (gönderen asla) üyelik kaydındaki `unread_mentions` sayacı bir artar. `GET /api/channels` öğeleri `unread_mentions` taşır (0 ise yazılmaz, sessize alınmış sohbette de), sayaçtaki her değişiklik, artış da azalış da, o kullanıcının soketlerine yükünde artık `unread_mentions` bulunan bir `channel_prefs` olayı gönderir. Sayaç, kanal için bir `read_receipt` ile (veya sohbet temizlenince) 0'a döner. Bir düzenleme mesajın anma üst verisini değiştirir ama sayacı asla artırmaz ve yeniden bildirim göndermez; yani anma ekleyen bir düzenleme sessizdir. `GET /api/channels/{id}/mentions?limit=N` (1-50) `{ "items": [mesaj kimlikleri] }` döndürür: kanalda çağıranı anan (`@everyone` / `@here` dahil, kendi mesajları hariç) en yeni N mesaj, en yeniden eskiye, kanalın son 5000 mesajı aranır. `unread_mentions` kadar istemek okunmamışları verir ve istemci onlara atlayabilir. Bildirim politikası istemciye aittir: ada göre anma sessiz sohbette bile bildirim getirmelidir, `@everyone` / `@here` ise kullanıcı açıkça istemedikçe sessize almayı dikkate alır. **Federasyon:** anmalar şimdilik bir sunucuya özeldir. Federasyon zarfı onları taşımaz; bu yüzden başka bir sunucuya aktarılan mesaj anmasız ulaşır, başka bir sunucudan gelen mesaj kimseyi anmaz; paylaşılan bir kanalın yerel üyeleri, yerel gönderenlerin yazdığı anmaları yine alır.

**Görüldü bilgisi ve yeni mesaj işareti.** Bu sunucudaki bir birebir sohbette ya da en fazla 20 etkin üyeli bir grupta (Saved Messages, daha büyük gruplar ve başka sunucularla paylaşılan sohbetlerde yoktur) bir üyenin `last_read_at` değerini ilerleten `read_receipt`, sunucunun diğer üyelerin soketlerine her düğümde `read_update` (`{channel_id, user_id, last_read_at}`) göndermesini sağlar. Okuyanın kendi soketleri, okuyanı engellemiş üyeler ve okundu bilgisini kapatmış üyeler hiçbir şey almaz. Olay geçicidir ve birleştirilir: kullanıcı ve kanal başına her 2 sn'de en fazla bir tane, en son okuma geçerlidir (art arda gelenlerde ilki hemen, aralık bitince bir tane daha gider). Yüklemede `GET /api/channels/{id}/members`, böyle bir sohbetteki diğer her üyeye `last_read_at` ekler (arayana, okundu bilgisini kapatmış ya da arayanı engellemiş üyelere ve arayan kendi bilgisini kapattıysa herkese eklenmez); bir üyenin `last_read_at` değeri mesajın `sent_at` değerine eşit ya da sonrasındaysa mesaj o üye tarafından *görülmüştür*. `send_read_receipts` hesap ayarı (varsayılan true; `/api/me` ve `PATCH /api/users/me`) WhatsApp gibi iki yönlüdür: kapalıysa sunucu okumalarınızın hiçbirini paylaşmaz ve size başkalarınınkini göstermez. `GET /api/channels` ve diğer kanal yanıtları arayanın kendi `last_read_at` değerini taşır; istemciler sohbet açıldığında bu okuma işaretini dondurur ve ilk okunmamış mesajın üstüne "N yeni mesaj" ayırıcısını koyar. Bilgi bu sunucuya yereldir; federe kanallarda diğer sunuculara gönderilmez.

Sunucu bir sohbet mesajını reddettiğinde gönderene bir `message_error` olayı ile söyler (`channel_id`, `code`, `error`); eski istemciler bunu yok sayar. Bir `invite` mesajı, gönderenin aktif bir üyesi olduğu bir grup kanalı için bir `code` taşımalıdır ve bir davet bağlantısı yalnızca bir yönetici ya da sahip tarafından paylaşılabilir. Bozuk veya bilinmeyen bir davet `validation_failed`, gönderenin davet edemeyeceği bir kanal `invite_not_allowed` olur ve hiçbir şey saklanmaz.

## Sayfalama

Sınırsız büyüyebilen her liste bir zarf döndürür:

```json
{ "items": [], "next_cursor": "<opaque>" }
```

`next_cursor` son sayfada yoktur ya da boştur.

- Sorgu parametreleri: `limit` (varsayılan 50, en fazla 100) ve `cursor` (önceki sayfanın `next_cursor` değeri). 1 ile 100 dışında bir `limit` ya da sunucunun vermediği bir `cursor` (anlamsız veri, kurcalanmış ya da başka bir uç noktadan alınmış), `400` ve `validation_failed` kodu alır.
- Cursor'u opak değer olarak ele alın: asla bir tane üretmeyin ya da ayrıştırmayın ve `next_cursor` boşaldığında durun.
- Sıralama her uç noktanın sözleşmesinin parçasıdır. Mesajlar **yeniden eskiye** doğrudur: ilk sayfa en son mesajları tutar ve cursor daha eskilere gider.
- Sayfalanmış uç noktalar: mesajlar, kendi kanallarınız, kanal keşfi, kanal üyeleri, kullanıcı araması (toplamda en fazla 50 sonuç), ilişkiler, gelen arkadaşlık istekleri, yönetici davetleri ve yönetici denetim izi.
- Tasarım gereği sınırlı olanlar ve hâlâ düz diziler: kendi cihazlarınız (`GET /api/sessions`) ve sunucu yöneticisi listesi.

## Kullanımdan kaldırma ilkesi

Bir alan, uç nokta, olay ya da kod önce **kullanımdan kaldırılmış** olarak işaretlenir (Swagger'da, sürüm notlarında ve standartta) ve kaldırılmadan önce **en az 3 küçük sürüm** boyunca çalışmaya devam eder. Kaldırma uyumluluğu bozan bir değişikliktir: `api_version` yükselir ve eski istemciler bozulacaksa `min_client_version` aynı sürüm notlarında yükseltilir.

## Sürüm geçmişi

### api_version 2 (uygulama 0.10.0)

Uyumluluğu bozan bir sürüm; uygulama beta aşamasındaydı ve hiçbir uyumluluk köprüsü korunmadı.

- Sınırsız her liste [sayfalanmış zarfı](#sayfalama) kullanır: mesajlar, kendi kanallarınız, keşif, üyeler, kullanıcı araması, ilişkiler, gelen istekler, yönetici davetleri (eskiden `{ "invites": [] }`) ve yönetici denetim izi (eskiden `{ "entries": [] }`, 200 kayıtta kesiliyordu; artık tamamen sayfalanabilir).
- Mesajlar: `limit` 1 ile 100 arasındadır (varsayılan 50) ve `before` parametresi opak `cursor` ile değiştirilmiştir.
- `DELETE /api/users/me` gövdede mevcut parolayı gerektirir (olmadan `400`, yanlışsa `403`, tekrarlanan başarısızlıklardan sonra `429`).

Geçiş: `items` okuyun, `next_cursor` izleyin, hesap silerken parolayı gönderin ve `X-Cove-Client` içinde `(api 2)` gönderin. Bu sürümü çıkardığınızda, eski istemcilere güncellenmeleri söylensin diye `config.toml` içinde `min_client_version = "0.10.0"` ayarlayın.

## Katkıcılar için yapılacaklar listesi

Bir uç nokta, olay ya da mesaj türü eklerken:

1. Eklemeye dayalı tutun: yeni alanlar isteğe bağlı, yeni olaylar ve türler eski istemciler tarafından yok sayılabilir. Aksi hâlde uyumluluğu bozan bir değişikliktir.
2. Her gerçekçi başarısızlık için bir kayıt kodu kullanın.
3. `**Access:**` satırıyla birlikte Swagger bloğunu yazın ve `make swagger` çalıştırın.
4. Yeni bir isteğe bağlı özellik için bir yetenek adı ekleyin, duyurun ve arayüzü ona göre kapılayın.
5. Yeni bir mesaj türü için web ve Android'in eski derlemelerde yer tutucuyu gösterdiğini kontrol edin.
6. Doğruluk için yeni bir WebSocket olayına güvenmeyin; eski istemciler onu yok sayar.
7. `backend/tests/` içine bir arka plan testi ve tüm ayrıştırma mantığı için istemci testleri ekleyin.
8. `api_version` değerini yalnızca uyumluluğu bozan bir değişiklik için yükseltin ve standardı güncelleyin.
9. Yeni bir liste uç noktası, yapısı gereği sınırlı değilse yukarıdaki sayfalanmış zarfı kullanmalıdır (adlandırılmış yanıt türü, `limit` ve `cursor` parametreleri, bozuk girdide `400 validation_failed`).

Zorunlu metin deponun `docs/api-standard.md` dosyasında yaşar; referans kod ise `backend/internal/apistd` ve `backend/internal/middleware/clientversion.go` içindedir.
