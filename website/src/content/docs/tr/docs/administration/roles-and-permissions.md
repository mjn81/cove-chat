---
title: Roller ve izinler
description: Sunucu rolleri, kanal rolleri ve erişim nasıl zorunlu kılınır.
---

Birbirinden bağımsız iki rol sistemi vardır.

## Sunucu rolleri

`owner`, `admin`, `moderator` ya da hiçbiri; en yetkiliden en az yetkiliye doğru. Bunlar yönetici panelini ve `/api/admin/*` rotalarını denetler. Her rolün neler yapabildiği için [Yönetici paneli](../admin-panel/), bot kurulumu için [Yüklenen botlar](../uploaded-bots/) sayfasına bakın.

- **Sahip:** her şey.
- **Yönetici:** moderatörün yapabildiği her şey, ayrıca botları kurma ve yönetme. Moderatör atayabilir ve alabilir.
- **Moderatör:** botları kurmadan ve değiştirmeden günlük sunucu yönetimi.

Sahip, yönetici ve moderatör atayabilir ya da alabilir. Sunucu rolü her istekte kontrol eder. Moderatör rolünü bilmeyen bir uygulama bunu personel yetkisi yok sayar veya paneli salt okunur gösterir; izin verilmeyen her şeyi sunucu reddeder.

## Kanal rolleri

| Rol | Değer | Tipik haklar |
|---|---|---|
| Üye | 0 | Kanalda okuma ve yazma |
| Yönetici | 10 | Üyeleri ve kanal ayarlarını yönetme |
| Sahip | 20 | Rollerin değiştirilmesi dahil kanaldaki her şey |

## Erişim katmanları

Her API rotası tam olarak bir katmana aittir; erişim düzeyi her uç nokta için [REST API başvurusunda](../../api/rest/) listelenir.

| Katman | Gereksinim |
|---|---|
| Genel | Yok (yalnızca sürüm, kayıt, giriş) |
| Kimliği doğrulanmış | Geçerli oturum çerezi (değişiklik isteklerinde ek olarak CSRF token) ya da Bearer token |
| Kanal Üyesi | Yoldaki kanalın üyeliği |
| Kanal Yöneticisi / Sahibi | Üyeliğin üzerine kanal rolü kontrolü |
| Sunucu Yöneticisi / Sahibi | Sunucu rolü kontrolü, her istekte veritabanından yeniden okunur |

Hatalarda eksik veya geçersiz kimlik doğrulaması `401`, yetersiz erişim ise `403` döndürür. WebSocket ve arama sinyalleşme mesajları, REST karşılıklarıyla aynı kontrolleri uygular.
