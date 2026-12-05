---
title: Kayıt ve davetler
description: Sunucunuzda kimin hesap oluşturabileceğini kontrol edin.
---

`[registration]` bölümü başlangıç ilkesini belirler. Yöneticiler bunu yönetici panelinden canlı olarak değiştirebilir.

| `registration.mode` | Kim kaydolabilir |
|---|---|
| `open` | Sunucuya ulaşabilen herkes |
| `invite_only` | Yalnızca geçerli bir davet kodu olan kişiler |
| `closed` | Kimse |

**Yeni bir sunucudaki ilk hesaba her zaman izin verilir**, mod ne olursa olsun. O hesap sahip olur.

## Davet kodları

Kodları yönetici panelinde oluşturun ya da `config.toml` içinde tanımlayın:

```toml
[[registration.invites]]
code       = "WELCOME-2026"
max_uses   = 10                    # 0 = unlimited
expires_at = "2026-12-31T23:59:59Z" # optional, RFC 3339
note       = "launch party"
```

Dosyada tanımlanan kodlar her başlatmada veritabanına eşzamanlanır. Bir kodu iptal etmek için dosyadan kaldırın. Panelde oluşturulan davetler ayrıdır ve bundan etkilenmez.

## Hız sınırlandırma

Oturum açma ve kayıt, global `rate_limit.global_rps` üzerine ek olarak IP adresi başına `rate_limit.auth_rps` ile sınırlanır. Yalnızca sahibin yapabildiği eylemlerde yanlış parolalar aynı sınıra sayılır.
