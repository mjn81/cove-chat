---
title: Denetim günlüğü ve mesaj saklama
description: Değiştirilmeye karşı doğrulanabilir denetim günlüğünü doğrulayın ve dışa aktarın; eski mesajları ve dosyalarını otomatik silin.
---

## Değiştirilmeye karşı doğrulanabilir denetim günlüğü

Her yönetici ve ilke eylemi (davetler, ayar değişiklikleri, rol değişiklikleri, yedekler, saklama değişiklikleri ve temizlemeler) denetim günlüğüne yazılır. Her kayıt bir `prev_hash` ve bir `hash` taşır: bu, önceki kaydın hash'ine kaydın kendisinin kanonik JSON'unun eklenmesinin SHA-256 onaltılık özetidir. Bir kaydı değiştirmek ya da aradan bir kaydı çıkarmak, ondan sonraki her bağlantıyı bozar. Bu özellikten önce yazılmış kayıtlar, sunucu ilk başladığında en eskiden başlayarak zincirlenir.

**Yönetim > Genel bakış** bölümünde:

- **Zinciri doğrula**, tüm zinciri sunucu üzerinde yeniden hesaplar. Kaç kaydın kontrol edildiğini ya da eşleşmeyen ilk kaydın kimliğini raporlar. Günlüğün en sonundan kayıt çıkarılmışsa zincir hâlâ tutarlıdır ama artık saklanan başlıkta (head) bitmez ve kontrol bunu belirtir.
- **Dışa aktar**, günlüğü eskiden yeniye doğru JSON Lines olarak ve `sha256sum` biçiminde bir `.sha256` dosyasıyla birlikte indirir. Tarayıcı sağlama toplamını kendisi hesaplar ve herhangi bir şeyi kaydetmeden önce sunucunun gönderdiğiyle karşılaştırır. Dışa aktarma işleminin kendisi de bir denetim kaydıdır.

İkisi de yalnızca yöneticilere açıktır ve API üzerinden de erişilebilir:

```bash
curl -H "Authorization: Bearer $TOKEN" https://chat.example.com/api/admin/audit/verify
# {"ok":true,"entries":128}

curl -OJ -D - -H "Authorization: Bearer $TOKEN" https://chat.example.com/api/admin/audit/export
# X-Cove-Audit-Head: <hash of the newest entry>
# X-Cove-Export-SHA256: <sha256 of the body>
```

Dışa aktarılan bir dosyayı daha sonra `sha256sum -c cove-audit-….jsonl.sha256` ile kontrol edin. Günlüğü, sunucuyu kontrol eden birine karşı değiştirilmeye dayanıklı kılmak için `X-Cove-Audit-Head` değerini (veya dışa aktarmayı) sunucunun değiştiremeyeceği bir yerde saklayın: zincir günlüğün kendi içinde tutarlı olduğunu kanıtlar, sunucu dışındaki bir kopya gördüğünüz günlük olduğunu kanıtlar.

## Mesaj saklama

Saklama varsayılan olarak kapalıdır. Sahip, sunucu varsayılanını **Yönetim > Ayarlar > Mesaj saklama** bölümünden ayarlar ("Mesajları sil" gün cinsinden; 0 kapatır). Değiştirmek sahip parolası gerektirir, yeniden başlatma olmadan bir sonraki saatlik çalışmada geçerli olur ve `config.toml` dosyasına yazılır. Doğrudan dosyadan da ayarlayabilirsiniz:

```toml
[retention]
messages_days = 90   # 0 keeps everything
```

Kanal sahipleri ve yöneticileri kendi kanalları için **Kanal ayarları > Mesaj saklama** bölümünden bir süre seçebilir: sunucu varsayılanı, süresiz sakla ya da 30, 90, 180 veya 365 gün. **Her zaman daha sıkı olan değer kazanır**, böylece bir kanal saklama süresini kısaltabilir ama asla sunucu varsayılanından uzun tutamaz. "Süresiz sakla" yalnızca sunucu varsayılanı da 0 olduğunda etkili olur.

Bir iş, başlangıçta ve ardından her saatte bir çalışır. Süresi dolan mesajları sınırlı gruplar hâlinde, dosyalarıyla birlikte siler (saklanan blob, dosya kaydı ve Dosyalar sekmesi dizin kaydı); ayrıca mesajı zaten gitmiş olan ve süreden daha eski dosyaları da kaldırır. Whisper sohbetleri asla saklanmaz ve onlara dokunulmaz. Bir şey silen her çalışma, yalnızca kanal başına sayıları içeren, asla içerik veya ad içermeyen tek bir `retention.purge` denetim kaydı yazar. Kanal saklama değişiklikleri de `channel.retention` olarak denetlenir.

Bir süre geçerli olduğunda kanal bilgisi "Mesajlar N gün sonra silinir" gösterir ve **Yönetim > Genel bakış** sunucu varsayılanını gösterir. Süreyi kısaltmak, bir sonraki çalışmada daha eski mesajları siler; silinen mesajlar geri getirilemez.

## Kanal Dosyalar sekmesi

Kanal bilgisinde filtreler (Tümü, Medya, Ses, Belgeler), bir medya ızgarası, bir belge listesi, ad araması ve **Daha fazla yükle** içeren bir **Dosyalar** sekmesi bulunur. Dosya adları, açıklamalar ve küçük resimler şifreli mesajların içinde olduğundan istemci bunların şifresini çözer; sunucu dosyaları yalnızca kanala göre listeler (`GET /api/channels/{id}/files`, yalnızca üyeler). Bir dosya, mesajı silindiğinde veya temizlendiğinde sekmeden kaybolur.
