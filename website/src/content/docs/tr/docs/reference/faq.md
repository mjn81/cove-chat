---
title: SSS
description: Cove'u çalıştırma ve kullanma hakkında sık sorulan soruların yanıtları.
---

## Cove uçtan uca şifreli mi?

Mesajlar istemcide şifrelenir ve şifreli olarak saklanır, ancak kanal anahtarlarını sunucu yönetir, dolayısıyla sunucunun işletmecisi onları okuyabilir. Whisper sohbetleri gerçek uçtan uca şifrelidir ve asla saklanmaz. Bkz. [Şifreleme modeli](../../security/encryption-model/).

## İlk hesap ne yapar?

Yeni bir sunucuda kaydolan ilk hesap sahip olur.

## Cove'u internet erişimi olmadan çalıştırabilir miyim?

Evet. İzole bir LAN'da şifreli aramalar için `voice.mode = "raw_udp"` kullanın. Bu moddaki aramalar yerel bir istemci gerektirir (masaüstü veya Android), tarayıcı değil.

## Bağlantı noktasını nasıl değiştiririm?

`config.toml` içinde `server.http_port` ayarlayın ve ters proxy'nizi ile `VITE_API_URL` değerini güncelleyin.

## Verilerim nerede?

Sunucunun yanındaki `data/` dizininde: veritabanı `data/db`, yüklemeler `data/uploads`.

## Sunucular birbiriyle konuşabilir mi?

Henüz değil. Federasyon [yol haritasında](https://github.com/cove-suite/cove-chat#roadmap).

## Cove hangi lisans altında?

Cove, **Cove Community License** kullanır. Bireyler, topluluklar ve küçük ekipler için ücretsizdir ve pay-laş (share-alike) esastır: değiştirip dağıtıyorsanız ya da başkaları için çalıştırıyorsanız kaynağınızı aynı lisans altında yayımlamalısınız. Yeniden satışı, büyük kuruluşlarda (200'den fazla kişi ya da 1 milyon USD gelir) kullanım ve kamu kurumlarında kullanım, yaratıcının yazılı iznini gerektirir. Bkz. [LICENSE](https://github.com/cove-suite/cove-chat/blob/main/LICENSE).
