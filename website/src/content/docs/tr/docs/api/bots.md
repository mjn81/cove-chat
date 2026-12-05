---
title: Botlar
description: Bir Cove sunucusu için bot geliştirin. Hesaplar ve token'lar, bot kurulumu, ağ geçidi ve webhook'lar, slash komutları, düğmeler ve eylem menüsü ve şifrelemenin botlar için nasıl çalıştığı.
sidebar:
  order: 1
---

Bir Cove sunucusu için bot geliştirmenin yolu: hesaplar ve token'lar, kanallara bot kurmak, olayları almak (ağ geçidi veya webhook), slash komutları, düğmeler ve klavyenin yerini alan eylem menüsü ve sunucunun şifreleme ve gizlilik hakkında neleri garanti ettiği. API'nin geri kalanının kablo kuralları (hata zarfı, sayfalama, yetenekler) [API standardındadır](../standard/); alan alan başvuru ise [REST API başvurusudur](../rest/) (yönetim için `bots` etiketi, bir botun çağırdıkları için `bot-api`).

Buradaki her şey **eklemeye dayalıdır** (`api_version` değişmez) ve **`bots`** yeteneği olarak duyurulur.

## 1. Kavramlar

| Terim | Anlamı |
|---|---|
| **Bot** | Türü `bot` olan bir hesap. Bir kullanıcı adı, bir sahibi ve bir token'ı vardır, parolası yoktur ve asla web istemcisinde oturum açmaz. Mesajları bir **BOT** rozeti taşır. |
| **Token** | `<bot_id>.<secret>`. Bot oluşturulduğunda ya da token yenilendiğinde **bir kez** gösterilir; yalnızca hash'i saklanır. `Authorization: Bot <token>` olarak gönderilir. |
| **Kurulum** | Bir kanal yöneticisi bir botu bir grup kanalına kurar ve ona **yetki alanları** tanır. Bot sıradan bir üye olur (asla yönetici olmaz). |
| **Yetki alanı** | `messages.send` (varsayılan), `messages.read`, `members.read`. Botun o kanalda ne okuyabileceği ya da ne yapabileceği. |
| **Ağ geçidi** | Bağlı bir bota olayları ileten bir WebSocket (`/gateway/bot`). |
| **Webhook** | Botun açık bir ağ geçidi bağlantısı yokken sunucunun olayları POST ettiği bir HTTPS uç noktası. |
| **Etkileşim** | Bir bota yöneltilen kullanıcı eylemi: bir slash komutu, bir düğme basımı, bir eylem menüsü anahtarı. Bot, tek kullanımlık bir token ile yanıt verir. |

Erişim katmanları (arka plan kurallarındaki RBAC tablosuna bakın): `Authorization: Bot` kendi katmanıdır. Bir bot token'ı **yalnızca** 6. bölümde listelenen rotalarda kabul edilir; başka her yerde reddedilir (401) ve o rotalarda bir kişinin oturumu reddedilir.

## 2. Bot edinmek

Kimin bot oluşturabileceği bir yönetici ayarıdır, **`bots.creation`**: `admins` (varsayılan; sunucu yöneticileri ve sahip), `users` (oturum açmış her hesap) veya `disabled`. `bots.enabled` tüm API'yi kapatır; `bots.max_per_user` (varsayılan 5) hesap başına bot sayısını sınırlar; `bots.rate_limit_rps` (varsayılan 25) token başına istek hızıdır; `bots.webhook_allow_private` (yalnızca sahip, varsayılan kapalı) webhook'ların özel adresleri hedeflemesine izin verir.

```http
POST /api/bots            (signed in)
{ "username": "pingbot", "description": "Replies to /ping", "public": false, "webhook_url": "" }

201 { "bot": { "id": "…", "username": "pingbot", … }, "token": "<id>.<secret>", "webhook_secret": "" }
```

