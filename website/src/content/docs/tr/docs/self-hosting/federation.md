---
title: Federasyon
description: Cove sunucunuzdaki kişilerin diğer Cove sunucularındaki kişilerle doğrudan mesajlarda ve paylaşılan kanallarda konuşabilmesini, izin listesi ve imzalı isteklerle sağlayın.
---

Federasyon, sizin sunucunuzdaki bir kişinin başka Cove sunucularındaki kişilerle doğrudan mesajlarda ve paylaşılan kanallarda konuşabilmesini sağlar. Bu kişiler `name@server` biçiminde yazılır, örneğin `aya@chat.partner.edu.tr` (baştaki `@` de kabul edilir). Her sunucu kendi hesaplarını, veritabanını ve ana parolasını tutar.

Bu özellik **varsayılan olarak kapalıdır**. Kapalıyken Cove hiçbir federasyon anahtarı üretmez, hiçbir federasyon isteğini yanıtlamaz (federasyon adreslerine ya da sunucu belgesine gelen isteğe `federation_disabled` gerekçesiyle 404 döner; böylece size ulaşmaya çalışan sunucu günlerce yeniden denemek yerine hemen vazgeçer; bu, sunucunun Cove federasyonunu bildiğini açığa çıkarır) ve başka hiçbir sunucuyla bağlantı kurmaz.

## Sunucular arasında ne geçer

- Sunucunuzdaki bir kişi ile diğer sunucudaki bir kişi arasındaki **doğrudan mesajlar**: metin, dosya, sesli ve görüntülü mesajlar, düzenlemeler ve silmelerle birlikte.
- **Paylaşılan kanallar**: içinde başka sunuculardan kişilerin bulunduğu bir grup kanalı, aynı mesaj türleriyle.
- Birbirine yazan kişilerin **profilleri**: ad, profil fotoğrafı, durum satırı ve banner rengi.

Başka hiçbir şey geçmez. Aramalar, Whisper, botlar, çıkartmalar ve arkadaşlık istekleri tek bir sunucunun içinde kalır. Whisper asla başka bir sunucuya gönderilmez, böylece uçtan uca şifreli aramalar ve mesajlar yalnızca onlara katılan cihazlar arasında kalır.

Web, masaüstü ve Android uygulamaları `name@server` adresine yazabilir. Başka bir sunucudan birini bir kanala eklemek web veya masaüstü uygulamasından yapılır.

## Federasyonlu kanallar

Bir kanalın oluşturulduğu sunucu onun **ana sunucusudur**. Üye listesini, rolleri, kanal anahtarını ve saklama süresini ana sunucu tutar. Bir kanalı paylaşmak için kanalın bir yöneticisi **Kanal ayarları**'nı açar, **Üye ekle** altına `name@server` yazar ve kişiyi seçer. Kanalın başlığı artık kaç sunucuyla paylaşıldığını gösterir.

Diğer sunucu, üyesi için kanalın bir **aynasını** oluşturur: aynı ad, o andan sonraki aynı mesajlar ve başlıkta ana sunucunun alan adı. Aynanın bir üyesinin yazdığı ana sunucuya gider; ana sunucu onu saklar, sıraya koyar ve kanalda üyesi olan diğer her sunucuya iletir.

- Başka bir sunucudan gelen üye her zaman sıradan bir üyedir. Yönetici yapılamaz, kişi ekleyemez ve kanalla ilgili hiçbir şeyi değiştiremez.
- İstediği zaman **ayrılabilir**. Ana sunucunun yöneticileri onu çıkarabilir. Üyelik bitince yalnızca o üyenin aynası kapanır; sunucusundaki diğer üyelerinki açık kalır.
- Kişi davet edeni engellemişse, yalnızca arkadaşlarından ya da kimseden mesaj kabul etmiyorsa veya sunucunuzun 50 kanalına zaten üyeyse davet reddedilir. Üyelik geri alınır ve kanal yöneticilerine haber verilir.
- Her kanalda olduğu gibi paylaşılan kanalda da birini engellemek, onun orada yazdıklarını gizlemez.
- Ana sunucunun saklama süresi, her sunucunun kendi kuralları içinde aynalara da uygulanır; ana sunucunun sildiği ya da temizlediği bir mesaj her aynadan silinir.
- İçinde bot olan bir kanal paylaşılamaz ve paylaşılan bir kanala bot eklenemez.
- Üçüncü bir sunucunun üyeleri, ana sunucunun beyanına dayanarak `ad@kendi-sunucusu` biçiminde gösterilir. Sunucunuz bunu onların sunucusuyla doğrulamamıştır, bu yüzden o kayıttan onlara doğrudan mesaj gönderilemez; bunun yerine adreslerini aratın.

