---
title: Veritabanı ve dosya depolama
description: Veriler için BadgerDB ya da PostgreSQL'i, yüklemeler için yerel diski veya herhangi bir S3 uyumlu hizmeti seçin; ödünleşimler, şifreleme, geçiş ve yedeklemeler.
---

Cove iki tür veri tutar: kayıtlar (hesaplar, kanallar, mesajlar, ayarlar) bir **veritabanında**, yüklenen dosyalar ise **dosya depolamada**. İkisi de `config.toml` içinden seçilir. Varsayılanlar olan BadgerDB ve yerel disk kurulu bir şey gerektirmez ve bugüne kadarki her kurulumun kullandığı şey budur. Her Cove özelliği tüm kombinasyonlarda aynı şekilde çalışır.

## Seçim

| | BadgerDB (varsayılan) | PostgreSQL |
|---|---|---|
| Kurulum | Yok; sunucuya gömülü | Kendi çalıştırdığınız veya kiraladığınız bir PostgreSQL 14+ sunucusu |
| En uygun | Tek sunucu, küçük ve orta ölçekli topluluklar, internetten kopuk kurulumlar | Yönetilen veritabanları, `pg_dump` yedekleri, tek bir diski aşan veriler, hâlihazırda Postgres çalıştıran operasyon ekipleri |
| Yedekler | Dururken `data/db` dosyaları ya da yönetim paneli yedeği | `pg_dump`, anlık görüntüler, belirli bir zamana geri dönüş ya da yönetim paneli yedeği |
| Diskte şifreleme | Veritabanının tamamı Cove tarafından şifrelenir | Her değer Cove tarafından şifrelenir, anahtarlar değildir (aşağıya bakın) |

| | Yerel disk (varsayılan) | S3 uyumlu |
|---|---|---|
| Kurulum | Yok | AWS S3, MinIO, Ceph, Cloudflare R2, Garage ve benzeri üzerinde bir kova |
| En uygun | Tek sunucu | Büyük yüklemeler, birden fazla disk veya bölge, nesne deposu yedekleri ve yaşam döngüsü kuralları |
| İndirmeler | Cove sunar | Cove, Range desteğiyle sunar ya da önceden imzalanmış bir bağlantıya yönlendirir |

## Yapılandırma

```toml
[database]
driver = "badger"     # badger | postgres
path = "./data/db"    # badger
dsn = ""              # postgres; or COVE_DATABASE_DSN
max_conns = 20
schema = "public"

[storage]
backend = "local"     # local | s3
upload_dir = "./data/uploads"

[storage.s3]
endpoint = ""         # host[:port] or URL; empty means AWS
bucket = ""
region = ""
access_key = ""       # or COVE_S3_ACCESS_KEY
secret_key = ""       # or COVE_S3_SECRET_KEY
use_ssl = true
prefix = "cove/"
presign_downloads = false
sse = ""              # "" | "AES256"
```

Anahtarların tam listesi [yapılandırma başvurusundadır](../reference/).

Sırlar ortamdan gelebilir; ortam, dosyayı geçersiz kılar: `COVE_DATABASE_DSN`, `COVE_S3_ACCESS_KEY`, `COVE_S3_SECRET_KEY`. Cove asla bir DSN, parola veya anahtar günlüğe yazmaz.

Başlangıçta Cove ayarları kontrol eder ve bozuk bir sürücü, eksik bir DSN, erişilemeyen bir veritabanı ya da var olmayan bir kova durumunda açık bir mesajla başlamayı reddeder (kovayı asla kendisi oluşturmaz). Yapılandırılmış veritabanı **boş ama diğer arka planda Cove verisi olduğunda** da başlamayı reddeder; bu, `driver` değerini geçiş yapmadan değiştirdiğinizde olan şeydir ve mesaj migrate komutunu yazar. Yönetim genel bakışı sunucunun hangi veritabanı ve depolama üzerinde çalıştığını gösterir; `/readyz` ikisini de kontrol eder.

## Şifreleme