- Adlar `a-z 0-9 _ . -` karakterlerinden 2-32 uzunluğunda olur (yalnızca küçük harf, böylece bir bot bir kişiyi taklit edemez) ve hiçbir hesap tarafından alınmamış olmalıdır.
- Token'ı mı kaybettiniz? Yenileyin: `POST /api/bots/{id}/token` yenisini döndürür ve eskisi anında geçersizleşir; botun ağ geçidi bağlantıları kapanır. `disabled: true` ile `PATCH /api/bots/{id}` yeni bir token vermeden aynısını yapar.
- Web istemcisi tüm bunları **Ayarlar > Botlar** altında yapar.

## 3. Kimlik doğrulama, hatalar, sınırlar

- Her bot isteğinde `Authorization: Bot <bot_id>.<secret>`. Bozuk, bilinmeyen ya da yanlış her token aynı `401 unauthorized` olur. Devre dışı bir bot `403 forbidden`, botların kapalı olduğu bir sunucu `403 bots_disabled` döndürür.
- Hatalar standart zarfı kullanır: `{ "error", "code", "details" }`. Botlar için eklenen kodlar: `bots_disabled`, `bot_limit_reached` (409), `bot_install_required`, `bot_contact_required` (403), `command_invalid` (400), `webhook_url_invalid` (400), `interaction_expired` (404).
- Botun erişimi olmayan bir kanal her zaman **404** olur, asla 403 değil; böylece kimlikler sorgulanamaz. Kurulmuş bir kanal içinde eksik bir yetki alanı 403'tür.

| Sınır | Değer |
|---|---|
| Bot token'ı başına istekler | Saniyede `bots.rate_limit_rps`, 2 katı seri (429 ve `Retry-After`) |
| Kanal başına bot başına mesajlar | Saniyede 5 |
| Mesaj metni | 4000 karakter |
| Bir mesajdaki düğmeler | 5 satır x 5, etiket 80 karakter, `custom_id` 100 yazdırılabilir karakter, URL 2048 (yalnızca http/https) |
| Eylem menüsü | 8 satır x 8, yalnızca geri arama düğmeleri, yer tutucu 64 karakter |
| Komutlar | Yetki alanı başına 100, 25 seçenek, seçenek başına 25 seçim, adlar `a-z 0-9 _ -` en fazla 32 |
| İstek gövdesi | 1 MB (komutlar 512 KB); zengin mesaj gövdesi 16 KB |
| Ağ geçidi bağlantıları | Bot başına 3 |
| Webhook kuyruğu | Bot başına 200 teslimat |
| Etkileşimler | 15 dakika geçerli, en fazla iki yanıt |

## 4. Bot kurmak, yetki alanları, DM'ler

`PUT /api/channels/{id}/bots/{bot_id}` ve `{ "scopes": ["messages.send", "messages.read"] }` (kanal yöneticisi). Genel botlar, çağıranın kendi botları ya da sunucu yöneticisi için herhangi bir bot kurulabilir. `DELETE` kurulumu kaldırır. Yalnızca grup kanalları; bir bot üye listesi ya da bir davet bağlantısı üzerinden eklenemez (`bot_install_required`).

| Yetki alanı | Bota izin verdiği şey |
|---|---|
| `messages.send` | **kendi** mesajlarını göndermesi, düzenlemesi ve silmesi; eylem menüsünü ayarlaması; etkileşimleri yanıtlaması |
| `messages.read` | Kanalın her mesajını alması ve geçmişini listelemesi. Bu olmadan bot yalnızca onu **bahseden** (`@ad`) mesajları, ona **yanıt verenleri** ve onunla yapılan bir **DM**'nin içindeki her şeyi alır; ona yöneltilen etkileşimlerle birlikte |
| `members.read` | Üyeleri listelemesi (yalnızca kimlik, kullanıcı adı, `is_bot`) ve `member_join` / `member_leave` alması |

Bir bot her zaman sıradan bir üyedir: atamaz, yükseltemez, engelleyemez ve hiçbir yönetici rotasını çağıramaz.

