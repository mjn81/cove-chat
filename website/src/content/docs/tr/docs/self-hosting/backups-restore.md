---
title: Yedekleme ve geri yükleme
description: Neyin yedekleneceği, sahibin şifreli bir yedeği nasıl indireceği ve nasıl geri yükleneceği.
---

## Neyi yedeklemelisiniz

| Öğe | Neden |
|---|---|
| `data/` (veritabanı `data/db`, yüklemeler `data/uploads`) | Tüm sunucu durumu |
| `config.toml` | İlk başlatmada oluşturulan ana parolayı ve TURN sırrını içerir |
| PostgreSQL veritabanı (`database.driver = "postgres"` olduğunda) | Bir `pg_dump` alın; bkz. [Veritabanı ve dosya depolama](../../configuration/database-and-storage/) |
| S3 kovası (`storage.backend = "s3"` olduğunda) | Yüklenen dosyalar orada yaşar, `data/uploads` içinde değil |

:::danger
Ana parola olmadan veritabanının şifresi çözülemez. Bunu bir parola yöneticisinde, veri yedeklerinden ayrı bir yerde saklayın.
:::

## Yönetim paneli yedeği

Sunucu sahibi, *Sunucu yöneticisi* sekmesinden **şifreli bir yedek** indirebilir. Sahibin parolasını ve sizin seçtiğiniz bir yedek parolasını ister. Dosya `.cove-backup` uzantısıyla biter.

BadgerDB'de dosya Badger'ın akış biçimini içerir; PostgreSQL'de taşınabilir, sağlama toplamlı bir biçim içerir. Bir PostgreSQL yedeği her iki motor üzerinde de geri yüklenebilir. Bir Badger yedeği doğrudan bir PostgreSQL kurulumuna geri yüklenemez: önce bir BadgerDB kurulumunda geri yükleyin ve `cove-server migrate-db --to postgres` komutunu çalıştırın. Yedek yalnızca kayıtları içerir; yüklenen dosyalar ayrıca yedeklenir (disk veya kova).

## Geri yükleme

Sunucuyu durdurun, ardından boş bir veri dizinine geri yükleyin:

```bash
COVE_BACKUP_PASSPHRASE='your passphrase' ./cove-server restore file.cove-backup
```

Veritabanında zaten veri varsa komut çalışmayı reddeder. Yedeği mevcut veriyle birleştirmek için `--force` ekleyin.

## Dosya düzeyinde yedeklemeler

Disk anlık görüntüleri veya `rsync` için, BadgerDB dosyalarının tutarlı kalması amacıyla sunucuyu durdurun (ya da dosya sistemini atomik olarak anlık görüntüleyin).

## Kayıp sahip girişi

`config.toml` içindeki `admin.owner_username` değerini mevcut bir kullanıcı adına ayarlayın ve yeniden başlatın. Bu hesap sahip olur, önceki sahip ise yönetici olur.
