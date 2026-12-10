---
title: İlk botunuzu geliştirin
description: Bir bot oluşturun, bir kanala kurun, bir slash komutunu yanıtlayın ve düğmeler ekleyin; yaklaşık on dakika.
sidebar:
  order: 2
---

Bu rehber sizi sıfırdan, `/ping` yanıtlayan, bir düğmeyle sayaç gösteren ve klavyenin yerini alan bir menü sunan bir bota ulaştırır. Tam başvuru [Botlar](../bots/) sayfasıdır; bu rehberin çalıştırılabilir tam hâli depodaki [örnek bota](https://github.com/cove-suite/cove-chat/tree/main/examples/bot-go) eşittir.

## 1. Botu oluşturun ve bir token alın

**Ayarlar > Botlar > Bot oluştur** bölümünü açın. Varsayılan bir sunucuda yalnızca yöneticiler bot oluşturabilir; bir yönetici, yönetici panelinde `bots.creation = users` ayarıyla herkese izin verebilir. `pingbot` gibi küçük harfli bir ad verin ve beliren token'ı kopyalayın: **bir kez** gösterilir. Kaybederseniz botun ayarlarından yenileyin.

Token `<bot_id>.<secret>` görünümündedir. Her istek onu taşır:

```http
Authorization: Bot <bot_id>.<secret>
```

```bash
curl -H "Authorization: Bot $TOKEN" https://chat.example.com/api/bots/me
```

## 2. Bir kanala kurun

Yönettiğiniz bir kanalda **kanal ayarları > Botlar > Bot ekle** bölümünü açın, `pingbot` seçin ve ne yapabileceğini seçin. Varsayılan yalnızca **Mesaj gönder**. Botun, ondan bahsedenlerle yetinmeden her mesajı görmesi gerekiyorsa **Tüm mesajları oku** ekleyin, kimlerin katıldığını bilmesi için **Üyeleri gör** ekleyin. Botlar asla yönetici değildir.

## 3. Bir komut kaydedin

```bash
curl -X PUT -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/bots/me/commands \
  -d '{"commands":[{"name":"ping","description":"Check that the bot is alive"}]}'
```

Kanalda `/` yazın: `/ping` otomatik tamamlamada belirir.

## 4. Olayları alın

Aynı `Authorization` başlığıyla `/gateway/bot` adresine bir WebSocket bağlayın (ya da bot ayarlarından ona herkese açık bir HTTPS webhook verin ve imzalı POST'ları işleyin). Go'da:

```go
conn, _, err := websocket.Dial(ctx, "wss://chat.example.com/gateway/bot", &websocket.DialOptions{
	HTTPHeader: http.Header{"Authorization": {"Bot " + token}},
})
for {
	_, data, err := conn.Read(ctx)
	// data is {"id","type","bot_id","payload"}; "hello" comes first
}
```

Biri `/ping` çalıştırdığında şunu alırsınız:

```json
{ "type": "interaction_create", "payload": {
    "id": "7c1…", "token": "Qx…", "type": "command", "channel_id": "…",
    "user": { "id": "…", "username": "alice" }, "data": { "name": "ping", "options": {} } } }
```

## 5. Yanıtlayın

```bash
curl -X POST -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/interactions/$ID/$INTERACTION_TOKEN/callback \
  -d '{"type":"message","text":"Pong!"}'
```

Etkileşim başına 15 dakikanız ve iki yanıtınız vardır (örneğin şimdi `ack`, sonra bir mesaj).

## 6. Düğme ekleyin

```bash
curl -X POST -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/bots/me/channels/$CHANNEL/messages \
  -d '{"text":"Count: 0","buttons":[[{"label":"+1","style":"primary","custom_id":"inc"}]]}'
```

Düğmeye basmak size `type: "button"`, `data.custom_id: "inc"` ve `message_id` içeren bir `interaction_create` gönderir. Aynı mesajı düzenlemek için `{"type":"update_message","text":"Count: 1","buttons":[…]}` ile yanıtlayın. Bağlantı düğmeleri `custom_id` yerine `"url": "https://…"` kullanır.

## 7. Klavyeyi bir menüyle değiştirin

```bash
curl -X PUT -H "Authorization: Bot $TOKEN" -H "Content-Type: application/json" \
  https://chat.example.com/api/bots/me/channels/$CHANNEL/keyboard \
  -d '{"rows":[[{"label":"Roll d6","custom_id":"roll6"},{"label":"Roll d20","custom_id":"roll20"}]],"placeholder":"Pick an action","persistent":true}'
```

Kanaldaki herkes için mesaj kutusu, klavyeyi `DELETE` edene kadar, bir kişi yazmaya dönene kadar ya da (`"one_time": true` ile) ilk basımdan sonra o düğme ızgarasıyla değiştirilir. Basımlar bota `keyboard` etkileşimleri olarak ulaşır.

## Bilmeniz gerekenler

- **Şifreleme.** Anahtarları asla ele almazsınız. TLS üzerinden düz metin gönderir ve alırsınız; sunucu, botun kurulu olduğu kanallar için şifreler ve çözer. Botunuzu kuran kişiler, yetki alanlarının izin verdiği şeyi okuyabildiğinizi bilmelidir.
- **Sınırlar.** Kanal başına saniyede 5 mesaj, mesaj başına 4000 karakter, 5x5 düğme, 100 komut. Tam tablo [Botlar](../bots/#3-kimlik-doğrulama-hatalar-sınırlar) içindedir.
- **Yeniden başlatmalara hazır olun.** Ağ geçidi bir kuyruk değildir: yeniden bağlandıktan sonra, mesaj kaçırmamanız gerekiyorsa geçmişi okuyun (`messages.read`). Webhook'lar yalnızca birkaç dakika yeniden denenir.

## Örnek botu kendi makinenizde deneyin

Depo, çalışan bir bot (`examples/bot-go`) ve onun için yerel bir sunucu hazırlayan bir tohum içerir; böylece botlarla iki dakikada oynayabilirsiniz. Sizin için asla bir sunucu başlatmaz ve asla bir sır işlemez.

```bash
make dev-back          # your local server (leave it running)
make dev-seed-bots     # a public bot "covebot", channels #bot-lab and #bot-lab-2 with the bot installed, welcome messages
make dev-bot           # starts the bot (reads its token from examples/bot-go/.env.local)
```

**#bot-lab** kanalını açın: botun eylem menüsü klavyenin yerini alır ve `/ping`, `/roll 20`, `/poll "Lunch?"`, `/counter` ve `/help` tümü yanıt verir. Bot **Keşfet > Botlar** altında da görünür; **Mesaj** düğmesine basmak onunla bir sohbet başlatır (bot sizi selamlar ve menüsünü sunar).

Nasıl çalışır: tohum, ayarlanmışsa `COVE_SEED_USER` / `COVE_SEED_PASSWORD` ile, değilse `.dev-seed.local` içinde kayıtlı hesapla oturum açar; o da yoksa rastgele bir parolayla (bir kez yazdırılır, `.dev-seed.local` dosyasına kaydedilir) yeni bir `botdev` hesabı kaydeder. Taze bir veritabanında o hesap sunucu sahibi olur; mevcut bir veritabanında sunucunun bot oluşturmasına izin vermesi gerekir (yönetim paneli > Botlar ya da `bots.creation = "users"`). Tohumu yeniden çalıştırmak hiçbir şeyi değiştirmez. İki dosya da git tarafından yok sayılır.