**DM'ler ve Keşfet.** Genel botlar, **Keşfet > Botlar** bölümünde listelenir (`GET /api/bots/discover`, sayfalanmış, ada veya açıklamaya göre aranabilir; özel ve devre dışı botlar asla listelenmez); açıklamaları ve `command_count` değerleriyle birlikte. **Mesaj** düğmesine basmak `POST /api/bots/{id}/start` çağırır: sunucu DM'yi açar (ya da bulur), kişiyi bir **iletişim (contact)** olarak kaydeder ve bota Telegram'ın Başlat düğmesi gibi bir **`bot_start`** olayı gönderir. Bir kişi, genel bir botla (ya da sahibi olduğu bir botla) herhangi bir kullanıcıyla olduğu gibi de DM açabilir. Başlatmak, komutlarından birini ya da düğmelerinden birini kullanmak da onu **iletişim** yapar. Bir bot yalnızca iletişimlerine yazabilir: `POST /api/bots/me/dm { "user_id" }`, DM kanalını döndürür ya da botu hiç kullanmamış biri için `403 bot_contact_required` döndürür. Bir botu engellemek (olağan engelleme eylemi) onun o kişiye yazmasını durdurur. Bir botla yapılan DM'de kişi **geçmişi temizleyebilir** (`POST /api/channels/{id}/clear`: mesajları yalnızca onun için gizler, sohbet listede kalır, yalnızca DM'ler, yalnızca kendi tarafı, bir bot token'ı reddedilir) ya da **konuşmayı kaldırabilir** (`DELETE /api/channels/{id}`, benim için sil; Keşfet'te Başlat aynı DM'yi eski mesajlar gizli hâlde geri getirir). Botlarla arkadaş olunamaz.

## 5. Olaylar: ağ geçidi ve webhook

### 5.1 Ağ geçidi

`Authorization: Bot <token>` ile `/gateway/bot` adresine bir WebSocket bağlayın (ya da tarayıcıdan `cove-bot.<token>` alt protokolüyle; token'lar asla URL'ye konmaz). Bot başına en fazla 3 bağlantı. Ağ geçidi tek yönlüdür: bot REST üzerinden hareket eder ve gönderdiği çerçeveler yok sayılır. Sunucu her 30 saniyede bir ping gönderir.

Her çerçeve `{ "id", "type", "bot_id", "payload" }` biçimindedir. İlki `hello`:

```json
{ "type": "hello", "payload": { "session_id": "…", "heartbeat_ms": 30000, "bot": { "id": "…", "username": "pingbot", "is_bot": true }, "channels": ["<channel id>", …], "api_version": 2 } }
```

### 5.2 Webhook

`webhook_url` ayarlayın (HTTPS; düz `http://` yalnızca sunucu `server.dev` ile çalışırken döngü geri dönüşü için). Sunucu bir **imzalama sırrı** üretir (`whsec_…`, oluşturulduğunda ya da yenilendiğinde bir kez gösterilir). Botun açık bir ağ geçidi bağlantısı olduğu sürece olaylar oraya gider; aksi hâlde webhook'a POST edilirler:

```
POST <webhook_url>
Content-Type: application/json
X-Cove-Event: message_create
X-Cove-Delivery: <uuid, the same on every retry>
X-Cove-Timestamp: <unix seconds>
X-Cove-Signature: sha256=<hex HMAC-SHA256(secret, timestamp + "." + body)>

{ "id": "<delivery uuid>", "type": "message_create", "bot_id": "…", "payload": { … } }
```

İmzayı **ham gövde** üzerinde sabit süreli bir karşılaştırmayla doğrulayın ve birkaç dakikadan eski zaman damgalarını reddedin. Herhangi bir 2xx başarılı sayılır. 5xx, 408, 429 ve ağ hataları 1 sn, 5 sn, 30 sn ve 5 dakika sonra yeniden denenir (toplam beş deneme); diğer 4xx'ler denenmez. Yeniden deneme kuyruğu bellektedir ve sınırlıdır; sunucu yeniden başlarsa olaylar kaybolur, dolayısıyla hiçbir şeyi kaçırmaması gereken bir bot ağ geçidini kullanmalı ve yeniden bağlandıktan sonra `messages.read` ile geçmişi yeniden okumalıdır. Yönlendirmeler izlenmez ve adres **bağlantı sırasında** kontrol edilir: özel, döngü geri dönüşü, bağlantı-yerel ve operatör grubu NAT hedefleri, sahip `bots.webhook_allow_private` etkinleştirmedikçe reddedilir.

