---
title: Şifreleme modeli
description: Cove'un neyi şifrelediği, anahtarların kimde olduğu ve sunucunun neyi görüp göremeyeceği.
---

Cove **sunucuya güvenen** bir model kullanır. Bu sayfa tam olarak bunun ne anlama geldiğini açıklar.

## Anahtar hiyerarşisi

1. **Ana parola** (`security.master_password`): boşsa ilk başlatmada üretilir ya da `COVE_MASTER_PASSWORD` ile verilir.
2. **Anahtar-şifreleme anahtarı (KEK):** ana paroladan Argon2id ile türetilir.
3. **Veri-şifreleme anahtarı (DEK):** BadgerDB veritabanını diskte şifreler. KEK ile sarmalanmış olarak saklanır.
4. **Kanal anahtarları:** her kanalın, sunucu tarafından üretilen, KEK ile sarmalanmış olarak saklanan ve yetkili üyelere kimliği doğrulanmış bağlantıları üzerinden gönderilen özgün bir AES-256 anahtarı vardır.

## Mesajlar

İstemciler mesajları göndermeden önce kanal anahtarıyla (AES-256-GCM) şifreler. Sunucu şifreli metni saklar ve yönlendirir. Kanal anahtarları sunucuda bulunduğu için **sunucunun işletmecisi mesajların şifresini çözebilir**. Bu bilinçli bir tercihtir: anahtar doğrulama törenlerine gerek kalmadan çoklu cihazda oturum açmayı, geçmişi ve hesap kurtarmayı çalışır kılar.

## Buna karşı korur

- Çalınan bir disk veya veritabanı yedeği (veriler diskte şifrelidir ve ana parola olmadan işe yaramaz)
- Ağ dinlemesi (sunucunun önünde HTTPS kullanın)
- Üye olmadıkları kanalları başka kullanıcıların okuması

## Buna karşı korumaz

- Kötü niyetli ya da ele geçirilmiş bir sunucu işletmecisini
- Hem veritabanına hem ana parolaya sahip olan birini

## Aramalar

WebRTC medyası, her istemci ile SFU arasında hop hop DTLS-SRTP ile şifrelenir. SFU medyayı aktarır, dolayısıyla uçtan uca şifreli değildir. İnternetten kopuk (`raw_udp`) mod, her yerel istemci ile sunucu arasında kendi AES-256-GCM oturumunu kullanır; bu da şifrelidir ama sunucu medyayı yine de görür (uçtan uca şifreli değildir).

## Daha fazlasına ihtiyaç duyduğunuzda

Sunucunun hiçbir şeyi okuyamayacağı veya saklayamayacağı konuşmalar için [Whisper](../whisper/) kullanın.

## Web kimlik doğrulaması

Tarayıcılar, httpOnly bir `cove_session` çerezi ve çift gönderimli bir CSRF token kullanır (`cove_csrf` çerezi, `X-CSRF-Token` başlığında geri yansıtılır). Masaüstü uygulaması bunun yerine Bearer token kullanır. Parolalar Argon2id ile hash'lenir.
