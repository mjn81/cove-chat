---
title: Kümeleme
description: Birden fazla Cove sunucusunu tek bir adres arkasında, ortak Redis, PostgreSQL ve S3 depolamayla çalıştırın.
---

Birden fazla Cove sunucusu (düğüm), bir yük dengeleyici arkasında tek bir topluluğa hizmet verebilir. Farklı düğümlerdeki kişiler tek bir sunucudaymış gibi sohbet eder, birbirlerini çevrimiçi görür ve birbirlerini arar; istemcilerde hiçbir değişiklik gerekmez.

Hâlâ varsayılan tek sunucudur. `cluster.redis_url` tanımlı olmadığında Cove hiçbir zaman Redis'e bağlanmaz ve bu sayfadaki hiçbir şey geçerli olmaz.

## Neyiniz olmalı

| Parça | Gereksinim |
|---|---|
| Cove | Aynı sürüme sahip, kümelemeyi içeren en az iki sunucu |
| PostgreSQL | Tüm düğümler için tek bir veritabanı (`database.driver = "postgres"`) |
| Nesne depolama | Tüm düğümler için tek bir S3 uyumlu kova (`storage.backend = "s3"`) |
| Redis | Tüm düğümlerin ulaşabildiği tek bir sunucu ya da tek bir yönetilen uç nokta. Redis Cluster (parçalı mod) desteklenmez |
| Ana parola | Her düğümde aynı değer |
| Yük dengeleyici | WebSocket'leri geçiren ve `/readyz` kontrolü yapan |
| Saatler | Eşzamanlanmış (NTP), çünkü farklı düğümlerden gelen mesajlar zamana göre sıralanır |

`redis_url` tanımlıyken veritabanı veya depolama düğümün kendisine yerelse bir düğüm başlamayı reddeder. Bu modda ana parolayı da asla kendisi üretmez.

Mevcut bir sunucuyu PostgreSQL ve S3'e taşımak için kümelemeyi açmadan önce `cove-server migrate-db` ve `cove-server migrate-files` komutlarını kullanın (bkz. [Veritabanı ve dosya depolama](../../configuration/database-and-storage/)).

## Yapılandırma

```toml title="config.toml (every node)"
[database]
driver = "postgres"

[storage]
backend = "s3"

[cluster]
redis_url = "redis://:password@redis.internal:6379/0"   # rediss:// for TLS
# node_id = "node1"   # unique per node; the host name by default
```

`COVE_REDIS_URL`, `redis_url` değerini geçersiz kılar ve Redis parolasının dosya dışında kalmasını sağlar. Her düğüme `node_id` ve (aynı makineyi paylaşıyorlarsa) bağlantı noktaları dışında aynı ayarları verin.

Redis'in anahtarları dışarı atmaması gerekir (`maxmemory-policy noeviction`, Redis varsayılanı): kiralar ve hız sınırı sayaçları orada yaşar. İçindeki hiçbir şeyin diske kaydedilmesi gerekmez.

## Hazır kurulumlar

