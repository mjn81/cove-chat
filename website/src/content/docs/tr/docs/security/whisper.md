---
title: Whisper
description: Kalıcı hiçbir iz bırakmayan, uçtan uca şifreli sohbetler ve sınırları.
---

Whisper, sunucuda hiçbir iz bırakmaması gereken konuşmalar için Cove'un modudur.

## Garantiler

- **Uçtan uca şifreli.** Anahtarlar geçicidir (ephemeral) ve yalnızca katılımcıların cihazlarında var olur.
- **Sıfır kalıcılık.** Sunucu Whisper düz metnini veya anahtarlarını asla diske yazmaz. İçerik bellekte yaşar ve oturum sona erdiğinde silinir.
- **Kurtarılamaz.** Geri yüklenecek bir geçmiş yoktur; tasarım gereği.

## Sınırlar

- Katılımcılar hâlâ ekran görüntüsü alabilir, kopyalayabilir ya da gördüklerini başka yollarla kaydedebilir.
- Sunucu, mesajları yönlendirmek için gereken üst veriyi öğrenir; örneğin kimin bağlı olduğunu.
- Oturum sona erdiğinde mesajlar, o anda çevrimdışı olanlar dahil herkes için kaybolur.

## Ne zaman kullanılmalı

Tek kullanımlık bir sır paylaşırken, hassas bir konuyu yalnızca kısa bir süre erişmesi gereken kişilerle tartışırken ya da sunucunun işletmecisinin sonra okuyabilmesini istemediğiniz her durumda.