### 5.3 Olaylar

| `type` | Payload | Kime |
|---|---|---|
| `message_create` / `message_update` | `{id, channel_id, author{id,username,is_bot}, type, content, buttons?, reply_to_id?, sent_at, edited_at?, mentioned?}` | `messages.read` yetkisi olan botlara ya da bahsedildiğinde / yanıt verildiğinde / DM içindeyken |
| `message_delete` | `{channel_id, message_id}` | `messages.read` yetkisi olan botlara |
| `interaction_create` | `{id, token, type, channel_id, message_id?, user{id,username}, data, expires_at}` | yalnızca adreslenen bota |
| `member_join` / `member_leave` | `{channel_id, user{id,username,is_bot}}` | `members.read` yetkisi olan botlara |
| `bot_install` / `bot_uninstall` | `{channel_id, scopes?}` | eklenen ya da çıkarılan bota |
| `bot_start` | `{channel_id, user{id,username}}` | bir kişinin az önce Keşfet'ten başlattığı bota; `channel_id` DM'dir ve bot hemen yazabilir |

Bir bot asla kendi mesajlarını almaz. `content`, `text` ve `bot` mesajları için düz metindir ve dosya, ses, video, çıkartma ve davetler için boştur (`type` yine ne olduğunu söyler). `mentioned`, mesaj alan botu bahsediyorsa ya da onun mesajlarından birine yanıtsa doğrudur. Tek bir kanalın olayları sırayla ulaşır. Bilinmeyen olaylar yok sayılmalıdır (daha yeni bir sunucu daha fazlasını gönderebilir).

## 6. Botlar için REST uç noktaları

Hepsi `Authorization: Bot` altında. `{id}` bir kanal kimliğidir.

| Rota | Yetki alanı | Amaç |
|---|---|---|
| `GET /api/bots/me` | - | botun kendi profili |
| `GET` / `PUT /api/bots/me/commands`, `DELETE /api/bots/me/commands/{name}` | - | genel slash komutları (PUT tüm seti değiştirir) |
| `GET /api/bots/me/channels` | - | botun içinde bulunduğu kanallar ve DM'ler, yetki alanlarıyla (sayfalanmış) |
| `PUT /api/bots/me/channels/{id}/commands` | kurulum | yalnızca bir kanal için komutlar |
| `POST /api/bots/me/channels/{id}/messages` | `messages.send` | mesaj gönderme |
| `PATCH` / `DELETE /api/bots/me/channels/{id}/messages/{mid}` | `messages.send` | kendi mesajlarından birini düzenleme veya silme (başkasınınki için 403) |
| `GET /api/bots/me/channels/{id}/messages` | `messages.read` | geçmiş, en yeni önce, düz metin (sayfalanmış) |
| `GET /api/bots/me/channels/{id}/members` | `members.read` | üyeler (sayfalanmış) |
| `PUT` / `DELETE /api/bots/me/channels/{id}/keyboard` | `messages.send` | eylem menüsünü gösterme veya kaldırma |
| `POST /api/bots/me/dm` | iletişim | botu kullanmış bir kullanıcıyla DM açma |
| `POST /api/interactions/{id}/{token}/callback` | token | bir etkileşimi yanıtlama |