- **BadgerDB**: veritabanının tamamı sunucunun veri anahtarıyla diskte şifrelenir.
- **PostgreSQL**: Cove her **değeri** aynı veri anahtarı altında kendisi AES-256-GCM ile şifreler; değer başına rastgele bir nonce ve anahtar, kimlik doğrulamalı veri olarak bağlanır, böylece başka bir anahtara kopyalanan bir değerin şifresi çözülmez. Veri anahtarı, ana paroladan türetilen bir anahtarla sarmalanmış olarak veritabanında saklanır. **Anahtarlar düz metin kalır**: yalnızca kimlikleri ve yapıyı taşırlar (örneğin `m:<kanal kimliği>:<mesaj kimliği>`), asla mesaj metni, ad veya adres içermezler. Bu yüzden veritabanına okuma erişimi olan biri kayıtların var olduğunu ve birbirleriyle nasıl ilişkili olduğunu görebilir ama içeriklerini göremez. Bu üst veri sizin için hassassa disk şifrelemesini de kullanın ve veritabanı erişimini kısıtlayın.
- **S3**: yüklenen dosyalar gönderilmeden önce istemciler tarafından şifrelenir, dolayısıyla kova yalnızca şifreli metin içerir. `sse = "AES256"` ayrıca hizmetten nesneleri diskte şifrelemesini ister.

## S3 ayrıntıları

- Nesneler `<prefix><id>` olarak adlandırılır (rastgele bir dosya kimliği); kullanıcı tarafından verilen adlar asla kullanılmaz.
- `presign_downloads = false` iken Cove dosyaları kendisi akıtır ve Range ile koşullu istekleri destekler. `true` iken olağan oturum ve kanal üyeliği kontrolünü geçen bir üye, beş dakika geçerli önceden imzalanmış bir bağlantıya yönlendirilir; yönlendirme asla önbelleklenmez. İstemcilerin uç noktaya ulaşabilmesi gerekir.
- Video dönüştürme geçici bir yerel kopya kullanır; geçici hiçbir şey sunucular arasında paylaşılmaz.

## Mevcut bir sunucuyu geçirme

Önce sunucuyu durdurun. İki komut da kaynağı mevcut `config.toml` dosyanızdan okur ve onu asla değiştirmez.

**Veritabanı, BadgerDB'den PostgreSQL'e**

```bash
cove-server migrate-db --to postgres --dsn "postgres://cove:...@host:5432/cove?sslmode=require"
```

Ardından `config.toml` içinde `driver = "postgres"` ve DSN değerlerini ayarlayıp sunucuyu başlatın. Komut her kaydı akıtır, ardından sayıyı ve kaynak ile hedefteki tüm çiftlerin SHA-256 özetini kontrol eder ve farklıysa yüksek sesle başarısız olur. Tekrar çalıştırmak güvenlidir; yarıda kesildiyse son anahtardan devam etmek için `--resume` ile çalıştırın.

Tersi olan `cove-server migrate-db --to badger --path ./data/db`, `config.toml` içindeki PostgreSQL veritabanından okur.

**Dosyalar, yerel diskten S3'e**

```bash
cove-server migrate-files --to s3
```

Her blob'u kopyalar, boyutu ve SHA-256 değerini doğrular ve özgünleri korur; memnun kaldığınızda onları kendiniz silin. Ardından `backend = "s3"` ayarlayın. `--to local` geri kopyalar. Dosya kayıtlarının değişmesine gerek yoktur: blob'lar kimliklerine göre bulunur.

## Motor başına yedeklemeler

| Motor | Yönetim paneli yedeği (`.cove-backup`) | Diğer yedekler |
|---|---|---|
| BadgerDB | Badger akış biçimi | Sunucu dururken `data/db` kopyalayın |
| PostgreSQL | Taşınabilir biçim (`COVEKV1`, sağlama toplamlı) | `pg_dump` veya anlık görüntüler; değerler şifreli kalır |

Badger biçiminde bir yedek doğrudan bir PostgreSQL kurulumuna geri yüklenemez: önce bir BadgerDB kurulumunda geri yükleyin ve `migrate-db` çalıştırın. Bir PostgreSQL (taşınabilir) yedeği her iki motorda da geri yüklenir. Yüklenen dosyaların yedeklenmesi depolamanızın işidir: yerel disk için `rsync`, S3 için kova sürümleme veya `mc mirror`.

PostgreSQL ve MinIO içeren eksiksiz bir örnek `examples/docker-compose/cloud/` dizinindedir.
