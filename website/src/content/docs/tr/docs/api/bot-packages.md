---
title: Bot paketleri
description: Sunucu yöneticilerinin .covebot dosyası olarak yüklediği bir bot yazın. Paket biçimi, manifest, yalıtılmış ortamın sınırları, ana makine API'si ve Go SDK'sı.
---

Bot paketi, bir sunucu yöneticisinin **Server admin > Uploaded bots** sayfasından yüklediği bir `.covebot` dosyasıdır. Bildirimsel kurallar, yalıtılmış ortamda çalışan kod ya da ikisini birden içerebilir. Yönetici, istediklerini inceledikten sonra kurar; bkz. [Yüklenen botlar](/tr/docs/administration/uploaded-bots/).

Tam belirtim, depodaki `docs/design/bot-packages.md` dosyasıdır. Go SDK'sı `packages/cove-bot-sdk` içindedir, iki eksiksiz örnek `examples/bots` içindedir (`echo` ve `github-releases`).

## Paket

`.covebot`, düz bir zip dosyasıdır.

| Dosya | Ne zaman | Ne |
| --- | --- | --- |
| `manifest.json` | her zaman | Kimlik, izinler, sınırlar, komutlar ve ayarlar. |
| `rules.json` | `rules` veya `rules+wasm` türü | Pazar yerinin kullandığı kurallarla aynı. |
| `bot.wasm` | `wasm` veya `rules+wasm` türü | Kodunuz: bir WebAssembly (WASI preview 1) reaktör modülü. |
| avatar | isteğe bağlı | `manifest.avatar` içinde adı geçen PNG: kare, 32 ile 512 px arası, en çok 256 KB. |
| `checksums.sha256`, `checksums.sha256.sig` | isteğe bağlı | Her dosyanın SHA-256 değeri ve bu listenin ed25519 imzası. |

Manifestteki bilinmeyen alanlar hatadır; böylece bir yazım yanlışı sessizce bir izni düşüremez. Manifestin JSON Schema'sı `backend/internal/botpkg/manifest.schema.json` dosyasındadır ve sunucu onu `GET /api/admin/bot-packages/manifest-schema` adresinden verir.

```json
{
  "schema": 1,
  "id": "dev.example.releases",
  "name": "GitHub releases",
  "version": "1.2.0",
  "description": "Posts new releases of a repository.",
  "author": "Example Ltd",
  "cove": "0.12.0",
  "avatar": "avatar.png",
  "username": "releases_bot",
  "kind": "wasm",
  "permissions": {
    "events": ["commands", "schedule"],
    "actions": ["send_message"],
    "network": { "allow": ["api.github.com"] },
    "storage": { "max_kb": 64 }
  },
  "limits": { "call_ms": 15000, "memory_mb": 32 },
  "commands": [{ "name": "releases", "description": "Show the latest release" }],
  "settings": [{ "key": "token", "type": "string", "label": "Token", "secret": true }]
}
```

- `id`, küçük harfli ters DNS adıdır ve botun kimliğidir. `version` semver'dir; güncelleme daha yeni olmalıdır.
- `cove`, botun çalıştığı en eski sunucu sürümüdür.
- `permissions.events`: `messages`, `mentions`, `commands`, `member_join`, `reactions`, `schedule`.
- `permissions.actions`: `send_message`, `react`, `edit_own_messages`, `delete_own_messages`, `manage_pins`, `create_sub_bots`.
- `permissions.network.allow`: ana makine adları, IP adresi yok. Bir giriş `*.` ile başlayarak bir alan adının tüm alt alan adlarını kapsayabilir (`*.googleusercontent.com`; alan adının kendisini değil). Tek başına `*` ya da `*.com` veya `*.github.io` gibi herkese açık bir sonek üzerinde joker reddedilir. Yönetici onaylarken jokeri görür.
- `limits`: sizin istedikleriniz. Sunucu, bununla kendi üst sınırının küçüğünü verir.
- `settings`: yöneticinin doldurduğu form. Türler `string`, `text`, `number`, `select`, `channel` ve `bool`. `secret: true` değeri kalıcı olarak gizler.