Yönetim (bir kişinin oturumu; botun sahibi ya da bir sunucu yöneticisi): `POST/GET /api/bots`, `POST /api/bots/{id}/start` (oturum açmış herkes, genel botlar), `GET/PATCH/DELETE /api/bots/{id}`, `POST /api/bots/{id}/token`, `GET /api/bots/discover` (genel botlar), `GET /api/channels/{id}/bots`, `PUT/DELETE /api/channels/{id}/bots/{bot_id}`. Web istemcisinin kullandıkları: `GET /api/channels/{id}/commands`, `GET /api/channels/{id}/keyboards`, `POST /api/channels/{id}/interactions`.

## 7. Mesajlar ve düğmeler

```http
POST /api/bots/me/channels/{id}/messages
{ "text": "Pick one", "reply_to_id": "", "buttons": [ [ { "label": "Yes", "custom_id": "yes", "style": "primary" },
                                                        { "label": "Docs", "url": "https://example.com" } ] ] }
```

- `buttons` olmadan mesaj sıradan bir `text` mesajıdır. Düğmelerle birlikte **`bot`** türünde bir mesajdır: şifreli bir JSON gövde `{"v":1,"text":"…","buttons":[[…]]}`. Eski istemciler için "daha yeni bir sürüm gerekli" yer tutucusunu gösterir. Kişiler `bot` türünü gönderemez.
- Bir düğme ya bir **geri aramadır** (`custom_id`; basılması bot için bir etkileşim oluşturur) ya da bir **bağlantıdır** (`url`, yalnızca http/https, `noopener` ile yeni sekmede açılır). `style`, `primary`, `secondary` veya `danger` olur. Bir etkileşim geldiğinde bot mesajı düzenleyebilir (yeni metin ve düğmeler ya da hiçbiri).
- Düğmeler ve eylem menüsü, açık ve koyu temada etkin temayı izleyen, hafif saydam bir "cam" stilde çizilir.

## 8. Slash komutları

Kaydedin (genel ya da kanal başına):

```http
PUT /api/bots/me/commands
{ "commands": [ { "name": "roll", "description": "Roll a die",
    "options": [ { "name": "sides", "description": "Number of sides", "type": "integer", "required": true,
                   "choices": [ { "name": "d6", "value": "6" }, { "name": "d20", "value": "20" } ] },
                 { "name": "note", "description": "Say something", "type": "string" } ] } ] }
```

