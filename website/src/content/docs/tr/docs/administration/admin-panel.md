---
title: Yönetici paneli
description: Cove sunucusunu web istemcisi üzerinden yönetmek için sahip ve yönetici araçları.
---

Sahipler ve yöneticiler, Ayarlar'da bir **Sunucu yöneticisi** sekmesi görür. Panel isteğe bağlıdır: yaptığı her şey `config.toml` düzenlenerek de yapılabilir.

## Kim görür

| Rol | Nasıl elde edilir | Yapabilecekleri |
|---|---|---|
| **Sahip** | Yeni bir sunucudaki ilk hesap ya da `admin.owner_username` ile kurtarma | Aşağıdakilerin tamamı, ayrıca yöneticileri yönetme, yedekler, sıfırlama, silme ve sahipliği devretme |
| **Yönetici** | Sahip tarafından verilir | Genel bakış, kayıt modu, davetler, hassas olmayan ayarlar, denetim günlüğü |
| Diğer herkes | | Hiçbir şey. Her `/api/admin/*` rotası 403 döndürür |

Roller her istekte sunucu tarafında kontrol edilir. Bir yöneticinin yetkisini almak anında geçerli olur.

## Neler yapabilir

- **Kayıt:** açık, yalnızca davetli ve kapalı modlar arasında geçiş yapın ve davet kodları oluşturun.
- **Ayarlar:** `config.toml` anahtarlarının beyaz listesini düzenleyin. Dosyadaki yorumlar korunur ve önceki dosyanın bir `.bak` kopyası tutulur. Sırlar asla gösterilmez. Ağ ve oturum güvenliği anahtarları yalnızca sahibe açıktır.
- **Denetim günlüğü:** son yönetici eylemleri.
- **Sunucu güncellemesi:** yeni bir sürüm çıktığında görün; sahip olarak tek tıkla yükleyin veya interneti olmayan bir sunucuda sürüm dosyasını yükleyin. Bir sürüm çıktığında yöneticiler de bilgilendirilir. Bkz. [Sunucu güncellemeleri](../updates/).
- **Sahip araçları:** şifreli bir yedek indirin, verileri sıfırlayın (sahip hesabını korur), sunucuyu silin, yönetici ekleyip çıkarın. Her biri sahip parolasını yeniden ister; sıfırlama ve silme ayrıca bir onay metninin yazılmasını gerektirir.

## Kayıp sahip girişini kurtarma

`config.toml` içinde `admin.owner_username = "name"` ayarlayın ve yeniden başlatın. Bkz. [Yedekleme ve geri yükleme](../../self-hosting/backups-restore/).