Yönetici her izni görür ve onaylar. Daha fazlasını isteyen sonraki sürüm yeniden onaylanmalıdır.

## Sunucu neyi denetler

Bir şey saklamadan önce sunucu; boyutu, dosya sayısını, açılmış boyutu ve oranı (zip bombaları), dosya adlarını (`..`, mutlak yol, sürücü harfi yok), manifesti, kuralları, avatarı, sağlama toplamlarını ve imzayı, ayrıca `bot.wasm` dosyasının derlendiğini, yalnızca `cove_v1` ve WASI içe aktardığını ve gerekenleri dışa aktardığını denetler. Zip hiçbir zaman diske açılmaz.

## Yalıtılmış ortam

Kod, dosya sistemi, ortam ve soket olmadan WASI preview 1 ile [wazero](https://wazero.io) içinde çalışır. Dışarı tek yol `cove_v1` ana makine modülüdür.

- Bot başına bir örnek. `limits.call_ms`, bir olayın kodunuzu çalıştırarak harcayabileceği süredir. Bir `http_fetch` yanıtını beklemek sayılmaz; yavaş bir yapay zekâ hizmeti bu süreyi tüketmez, sonsuz döngü ise yine öldürülür. Beklemeler dahil tüm olay için ayrı bir üst sınırı sunucu sahibi belirler (varsayılan 120 saniye). `limits.memory_mb` değerini aşmak hataya yol açar.
- Olaylar, çalışma süresi ve HTTP çağrıları için dakikalık bütçeler. Bütçeyi aşan olay düşürülür.
- Varsayılan olarak on dakika içinde beş hata botu kapatır ve yöneticilere haber verir. Sunucu sahibi iki sayıyı da değiştirebilir.
- Botlar, botların yazdığı mesajları almaz; böylece iki bot birbirini döngüye sokamaz.
- Bir kümede her bot yalnızca bir düğümde, lider düğümde çalışır.

Durumu bellekte değil anahtar-değer deposunda tutun: örnek on dakika boşta kalınca kapanır ve her an yeniden oluşturulabilir.

## Olaylar

`cove_on_event(ptr, len)` işleviniz bir JSON olayı alır:

```json
{ "v": 1, "type": "command", "bot": { "id": "...", "username": "echo_bot" },
  "channel_id": "...", "user": { "id": "...", "username": "ann", "is_bot": false },
  "command": { "name": "echo", "args": "hello" }, "message": { "id": "...", "text": "/echo hello" } }
```

| `type` | Ek alanlar | Gerekir |
| --- | --- | --- |
| `command` | `command`, `message` | `commands` |
| `message` | `message` | `messages` (bottan söz edildiğinde `mentions`) |
| `member_join` | | `member_join` |
| `reaction` | `reaction` | `reactions` |
| `schedule` | `schedule: {name, payload}` | `schedule` |
| `start` | | hiçbir şey; kurulum, güncelleme, açma ve ayar değişikliğinden sonra gönderilir |

Web uygulamasında boşluk içeren bir komut argümanı tırnak içinde yazılmalıdır, örneğin `/echo "hello there"`.

## Ana makine API'si `cove_v1`

Her içe aktarma `(req_ptr, req_len, out_ptr, out_cap)` alır ve bir uzunluk döndürür. İstek JSON'dur. Yanıt `{"ok":true,"result":...}` ya da `{"ok":false,"error":{"code":"...","message":"..."}}` biçimindedir. Yanıt `out_cap` değerinden büyükse `result` çağırarak okuyun. Negatif dönüş, bir işaretçinin sınır dışı olduğu anlamına gelir.

| İçe aktarma | İstek | Gerekir |
| --- | --- | --- |
| `send_message` | `channel_id`, `text`, `reply_to?` | `send_message` |
| `edit_message`, `delete_message` | `channel_id`, `message_id`, `text?` | `edit_own_messages`, `delete_own_messages` |
| `react` | `channel_id`, `message_id`, `emoji`, `remove?` | `react` |
| `pin_message` | `channel_id`, `message_id`, `unpin?` | `manage_pins` |
| `create_sub_bot` | `username`, `description?` | `create_sub_bots` |
| `kv_get`, `kv_set`, `kv_delete`, `kv_list` | `key`, `value`, `prefix`... | `storage.max_kb` 0'dan büyük |
| `http_fetch` | `url`, `method?`, `headers?`, `body?`, `timeout_ms?`, `max_bytes?` | `network.allow` |
| `set_timer`, `cancel_timer` | `name`, `delay_ms`, `every_ms?`, `payload?` | `schedule` |
| `get_settings`, `get_info`, `log` | | |

Hata kodları: `invalid_request`, `permission_denied`, `not_found`, `rate_limited`, `quota_exceeded`, `forbidden_host`, `network_error`, `not_in_channel`, `internal`.

Sınırlar: anahtar en çok 128 bayt, değer 64 KiB, en çok 2000 kayıt, en çok 20 zamanlayıcı. Mesajlar sohbet başına hız sınırlıdır.

`http_fetch` yalnızca 443 numaralı bağlantı noktasında HTTPS konuşur ve yalnızca listelediğiniz ana makinelerle. Adres, bağlantı kurulurken yeniden denetlenir; bu yüzden özel, geri döngü, bağlantı-yerel veya meta veri adreslerine işaret eden adlar reddedilir ve her yönlendirme (en çok üç) aynı şekilde denetlenir: **bir yönlendirmenin varabileceği tüm ana makineleri listeleyin.** Örneğin Google Drive ve Docs indirmeleri `*.googleusercontent.com` adresine yönlendirir; onu da listeleyin, yoksa yönlendirme reddedilir. Varsayılan olarak istek gövdesi en çok 10 MB, yanıt en çok 25 MB ve bir çağrı en çok 60 saniyedir; sunucu sahibi bunları değiştirebilir. `max_bytes`, sunucunun yanıtı o boyutta kesmesini sağlar (`truncated` o zaman true olur). Yanıt belleğinize kopyalanıp orada ayrıştırılır; bu yüzden sunucu onu `limits.memory_mb` değerinin yaklaşık üçte birine de keser: 64 MB belleği olan bir bot tek yanıtta yaklaşık 21 MB okur. Daha büyük dosyaları `max_bytes` ve `Range` başlığıyla parça parça okuyun ya da daha fazla bellek isteyin.

## Go ile bot yazın

SDK standart Go araçlarını kullanır: `GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared`. Bot, işleyicisini `init()` içinde kaydeder ve `main()` boş kalır:

```go
package main

import covebot "github.com/cove-suite/cove-chat/packages/cove-bot-sdk/go"

func init() {
	covebot.OnEvent(func(ev *covebot.Event) error {
		if ev.Type == "command" && ev.Command.Name == "echo" {
			_, err := covebot.Reply(ev, ev.Command.Args)
			return err
		}
		return nil
	})
}

func main() {}
```

Sonra derleyip paketleyin:

```
node packages/cove-bot-sdk/build.mjs examples/bots/echo
```

Bu, yüklemeye hazır `examples/bots/echo.covebot` dosyasını üretir. `covebot` komutu (`backend/cmd/covebot`) imzalama için `build`, `pack`, `check` ve `keygen` sunar. Başka dillerde bot yazmak için `memory`, `cove_alloc` ve `cove_on_event` dışa aktaran ve `cove_v1` içe aktaran bir WASI reaktörüne derleyin; biçimi Go SDK'sı gösterir. JavaScript yolu planlandı, henüz yayımlanmadı.
