---
title: Giriş
description: Cove nedir, kimler içindir ve güven modeli nasıl çalışır.
---

:::caution[Beta]
Cove beta aşamasında. Küçük pürüzler olabilir: verilerinizi ve ana parolanızı yedekleyin, sorunları [GitHub](https://github.com/cove-suite/cove-chat/issues) üzerinden bildirin.
:::

Cove, verilerine sahip olmak isteyen topluluklar için kendi sunucunuzda barındırılan bir sohbet platformudur. Tek bir sunucu çalıştırırsınız, kullanıcılar web, masaüstü veya Android istemcisiyle bağlanır ve her şey (mesajlar, dosyalar, ses ve görüntü) sizin denetiminizdeki donanımda kalır.

## Neler sunar

- Roller ve yönetici paneliyle metin kanalları, doğrudan mesajlar ve arkadaşlar
- Sunucuya yerleşik grup sesli ve görüntülü aramaları ile ekran paylaşımı
- Sesli notlar, dosya paylaşımı ve video mesajlar
- Uçtan uca şifrelenen ve hiçbir zaman saklanmayan **Whisper** sohbetleri
- Sağdan sola düzen desteğiyle İngilizce, Farsça, Arapça, Rusça ve Türkçe arayüzler
- Gömülü veritabanına sahip ve tek bir `config.toml` ile yapılandırılan tek bir Go ikili dosyası

## Tek paragrafta güven modeli

Cove **sunucuya güvenen** bir modelle çalışır. Mesajlar istemcide AES-256-GCM ile şifrelenir ve şifreli olarak saklanır, ancak kanal anahtarlarını sunucu oluşturur, sarar ve dağıtır. Bu ödünleşim çoklu cihazda oturum açmayı ve kurtarmayı basit tutar; aynı zamanda sunucu işletmecisinin ilke olarak mesajları okuyabileceği anlamına gelir. Sunucunuzu çalıştıran kişiye güvenmiyorsanız hassas konuşmalar için Whisper kullanın. Ayrıntılar için [Şifreleme modeli](../../security/encryption-model/) sayfasına bakın.

## Parçalar nasıl birleşir

| Parça | Ne yapar |
|---|---|
| Sunucu (`cove-server`) | REST API, WebSocket merkezi, WebRTC SFU, TURN, şifreli BadgerDB depolama |
| Web istemcisi | Statik dosyalar olarak sunulan React tek sayfalı uygulaması (Docker görüntüsü veya herhangi bir web sunucusu) |
| Masaüstü uygulaması | Windows, macOS ve Linux için web istemcisini saran Wails kabuğu |
| Android uygulaması | Yerel Kotlin istemcisi |

[Hızlı başlangıç](../quick-start/) ile devam edin.