## Neyiniz olmalı

| Parça | Gereksinim |
|---|---|
| Alan adı | Sunucunuz için genel bir ad (`server.domain`), IP adresi veya `localhost` olamaz |
| Sertifika | O alan adı için herkese açık, güvenilir bir TLS sertifikası. Cove sistemin güvenilen sertifika otoritelerini kullanır ve özel bir sertifika için ayarı yoktur |
| Proxy | `/api/*` ve `/ws` yanında `/fed/*` ve `/.well-known/cove/*` yollarını da sunucuya iletir (bkz. [Ters proxy ve TLS](../reverse-proxy-tls/)) |
| Dışarı erişim | Sunucu diğer sunuculara HTTPS üzerinden bağlanır (443 bağlantı noktası veya adresteki bağlantı noktası) |
| Saatler | Eşzamanlanmış (NTP): beş dakikadan eski ya da ileride olan istekler reddedilir |

Federasyon açıkken genel bir alan adı yoksa Cove başlamayı reddeder.

## Yapılandırma

```toml title="config.toml"
[federation]
enabled = true
mode = "allowlist"              # only the servers in `allow`; "open" allows every server not in `deny`
allow = ["chat.partner.edu.tr"]
deny = []
```

İki sunucu da birbirine izin vermelidir. `mode = "allowlist"` ile `allow` listesinde olmayan bir sunucuya hiçbir şey gönderilmez ve ondan hiçbir şey kabul edilmez.

| Anahtar | Anlamı |
|---|---|
| `enabled` | Federasyonu açar. Kapalıyken: anahtar yok, rota yok, bağlantı yok |
| `mode` | `allowlist` (varsayılan) veya `open` |
| `allow` | `allowlist` modunda federasyon yaptığınız sunucular. Bir alt alan adı ayrı olarak listelenmelidir |
| `deny` | Her iki modda da asla federasyon yapılmayan sunucular |
| `domain` | Diğer sunucuların sizi tanıdığı ad. Varsayılan: `server.domain`. Başkaları bunu bir kez öğrendikten sonra değiştirmeyin |
| `api_url` | Diğer sunucuların size ulaştığı adres. Varsayılan: `https://<domain>`. Sunucusu alan adınız ya da bir alt alan adı olmalıdır |
| `allow_private_networks` | Diğer sunucuların özel adreslere çözülmesine izin verir; tek bir kuruluşun ağı içindeki sunucular içindir. Döngü geri dönüşü ve bağlantı-yerel adresleri yine de reddedilir |
| `client_cert_file`, `client_key_file` | Karşılıklı TLS isteyen diğer sunuculara gösterilen isteğe bağlı sertifika ve anahtar (PEM, `config.toml` konumuna göre) |

`enabled`, `mode`, `allow` ve `deny` canlı olarak **Yönetim > Ayarlar > Federasyon** üzerinden değiştirilebilir (yalnızca sahip). Diğer anahtarlar dosyada ayarlanır ve yeniden başlatma gerektirir. Federasyon eylemleri [denetim günlüğüne](../../administration/audit-and-retention/) yazılır; reddedilen istekler de yazılır (her sunucu ve neden için en fazla on dakikada bir kayıt).

Sunucunuz anahtarını yayınlıyor mu diye kontrol etmek için:

```sh
curl https://chat.example.org/.well-known/cove/server
```

## Yönetim paneli

**Yönetim > Federasyon**, sizinkinin konuştuğu her sunucuyu gösterir: durumu, anahtar kimliği, sürümü, son iletişim, son hata ve kaç mesajın onu beklediği.

- **Duraklat**, o sunucuyla tüm alışverişi anında durdurur. Ona gönderilecek mesajlar bekler ve devam ettirildiğinde gönderilir.
- **Kaldır**, anahtarını da unutur ve ona bekleyen mesajlardan vazgeçer. Kaldırılan bir sunucu devam ettirilene kadar reddedilir ve anahtarı bir sonraki temasta yeniden sabitlenir.
- **Devam ettir** ve **yeni bir anahtarı kabul et** için sahip ve parolası gerekir.

