---
title: Yönetici paneli
description: Cove sunucusunu web istemcisi üzerinden yönetmek için sahip, yönetici ve moderatör araçları.
---

Sahipler, yöneticiler ve moderatörler, Ayarlar'da bir **Sunucu yöneticisi** sekmesi görür. Panel isteğe bağlıdır: yaptığı her şey `config.toml` düzenlenerek de yapılabilir.

## Kim görür

| Rol | Nasıl elde edilir | Yapabilecekleri |
|---|---|---|
| **Sahip** | Yeni bir sunucudaki ilk hesap ya da `admin.owner_username` ile kurtarma | Aşağıdakilerin tamamı, ayrıca yöneticileri yönetme, yedekler, sıfırlama, silme ve sahipliği devretme |
| **Yönetici** | Sahip tarafından verilir | Moderatörün yapabildiği her şey, ayrıca her türlü botu kurma ve yönetme, bot ayarları, moderatör atama ve alma |
| **Moderatör** | Sahip ya da yönetici tarafından verilir | Genel bakış, kayıt modu, davetler, hassas olmayan ayarlar, denetim günlüğü. Bot listelerini salt okunur görür ve sorunlu yüklenmiş bir botu kapatabilir |
| Diğer herkes | | Hiçbir şey. Her `/api/admin/*` rotası 403 döndürür |

Roller her istekte sunucu tarafında kontrol edilir. Rol değişikliği anında geçerli olur. Sahip rolleri **Sunucu yöneticisi > Takım** bölümünden yönetir; orada personel rolleriyle listelenir. Yöneticiler moderatör atayıp alabilir, ancak yönetici ya da sahip atayamaz.

| Eylem | Üye | Moderatör | Yönetici | Sahip |
|---|---|---|---|---|
| Yönetici panelini kullanmak | hayır | evet | evet | evet |
| Kayıt, davetler, hassas olmayan ayarlar, denetim günlüğü | hayır | evet | evet | evet |
| Botları görmek (salt okunur) ve yüklenmiş botu kapatmak | hayır | evet | evet | evet |
| Bot kurmak, güncellemek, ayarlamak, kaldırmak ve oluşturmak, bot ayarları | hayır | hayır | evet | evet |
| Moderatör atamak veya almak | hayır | hayır | evet | evet |
| Yönetici atamak veya almak, sahipliği devretmek | hayır | hayır | hayır | evet |
| Yedek, geri yükleme, sıfırlama, silme, güncelleme ve yeniden başlatma, yalnızca sahibe açık ayarlar, sunucu duyuruları | hayır | hayır | hayır | evet |

## Yükseltmeden sonra

Moderatörlerin getirildiği sürüme yükselttikten sonraki ilk başlatmada mevcut tüm yöneticiler moderatör olur. Bu tam olarak bir kez olur; sonradan yapılan terfiler asla geri alınmaz. Ardından sahip, bot kurması gereken kişileri **Sunucu yöneticisi > Takım** bölümünden yeniden yönetici yapar. Denetim günlüğü bu değişikliği `roles.migrated` adlı bir sistem olayı olarak kaydeder. Sahiplik devredildiğinde eski sahip yönetici olur.

## Neler yapabilir

- **Kayıt:** açık, yalnızca davetli ve kapalı modlar arasında geçiş yapın ve davet kodları oluşturun.
- **Ayarlar:** `config.toml` anahtarlarının beyaz listesini düzenleyin. Dosyadaki yorumlar korunur ve önceki dosyanın bir `.bak` kopyası tutulur. Sırlar asla gösterilmez. Ağ ve oturum güvenliği anahtarları yalnızca sahibe açıktır.
- **Denetim günlüğü:** son yönetici eylemleri.
- **Sunucu güncellemesi:** yeni bir sürüm çıktığında görün; sahip olarak tek tıkla yükleyin veya interneti olmayan bir sunucuda sürüm dosyasını yükleyin. Bir sürüm çıktığında yöneticiler ve moderatörler de bilgilendirilir. Bkz. [Sunucu güncellemeleri](../updates/).
- **Sahip araçları:** şifreli bir yedek indirin, verileri sıfırlayın (sahip hesabını korur), sunucuyu silin, yönetici ve moderatör ekleyip çıkarın. Her biri sahip parolasını yeniden ister; sıfırlama ve silme ayrıca bir onay metninin yazılmasını gerektirir.

## Kayıp sahip girişini kurtarma

`config.toml` içinde `admin.owner_username = "name"` ayarlayın ve yeniden başlatın. Bkz. [Yedekleme ve geri yükleme](../../self-hosting/backups-restore/).
