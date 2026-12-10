---
title: Hızlı başlangıç
description: Docker ile yaklaşık beş dakikada kendi Cove sunucunuzu ve web istemcinizi çalıştırın.
---

:::caution[Beta]
Cove beta aşamasında. Küçük pürüzler olabilir: verilerinizi ve ana parolanızı yedekleyin, sorunları [GitHub](https://github.com/cove-suite/cove-chat/issues) üzerinden bildirin.
:::

Bu adımlar tek bir makinede çalışan bir sunucu ve web istemcisi kurar. Compose içeren [Docker](https://docs.docker.com/get-docker/) gerekir.

## 1. Bir klasör oluşturun ve dosyaları indirin

```bash
mkdir cove && cd cove
curl -O https://raw.githubusercontent.com/cove-suite/cove-chat/main/examples/docker-compose/production/docker-compose.yml
curl -o config.toml https://raw.githubusercontent.com/cove-suite/cove-chat/main/backend/config.toml.example
mkdir data
```

## 2. Web istemcisine sunucunuzun adresini verin

`docker-compose.yml` dosyasını açın ve `frontend` hizmetindeki `VITE_API_URL` değerini, kullanıcıların API'ye ulaşacağı adrese ayarlayın; örneğin `https://chat.example.com:4000`. Yerel bir deneme için varsayılan `http://localhost:4000` yeterlidir.

Ardından `config.toml` içindeki `frontend_origin` değerini web istemcisinin adresine ayarlayın (örneğin `http://localhost:3000`). Sunucu, tarayıcı isteklerini yalnızca bu kaynaktan (origin) kabul eder.

## 3. Başlatın

```bash
docker compose up -d
```

| Bağlantı noktası | Kullanım amacı |
|---|---|
| `3000/tcp` | Web istemcisi |
| `4000/tcp` | API ve WebSocket |
| `3478/udp` | Aramalar için gömülü STUN/TURN |
| `50000-50100/udp` | WebRTC medyası |
| `9090/udp` | Şifreli UDP medyası (yalnızca `voice.mode = "raw_udp"` için) |

## 4. Sahip hesabını oluşturun

`http://localhost:3000` adresini açın ve kaydolun. **Yeni bir sunucudaki ilk hesap sahip olur.** Sahipler ve yöneticiler, Ayarlar'da bir *Sunucu yöneticisi* sekmesi görür.

:::caution[Ana parolanızı yedekleyin]
Sunucu ilk başlatıldığında bir ana parola oluşturur ve bunu `config.toml` dosyasına yazar. Bu parola veritabanı anahtarını şifreler. Parolayı kaybederseniz veriler kurtarılamaz. Şimdi güvenli bir yere kopyalayın.
:::

## Sonraki adımlar

- HTTPS arkasına alın: [Ters proxy ve TLS](../../self-hosting/reverse-proxy-tls/)
- Ağınızın dışından aramalara izin verin: [Ses ve aramalar](../../configuration/voice-and-calls/)
- Kimlerin kaydolabileceğine karar verin: [Kayıt ve davetler](../../configuration/registration-and-invites/)
- Yedeklemeleri zamanlayın: [Yedekleme ve geri yükleme](../../self-hosting/backups-restore/)