- **Docker Compose:** [`examples/docker-compose/cluster`](https://github.com/cove-suite/cove-chat/tree/main/examples/docker-compose/cluster)
  iki düğüm, PostgreSQL 17, Redis, SeaweedFS ve Caddy çalıştırır.
- **Kubernetes:** [`deploy/helm/cove`](https://github.com/cove-suite/cove-chat/tree/main/deploy/helm/cove) sunucu ve web istemcisi için
  temel bir Helm grafiğidir. PostgreSQL, Redis ve kovayı siz sağlarsınız. Arama medyasının düğümlere ulaşabilmesi için
  sunucu pod'ları ana makine ağını kullanır ve her makinede bir pod çalışır.

Yük dengeleyici arkasında `server.trust_proxy_headers = true` değerini yalnızca düğümlere doğrudan ulaşılamıyorsa ayarlayın ve dengeleyicinin `X-Real-IP` değerini üzerine yazmasını, kendisi set etmediğinde `CF-Connecting-IP` değerini kaldırmasını sağlayın. Yapışkan oturumlara (sticky session) gerek yoktur.

## Neyin paylaşıldığı

- **Canlı olaylar** (mesajlar, çevrimiçi durum, okundu bilgisi, aramalar, bot olayları) düğümler arasında Redis
  publish/subscribe üzerinden dolaşır. Cove bunları ana paroladan türetilen bir anahtarla şifreler, dolayısıyla Redis'i
  okuyabilen biri hiçbir mesaj metnini veya token göremez. Whisper mesajları yalnızca publish/subscribe üzerinden geçer
  ve orada asla saklanmaz.
- **Oturum açma işlemleri** her düğümde çalışır. Çıkış yapmak, bir cihazı sonlandırmak veya parola değiştirmek her yerde geçerli olur.
- **Hız sınırları ve giriş kilitlemeleri** denemeleri tüm düğümler üzerinde sayar.
- **Yönetim panelinde yapılan ayar değişiklikleri** veritabanında saklanır ve her düğüme aynı anda uygulanır. Sunucu bir
  kümede çalıştığı sürece bunlar `config.toml` değerini geçersiz kılar. Kümeden ayrılırsanız `config.toml` yeniden geçerli
  olur, bu yüzden önce o değişiklikleri dosyaya kopyalayın.
- **Arka plan işleri** (mesaj saklama, temizlik, güncelleme duyuruları) tek bir düğümde, lider düğümde çalışır. Lider durduğunda
  başka bir düğüm görevi devralır.

## Aramalar

Bir aramanın medyası tek bir düğümde kalır. Başka yerden bağlanan kişiler ona aktarılır ve istemcileri o düğümün medya adresini alır. Bu yüzden arama barındıran her düğümün kendi erişilebilir UDP adresine ihtiyacı vardır:

- `voice.mode = "webrtc"` ile her düğüme kendi `voice.public_ip` değerini verin (veya `auto` bırakın) ve UDP bağlantı noktası aralığını ve TURN bağlantı noktasını açın. Aynı makinedeki düğümler farklı aralıklar ve TURN bağlantı noktaları kullanmalıdır. `cluster.media = false` olan bir düğüm arama barındırmaz ve yalnızca sinyalleşmelerini aktarır.
- `voice.mode = "raw_udp"` ile istemciler medyayı sunucu için kullandıkları adrese gönderir, bu yüzden **tam olarak bir** düğüm arama barındırabilir: diğer tüm düğümlerde `cluster.media = false` ayarlayın, tüm düğümlere aynı `server.udp_port` değerini verin ve genel adresten o UDP bağlantı noktasını medya düğümüne yönlendirin. O düğüm durursa aramalar geri gelene kadar kullanılamaz.

Arama barındıran düğüm temiz bir şekilde durursa aramaları sona erer ve hemen yeniden katılabilir. Çökerse yaklaşık 15 saniye sonra başka bir düğümde yeniden katılabilirler. Her iki durumda da aramadaki kişilerin yeniden katılması gerekir.

## Redis'e ulaşılamadığında

- `/readyz`, Redis'i kaybeden düğümlerde 503 döndürür, böylece yük dengeleyici onlara yeni istek göndermeyi bırakır. Tek bir ortak Redis varsa bu hepsi için geçerlidir.
- Zaten açık bağlantılar açık kalır, ancak olaylar yalnızca aynı düğümdeki kişilere ulaşır. Mesajlar saklanır ve bir istemci geçmişi yeniden yüklediğinde görünür.
- Hız sınırları ve kilitlemeler her düğüm tarafından kendi başına uygulanmaya devam eder.
- Devam eden aramalar sürer; yeni arama başlatılamaz.
- Yalnızca bir düğüm Redis'i kaybederse, kendi aramalarını sürdürürken diğerleri onu kaybolmuş sayar: başka bir yerdeki biri aynı kanalda ikinci bir arama başlatabilir ve düğüm yeniden bağlanıp kendi aramasını sonlandıran kadar ikisi ayrı kalır.
- Oturum kapatma isteği her düğümün API'si tarafından anında reddedilir, ancak başka bir düğümde açık bir soket 30 saniye içinde kapanır.

Düğümler kendi kendilerine yeniden bağlanır ve yeniden abone olurlar.

## Sınırlar

- Geri yükleme, sıfırlama, sunucuyu silme, kendini güncelleme, güncelleme yükleme ve yönetim panelinden yeniden başlatma reddedilir. Düğmeler yine de gösterilir. Bunları dağıtımınız üzerinden yapın ya da bu işlevler için `redis_url` tanımlanmamış tek düğümlü bir sunucu çalıştırın. Yedeklemeler her düğümde çalışır.
- Yeniden başlatma gerektiren ayarlar panelden değiştirilemez. `config.toml` dosyasını her düğümde düzenleyin ve onları yeniden başlatın.
- Bir düğüm çöktükten sonra kullanıcıları yaklaşık yarım dakikaya kadar çevrimiçi görünür.
- Tüm düğümleri aynı sürümle değiştirerek güncelleyin. Karışık sürümleri çalışır durumda bırakmayın.
- Tüm düğümleri birlikte yükseltin: önce bütün düğümleri durdurun, yükseltin, sonra başlatın. Bu sürüm, üyelik satırlarının yanında kanal başına bir üye dizini tutar ve ilk açılan düğüm bunu bir kez oluşturur. Eski sürümde çalışmaya devam eden bir düğüm dizin kaydı olmadan üye ekler; yeni düğümler bu üyeleri görmez (mesajları, bot olaylarını ve üye listelerini kaçırırlar). Dizini elle yeniden oluşturan bir komut yoktur; dizin eksik kalırsa bir yedeği geri yüklemek onu yeniden oluşturur.
- Yeniden denemeyi bekleyen webhook teslimatları, onları kuyruğa alan düğüm tarafından tutulur ve düğüm durursa kaybolur; tek sunucudaki gibi.
- Tek Redis ve tek PostgreSQL: bunların erişilebilirliği kümenin erişilebilirliğidir. Bu yeterli değilse yönetilen veya kopyalanmış servisler kullanın.
- Redis'in olayları düşürmemesi, tekrarlamaması ve sıralarını bozmaması beklenir. Şifreleme içeriklerini gizler ama Redis'e yazma erişimi olan birinin bir olayı yeniden oynatmasını engelleyemez. Bunu parola, özel ağ ve makineler arası TLS ile koruyun.
- Bu federasyon değildir: tüm düğümler tek veritabanlı tek bir sunucudur.