Sahip ayrıca **Yönetim > Ayarlar > Federasyon** altında `enabled`, `mode`, `allow` ve `deny` değerlerini değiştirebilir. Duraklatma ve kaldırma anında, bir kümedeki her sunucuda geçerli olur.

## Sunucular birbirine nasıl güvenir

- Federasyon ilk kez açıldığında her sunucu iki anahtar üretir: biri istekleri imzalamak, diğeri konuşma anahtarlarını sarmalamak için. Bunlar ana parola ile şifrelenmiş olarak saklanır. Ana parolayı kaybetmek ya da sunucuyu sıfırlamak yeni bir anahtar demektir ve federasyon yaptığınız her sunucunun onu kabul etmesi gerekir.
- `/.well-known/cove/server` belgesi herkese açıktır. Alan adını, adresi, genel anahtarları ve Cove sürümünü gösterir.
- Sunucunuz bir alan adıyla ilk temasta o belgeyi TLS üzerinden okur ve genel anahtarı sabitler. Bu, SSH'deki gibi ilk kullanımda güven (trust on first use) yöntemidir; anahtarın o alana ait olduğunu kanıtlayan, alan adının sertifika otoritesidir.
- Bir sunucu daha sonra farklı bir anahtar sunarsa, bir sahip yeni anahtarı kabul edene kadar onunla hiçbir alışveriş yapılmaz.
- Sunucular arasındaki her istek imzalanır (HTTP Message Signatures, RFC 9421). İmza; yöntemi, yolu, tarihi, gövdenin özetini ve adı geçen sunucuyu kapsar. Beş dakikadan eski ya da ileride olan, başka bir sunucu için imzalanmış veya daha önce görülmüş bir istek reddedilir.
- Bir sunucu yalnızca kendi alan adının kişileri adına, yalnızca kendi kişilerinin yer aldığı konuşmaların içinde hareket edebilir ve yalnızca kendi kişilerinin gönderdiklerini düzenleyip silebilir. Bir isteğin göndericisi hakkında söylediği her şey yok sayılır; imzalama anahtarı belirleyicidir.

İzin verdiğiniz bir sunucuya, kullanıcılarının kim olduğunu doğru söylediği için güvenirsiniz.

### Karşılıklı TLS (isteğe bağlı)

Bir sunucuyu tanıtan şey imzalı isteklerdir; istemci sertifikası ağın ucunda ikinci bir denetim ekler. Sertifika
sunmak için `client_cert_file` ve `client_key_file` ayarlarını yapın. Diğerlerinden sertifika istemek için ters
vekil sunucunuzu `/fed/*` yolunda istemci sertifikalarını eşlerinizin sertifika yetkililerine göre doğrulayacak
şekilde yapılandırın: Cove gelen sertifikaları kendisi denetlemez. `/.well-known/cove/server` ve kendi
kullanıcılarınızın bağlantıları sertifikasız erişilebilir kalmalıdır.

## Karşı sunucunun işletmecisi neyi okuyabilir

Cove'un mesajları, sunucunun elinde tuttuğu bir konuşma anahtarıyla hem saklanırken hem de aktarım sırasında şifrelenir. Bu durum sunucular arasında da değişmez: konuşmayı başlatan sunucu anahtarı üretir ve diğerine, ona göre sarmalanmış olarak gönderir. Dolayısıyla:

- **Her iki sunucunun işletmecisi de kullanıcıları arasındaki doğrudan mesajları ve içlerinde gönderilen dosyaları okuyabilir**, bugün tek bir sunucunun işletmecisinin okuyabildiği gibi. Okuyamadıkları tek mesaj biçimi Whisper'dır.
- Her iki sunucu da **kimin kimle, ne zaman konuştuğunu** öğrenir; düzenlemeleri ve silmeleri görür.
- Sunucunuz karşı tarafa konuşmadaki kullanıcınızın **profilini** verir. Diğer kullanıcılarınız hakkında isimle sorulan soruları da yanıtlar, ancak yalnızca herkesin kendisine doğrudan mesaj göndermesine izin veren kişiler için. Yalnızca arkadaşlardan ya da kimseyle mesajlaşmaya izin vermeyen birine başka bir sunucudan yazılamaz ve o kişinin profili verilmez.
- **Dosyalar karşı sunucuya kopyalanır.** Onun depolama sınırları, saklama ve yedekleme kuralları kendi kopyasına uygulanır.

