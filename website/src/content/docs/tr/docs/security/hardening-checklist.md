---
title: Sıkılaştırma listesi
description: Bir Cove sunucusunu internette açmadan önce yapılacak adımlar.
---

- [ ] Her şeyi **HTTPS** üzerinden sunun ([Ters proxy ve TLS](../../self-hosting/reverse-proxy-tls/))
- [ ] `server.frontend_origin` değerini web origin'inizin birebir kendisine ayarlayın. Üretimde asla `*` kullanmayın
- [ ] **Ana parolayı** ve `data/` dizinini ayrı ayrı yedekleyin ve bir geri yüklemeyi test edin
- [ ] Topluluğunuz katıldıktan sonra `registration.mode` değerini `invite_only` veya `closed` yapın
- [ ] `server.dev = false` olarak bırakın; bu ayar Swagger arayüzünü ve ekstra günlükleri gizler
- [ ] Herkesin okuyabileceği bir `config.toml` yerine `COVE_MASTER_PASSWORD` veya bir sırlar yöneticisini tercih edin
- [ ] Sunucuyu ayrıcalıksız bir kullanıcı olarak çalıştırın ve veri dizininin sahibi o kullanıcı olsun
- [ ] Güvenlik duvarı: yalnızca 443'ü (veya proxy bağlantı noktanızı) ve ihtiyacınız olan UDP arama bağlantı noktalarını açın
- [ ] `rate_limit` etkin kalsın; saldırı altındaysanız `auth_rps` değerini düşürün
- [ ] Kapsayıcı imaj etiketlerini sabitleyin ve güvenlik yamaları çıktığında hemen yükseltin
- [ ] Yönetici sayısını sınırlayın; sahip hesabı sizin olmalı
- [ ] Yönetici panelindeki denetim günlüğünü arada bir gözden geçirin
