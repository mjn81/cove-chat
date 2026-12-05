---
title: Sorun giderme
description: En yaygın Cove kurulum sorunlarına çözümler.
---

## Web istemcisi yükleniyor ama oturum açılamıyor

- `server.frontend_origin`, `https://` ve varsa bağlantı noktası dahil, tarayıcıdaki adresle birebir aynı olmalı.
- `VITE_API_URL`, tarayıcıdan ulaşılabilir olmalı; yalnızca kapsayıcıdan değil.
- Engellenmiş CORS ya da karma içerik istekleri için tarayıcının ağ sekmesini kontrol edin.

## Mesajlar gerçek zamanlı ulaşmıyor

WebSocket engelleniyor. Proxy arkasında `Upgrade` ve `Connection` başlıklarını iletin ve okuma zaman aşımını yükseltin. Bkz. [Ters proxy ve TLS](../../self-hosting/reverse-proxy-tls/).

## Aramalar bağlanıyor ama ses veya video yok

UDP `50000-50100` ve `3478` bağlantı noktalarını açın ve `voice.public_ip` ayarlayın. Bkz. [Ses ve aramalar](../../configuration/voice-and-calls/).

## Tarayıcı mikrofonu, kamerayı ya da ekranı paylaşmıyor

Bunlar HTTPS ya da localhost gerektirir.

## config.toml'u değiştirdikten sonra sunucu başlamıyor

Günlükteki ilk hataya bakın. Anahtarları [başvuru](../../configuration/reference/) ile karşılaştırın. Yönetici panel dosyayı düzenlediğinde bir `.bak` kopyası tutulur.

## Ana parolayı kaybettim

O olmadan veritabanının şifresi çözülemez. `config.toml` içeren bir yedekten geri yükleyin.

## Büyük yüklemeler başarısız oluyor

`server.max_file_size_mb` değerini ve proxy'nin gövde sınırını yükseltin (nginx'te `client_max_body_size`).