Paylaşılan bir kanalda, **içinde üyesi olan her sunucunun işletmecisi kanalı** o üyenin katıldığı andan itibaren, üçüncü sunuculardaki kişilerin yazdıkları dahil okuyabilir; kanalın adını, açıklamasını ve üye adlarını da görür. Kimin ne yazdığını doğru söyleyeceği konusunda ana sunucuya güvenirsiniz.

Doğrudan mesajların her işletmeciden özel kalması gerekiyorsa onlar için Whisper kullanın.

## Teslimat

Başka bir sunucuya giden mesaj ne kadar yol aldığını gösterir:

- **Beklemede**: karşı sunucu henüz kabul etmedi. Mesaj saklanır, büyüyen gecikmelerle yedi güne kadar yeniden gönderilir.
- **Teslim edildi**: karşı sunucu sakladı. Kişinin okuyup okumadığı hakkında bir şey söylemez.
- **Başarısız**, bir gerekçeyle: kişi göndereni engellemiş, mesajı kabul etmiyor, sunucu kaldırılmış ya da mesaj çok uzun beklemiş.

Karşı sunucunun kapalı olması, kullanıcılarınızın göndermesini hiçbir zaman engellemez. Bir mesaj ile sonraki düzenlemeleri ve silmeleri her zaman sırayla ulaşır ve asla iki kez ulaşmaz.

## Sınırlar

- Engelleme sunucular arasında çalışır: sunucunuz kullanıcınızın engellediği bir kişiden gelen her şeyi reddeder.
- Diğer sunuculardaki kişiler her zaman çevrimdışı görünür. Çevrimiçi durumu, yazıyor bilgisi ve okundu bilgileri paylaşılmaz.
- Konuşmayı silmek yalnızca "sizin için" seçeneğini sunar. Karşı sunucu kendi kopyasını tutar.
- Diğer bir sunucudaki kişi sizin sunucunuza oturum açamaz, arkadaş olamaz ve kendisiyle paylaşılan bir kanalda sıradan üyeden fazlası olamaz. Davet bağlantısıyla kanala katılamaz.
- Saklama ayarlarınız, sunucunuzdaki kopyalara uygulanır. Doğrudan mesajda bir sunucuda eski mesajların temizlenmesi diğerindekini silmez; bir mesajı silmek ise siler. Paylaşılan kanal, yukarıda anlatıldığı gibi ana sunucusunu izler.
- Bir kanalın aynası yalnızca üyesi katıldıktan sonra gönderilenleri tutar.
- Federasyon açıldıktan sonra yeni kullanıcı adları `@` içeremez. İçeren mevcut kullanıcılar basitçe diğer sunuculardan yazılamaz; federasyon başladığında günlük kaç tane olduğunu söyler.
- Dosyalar kendi yükleme sınırlarınıza kadar kabul edilir. Tek bir sunucudan en fazla 10.000 hesap hatırlanır.
- Federasyon her an kapatılabilir. Kapatıldığında diğer bir sunucuyla yapılan konuşmada gönderim reddedilir ve hâlâ bekleyenler tekrar açıldığında gönderilir.
- Her iki kişi de ilk mesaj gelmeden önce konuşmayı yaklaşık aynı anda açarsa iki konuşma görünebilir. Hangisine yazılsa çalışır.
- Sunucu, bir mesajı kaydetmesi ile kuyruğa alması arasındaki anda durursa o mesaj düzenlenene ya da silinene kadar "beklemede" kalır.
- `open` modda her sunucu federasyon teklif edebilir. Her bilinmeyen sunucu, sunucunuzun belgesini bir kez okumasına neden olur. Bir nedeniniz yoksa `mode` değerini `allowlist` bırakın.

## Hazır kurulum

[`examples/docker-compose/federation`](https://github.com/cove-suite/cove-chat/tree/main/examples/docker-compose/federation)
tek bir makinede Caddy arkasında `a.fed.test` ve `b.fed.test` adlı iki sunucu çalıştırır. Bu bir gösterimdir: adları ve
sertifikaları yalnızca Docker'ın içinde var olduğu için `allow_private_networks = true` ayarlar. İnternetteki bir sunucunun
hiçbirine ihtiyacı yoktur.

Federasyon [kümeleme](../clustering/) ile birlikte çalışır: düğümler tek bir sunucu gibi davranır, herhangi biri alır ve biri teslim eder.
