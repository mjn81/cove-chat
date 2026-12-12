---
title: Yüklenen botlar
description: Kendi botunuzu .covebot dosyası olarak sunucunuza ekleyin, istediklerini inceleyip onaylayın, kimin kod kurabileceğini öğrenin, botu güncelleyin, kapatın ve kaldırın.
---

Yüklenen bot, [pazar yerinden](/docs/administration/bot-marketplace/) seçmek yerine kendi getirdiğiniz, `.covebot` dosyası olarak gelen bottur. Bir paket hazır kurallar, sunucunuzda yalıtılmış bir ortamda çalışan kod ya da ikisini birden içerebilir. Bot, BOT rozetli normal bir bot hesabı olarak görünür.

Bot yazmak istiyorsanız [Bot paketleri](/tr/docs/api/bot-packages/) sayfasına bakın.

## Kim ne yapabilir

| | Sahip | Yönetici | Moderatör |
| --- | --- | --- | --- |
| Bot listelerini ve günlükleri görmek | evet | evet | evet, salt okunur |
| İncelemek için dosya yüklemek | evet | evet | hayır |
| **Kurallardan** oluşan botu kurmak, güncellemek, ayarlamak | evet | evet | hayır |
| **Kod** içeren botu kurmak, güncellemek, ayarlamak | evet | evet | hayır |
| Botu kapatmak | evet | evet | evet |
| Botu açmak, kaldırmak | evet | evet | hayır |

Kod sunucunuzda çalıştığı için yalnızca sahip ve yöneticiler ekleyebilir. Kod içeren bir botu kurarken veya güncellerken, açarken ya da ayarlarını değiştirirken onlardan parola yeniden istenir. Bot kurmaya çalışan bir moderatör şunu görür: "Yalnızca sunucu yöneticileri bot kurabilir. Bir yöneticiye veya sunucu sahibine danışın."

## Açın

**Settings > Server admin > Settings** bölümünü açın ve **Yüklenen botlar** seçeneklerini bulun. Siz açana kadar kapalıdırlar.

| Ayar | Ne yapar |
| --- | --- |
| Yüklenen botlar açık | Ana anahtar. Kapatırsanız hiçbir şey silinmeden tüm yüklenen botlar durur. |
| Kod içeren yüklenen botlara izin ver | Kapalıysa yalnızca kural paketleri kabul edilir. Yalnızca sahip. |
| İmzalı paket iste | Aşağıdaki anahtarla imzalanmamış paketi reddeder. Yalnızca sahip. |
| Paket imza anahtarı | Güvendiğiniz ed25519 genel anahtarı (base64). Yalnızca sahip. |
| En büyük paket, en çok yüklenen bot | Boyut ve sayı sınırları. |
| Olay başına süre (botun kendi kodunun çalıştığı süre), bellek, dakikada olay, dakikada çalışma süresi, saklanan veri | Varsayılan değer ve bir botun isteyebileceği en yüksek değer. Bot, istediğini sizin üst sınırınıza kadar alır. |
| Dakikada web isteği, en uzun web isteği, en büyük web yanıtı, en büyük istek gövdesi | Botun web'den neler alabileceği. Belleği az olan bot üst sınırdan küçük bir yanıt alır, kalanını parça parça okur. |
| Olay başına en uzun toplam süre | Bir olayın web'i beklemek dahil en çok ne kadar sürebileceği. Yukarıdaki süre sınırı bu beklemeyi saymaz. |
| Bot kapatılmadan önceki çökme sayısı, sayma aralığı | Sürekli hata veren botu kapatan kural (varsayılan 10 dakikada 5 hata). |

## Bot kurma

1. **Settings > Server admin > Uploaded bots** sayfasını açıp **Bot yükle** düğmesine basın.
2. `.covebot` dosyasını pencereye bırakın ya da seçin. Sunucu, bir şey saklamadan önce dosyanın tamamını denetler. Dosya bozuk ya da güvensizse nedenini söyleyen sade bir mesaj görürsünüz.
3. İncelemeyi okuyun. Botun neler yapabileceğini listeler: hangi mesajları okur, ne gönderebilir, hangi sitelere bağlanabilir ve ne kadar veri saklayabilir. Mesaj okuyan bir bot, eklediğiniz sohbetlerdeki her mesajın metnini okuyabilir ve inceleme bunu söyler. Paketin imzalı olup olmadığı da yazar.
4. Ayarlarını doldurun, eklenecek grup sohbetlerini seçin ve **Kur** düğmesine basın. Kod içeren bir bot için parolanızla onaylarsınız.

