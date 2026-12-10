---
title: Yükseltme
description: Bir Cove sunucusunu güvenli bir şekilde yeni bir sürüme taşıyın.
---

1. `data/` ve `config.toml` dosyalarını **yedekleyin** ([Yedekleme ve geri yükleme](../backups-restore/)).
2. Uyumluluğu bozan değişiklikler için [sürüm notlarını](https://github.com/cove-suite/cove-chat/releases) okuyun.
3. Sunucuyu değiştirin. İkili dosya kurulumu ayrıca **Yönetim > Genel bakış > Sunucu güncellemesi**'nden kendini güncelleyebilir, bkz. [Sunucu güncellemeleri](../../administration/updates/).
   - Docker: imaj etiketini değiştirin ve `docker compose pull && docker compose up -d` komutunu çalıştırın.
   - İkili dosya: servisi durdurun, çalıştırılabilir dosyayı değiştirin, yeniden başlatın.
4. İstemcileri güncelleyin. Web istemcisi imajı ile sunucu birlikte yükseltilmelidir.
5. Günlüklerde başlatma hatalarını kontrol edin, ardından oturum açın ve bir test mesajı gönderin.

## Geri alma

Sunucuyu durdurun, önceki ikili dosyayı veya imaj etiketini ve 1. adımda alınan `data/` yedeğini geri yükleyin. Daha eski bir sunucuyu, daha yeni bir sürümün zaten geçişini yaptığı veri üzerinde çalıştırmayın.

## Yeni yapılandırma anahtarları

Yeni sürümler `config.toml` dosyasına anahtarlar ekleyebilir. Eksik anahtarlar varsayılan değerleri kullanır, dolayısıyla dosyanız çalışmaya devam eder. Yükseltmeden sonra en yeni [başvuru](../../configuration/reference/) ile karşılaştırın.