Seçenek türleri: `string`, `integer`, `number`, `boolean`, `user` (bir kullanıcı kimliği; web istemcisi `@ad` çözümler). Zorunlu seçenekler önce gelir. Seçimler sabit listelerdir (dinamik otomatik tamamlama v1'in parçası değildir).

Bestecide `/` yazmak, kanala kurulu botların komutlarını listeler; `/roll 20 note:"hello"` (konumsal ya da `ad:değer`) istemci tarafından ayrıştırılır ve bir sohbet mesajı **olarak değil** bir etkileşim olarak gönderilir. Sunucu onu tanımınıza göre doğrular (türler, zorunlu seçenekler, seçimler, bilinmeyen seçenekler), böylece bot yalnızca iyi biçimlenmiş girdi görür:

```json
{ "type": "interaction_create", "payload": {
  "id": "…", "token": "…", "type": "command", "channel_id": "…",
  "user": { "id": "…", "username": "alice" },
  "data": { "name": "roll", "options": { "sides": 20, "note": "hello" } }, "expires_at": "…" } }
```

Düğme basımları ve eylem menüsü anahtarları aynı yolla, `type: "button"` (artı `message_id`) ya da `"keyboard"` ve `data: { "custom_id": "…" }` ile ulaşır.

`POST /api/interactions/{id}/{token}/callback` ile **yanıtlayın** (bot token'ı **ve** etkileşim token'ı):

| `type` | Etkisi |
|---|---|
| `message` | yeni bir mesaj gönderir (`text`, `buttons`) |
| `update_message` | düğmenin olduğu mesajı düzenler |
| `ack` | sessizce onaylar; daha sonra tek bir `message` gelebilir |

Token 15 dakika yaşar ve iki yanıt alır; sonrasında `404 interaction_expired`. Bir bot çevrimdışıysa ve webhook'u yoksa komutu kullanan kişiye bu söylenir (`POST /api/channels/{id}/interactions` yanıtında `delivered: false`).

## 9. Eylem menüsü (yanıt klavyesi)

```http
PUT /api/bots/me/channels/{id}/keyboard
{ "rows": [ [ { "label": "Start", "custom_id": "start" }, { "label": "Stop", "custom_id": "stop", "style": "danger" } ] ],
  "placeholder": "Choose an option", "persistent": true, "one_time": false }
```

Etkinken, web bestecisi kanalın her üyesi için **metin girişini düğme ızgarasıyla değiştirir**. Bir başlık düğmesi yazmaya döner; `persistent` bir klavye menüyü geri getiren küçük bir anahtar tutar, diğer klavyeler bot başka bir klavye gönderene kadar kapalı kalır. `one_time`, menüyü ilk anahtar basımından sonra kapatır. `DELETE` onu kaldırır. Basımlar `keyboard` etkileşimleri olarak ulaşır. Canlı güncellemeler istemcilere `keyboard_update` WebSocket olayı olarak ulaşır (`{channel_id, bot_id, keyboard | null}`); istemciler ayrıca `GET /api/channels/{id}/keyboards` okur. Klavyeler kanal başınadır ve v1'de tüm üyelerce paylaşılır.

## 10. Şifreleme ve gizlilik

Cove'un şifrelemesi **sunucuya güvenendir**: kanal anahtarları üretilir, sunucu anahtarıyla sarmalanır ve üyelere sunucu tarafından teslim edilir; mesajlar istemciler tarafından bunlarla şifrelenir. Botlar şöyle çalışır:

- **Bir bot asla kanal anahtarı almaz.** TLS üzerinden **düz metin** gönderir ve alır; sunucu, kanal anahtarıyla onun adına şifreler ve çözer; yalnızca botun kurulu olduğu kanallar için (ya da onunla açılmış bir DM için) ve yalnızca yetki alanlarının izin verdiği kadar. Bu yüzden bot SDK'larının kriptografiye ihtiyacı yoktur.
- **Bir botun sahibi neyi okuyabilir.** Botu çalıştıran kişi, kurulumun görmesine izin verdiği her mesajın düz metnini görür; webhook kullanıyorsa botu barındıran sunucu da görür. Yalnızca güvendiğiniz botları kurun; kurulum penceresi bunu söyler. `messages.read` olmadan bir bot yalnızca kendisine yöneltilenleri görür.
- **Whisper'lara asla bot dahil değildir.** Whisper sohbetleri iki arkadaş arasında uçtan uca şifrelidir; aktarıcısına bot uç noktalarından ulaşılamaz ve botlarla arkadaş olunamaz. Bot ağ geçidi asla çevrimiçi durumu, anahtarları veya şifreli metni taşımaz.
- **Günlükler** yalnızca bot kimliklerini, kanal kimliklerini ve olay türlerini tutar; asla mesaj metni, token veya webhook sırrı içermez. Denetim kayıtları (`bot.create`, `bot.delete`, `bot.rotate_token`, `bot.disable`, `bot.enable`, `bot.install`, `bot.uninstall`, `bot.webhook_set`) asla sır içermez.
- Bir botu silmek hesabını, kurulumlarını, komutlarını ve klavyesini kaldırır; geçmiş mesajları geçmişte kalır.

## 11. Uyumluluk

`bots` bir yetenektir: istemciler bunu olmadan bot arayüzünü gizler, bunu olmayan sunucularda ise yalnızca rotalar yoktur. `member_bots` (kanal) ve `is_bot` (kullanıcılar) isteğe bağlı eklemeye dayalı alanlardır; `bot` mesaj türü ve `keyboard_update` olayı, eklemeye dayalı değişiklik kuralları uyarınca eski istemciler tarafından yok sayılabilir. Android ve masaüstü yerel istemcileri henüz düğmeleri ya da eylem menüsünü çizmiyor (masaüstü uygulaması web arayüzünü alıyor).