Siz onaylamadan hiçbir şey çalışmaz. Sunucu tam olarak incelediğiniz dosyayı, tam olarak gördüğünüz izinlerle kurar.

## Botla ilgilenme

Çalışıp çalışmadığını, sürümünü, kullanımını (işlenen olaylar, hatalar, çalışma süresi, bellek, saklanan veri) ve günlüğünü görmek için listeden botu açın. Buradan şunları yapabilirsiniz:

- **Güncelle**: aynı botun daha yeni bir sürümünü yükleyin. Önceden onayladığınızdan fazlasını istiyorsa yeni öğeleri inceleyip yeniden onaylarsınız. Daha azını isteyen sürüm onay gerektirmez.
- **Kapat** ve **Aç**.
- **Ayarlarını** değiştirin. Jeton gibi gizli ayarlar bir daha gösterilmez; kayıtlı değeri korumak için boş bırakın.
- **Kaldır**: botu, sakladığı verileri, ayarlarını ve günlüğünü siler. Gönderdiği mesajlar sohbetlerde kalır.

## Bot kötü davrandığında

Her bot, olay başına süre sınırı, bellek sınırı ve dakikalık bütçesi olan yalıtılmış bir ortamda çalışır. Çok yavaş kalan ya da belleği yetmeyen bot yalnızca o olay için durdurulur. Süre sınırı yalnızca botun kendi kodunun çalıştığı süreyi sayar; bir web yanıtını (örneğin bir yapay zekâ hizmetini) beklemek sayılmaz, ancak olayın tamamı en uzun toplam sürenin (varsayılan 120 saniye) ardından kesilir. On dakika içinde beş kez başarısız olursa (iki sayı da değiştirilebilir) sunucu onu kapatır, günlüğüne bir satır yazar ve yöneticilere bildirim gönderir. Günlüğe bakın, düzeltilince yeniden açın.

## Yalıtılmış ortamın izin verdikleri

Bot kendi başına dosyalara, ortam değişkenlerine veya ağa erişemez. Yalnızca Cove'un sunduklarını kullanabilir: eklendiği sohbetlere mesaj göndermek, kendi verilerinden az bir miktar saklamak, zamanlayıcı kurmak ve onayladığınız sitelere HTTPS ile bağlanmak. Özel ya da yerel adreslere yapılan istekler, onaylı bir site için bile her zaman reddedilir.

Cove sohbetleri sunucuda şifrelenir ve anahtarları, diğer tüm botlarda olduğu gibi sunucu tutar. Yüklenen bot mesajları bir API botuyla aynı şekilde görür.

## Botu kimler bulabilir

Kurulan her bot varsayılan olarak **listelenir**. Listelenen botu sunucunun her üyesi (aramada) bulabilir, profilini açabilir ve doğrudan sohbette ona mesaj yazabilir. İnceleme penceresinde bunun için "Anyone on this server can find and message this bot" (Bu sunucudaki herkes bu botu bulabilir ve ona mesaj yazabilir) anahtarı vardır ve varsayılan olarak açıktır. Bot gizli kalacaksa kapatın.

- Sahip ve yöneticiler bunu sonradan botun ayrıntı sayfasından değiştirebilir. Moderatörler yalnızca görebilir.
- Bu ayar gelmeden önce kurulan botlar, bir yönetici tek tıkla açana kadar listelenmez. Bunun dışında onlar için hiçbir şey değişmez.
- Listelenmek, kanal yöneticilerinin botu bir sohbete eklemesine izin vermez. Bu hâlâ olağan kurallara bağlıdır: botun sahibi veya bir sunucu yöneticisi, ya da herkese açık bir bot.
- Kapalı bot hiçbir zaman listelenmez ve ona mesaj yazılamaz. Üyeler listelenmemiş botu "bulunamadı" olarak görür.
- Listeleme ve listeden çıkarma denetim günlüğüne yazılır (`bot.list` ve `bot.unlist`) ve bağlı uygulamalar hemen güncellenir.

## Denetim günlüğü

Yüklenen botun kurulması, güncellenmesi, ayarlarının değişmesi, açılıp kapatılması, listelenmesi ve kaldırılması [denetim günlüğüne](/tr/docs/administration/audit-and-retention/) yazılır.

Android henüz yüklenen botları yönetmiyor; web uygulamasını kullanın.
