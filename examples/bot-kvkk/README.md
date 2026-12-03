# bot-kvkk: a data-loss-prevention bot for Turkish personal data

A small example bot for a Cove server. It reads the messages of the channels it belongs to and, when a message holds a
Turkish national ID number (T.C. Kimlik No), a tax ID number (VKN), a Turkish IBAN or a payment card number, it replies
to that message asking the author to delete it and send it again without the data. The reply names the kind of data
and **never repeats the value**. It is a standalone Go module modelled on `examples/bot-go`.

## What it does

- Replies (in Turkish, or English with `COVE_BOT_LANG=en`) to the offending message, with an "Anladım" ("Understood")
  button. Pressing the button edits the reply to a short thanks and removes the button.
- At most one warning per author per channel per minute.
- Optionally posts an alert to `COVE_KVKK_ALERT_CHANNEL`: channel, author, kind of data and time. Never the value.
- Never logs message text.
- Ignores messages from bots (including itself).

## Setup

1. Create a bot in the Cove admin area and give it the `messages.read` scope. Without it the server only delivers
   messages that mention the bot, and the bot cannot see anything else.
2. Add the bot to the channels you want to watch.
3. Run it:

```sh
export COVE_URL=https://chat.example.com
export COVE_BOT_TOKEN=...            # shown once when the bot was created
go run .
```

| Variable | Meaning |
| --- | --- |
| `COVE_URL` | Base URL of the server (required). |
| `COVE_BOT_TOKEN` | The bot token (required). Read from the environment only; never logged. |
| `COVE_BOT_LANG` | `tr` (default) or `en`. |
| `COVE_KVKK_ALERT_CHANNEL` | Optional channel id that receives alerts. |
| `COVE_WEBHOOK_ADDR`, `COVE_WEBHOOK_SECRET` | Receive signed webhooks instead of using the gateway. |

A `.env.local` file next to the program is read too (it never overrides real environment variables).

## What it detects

Package `detect` holds pure functions with table tests:

| Kind | Rule |
| --- | --- |
| T.C. Kimlik No | 11 digits, first digit not 0, the official checksums for digits 10 and 11 |
| VKN | 10 digits, the GİB check digit |
| TR IBAN | `TR` and 24 digits (spaces allowed), mod-97 |
| Payment card | 13 to 19 digits, single spaces or dashes allowed, Luhn |

A number inside a longer run of digits is never reported.

## Limits of rule-based detection

- It finds only what it has rules for. Names, addresses, health data, phone numbers, photos of documents and
  anything written in words ("birler, ikiler...") are not detected.
- Checksums remove most false alarms but not all: an unrelated number (an order number, test data) can pass by
  chance. A person can also write a number with other separators or letters in between and escape the rules.
- It sees only text messages. Files and images are not inspected.
- It warns after the message was sent. The message stays visible until its author deletes it; the bot does not delete
  other people's messages.
- It is an aid for awareness, not a compliance guarantee. A real KVKK programme needs policy, training and review.

## Checks

```sh
go vet ./... && go test ./...
```

---

## Türkçe

`bot-kvkk`, Cove sohbetlerinde paylaşılan T.C. Kimlik Numarası, Vergi Kimlik Numarası, Türkiye IBAN'ı ve ödeme kartı
numarası gibi kişisel verileri kural tabanlı olarak yakalayan örnek bir botdur.

**Ne yapar:** Böyle bir veri içeren iletiyi yanıtlayarak yazara veri türünü bildirir ve iletiyi silip veri olmadan
yeniden göndermesini ister. Değeri **asla yinelemez** ve günlüğe yazmaz. Yanıtta "Anladım" düğmesi bulunur. Aynı yazar
aynı kanalda dakikada en fazla bir uyarı alır. `COVE_KVKK_ALERT_CHANNEL` verilirse kanal, yazar, veri türü ve saat
bilgisi (değer olmadan) o kanala bildirilir. Dil Türkçedir; İngilizce için `COVE_BOT_LANG=en` kullanın.

**Kurulum:** Yönetim panelinde bir bot oluşturun ve ona `messages.read` kapsamını verin; bu kapsam olmadan bot yalnızca
kendisinden bahseden iletileri görür. Botu izlenecek kanallara ekleyin, ardından `COVE_URL` ve `COVE_BOT_TOKEN`
değişkenlerini ayarlayıp `go run .` komutunu çalıştırın.

**Sınırlar:** Kural tabanlı tespit yalnızca bilinen biçimleri yakalar. Ad, adres, sağlık verisi, telefon numarası,
belge fotoğrafı ve yazıyla yazılmış sayılar tespit edilmez; dosyalar ve görseller incelenmez. Sağlama toplamı çoğu
yanlış alarmı eler ama sıfırlamaz; ayırıcı karakterlerle gizlenen değerler kaçabilir. Uyarı, ileti gönderildikten sonra
gelir; iletiyi yazarı silene kadar herkes görebilir. Bu bot farkındalık aracıdır, KVKK uyumunun tek başına garantisi
değildir.
