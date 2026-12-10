---
title: Docker ve Compose
description: Cove'u yayımlanmış Docker imajlarıyla çalıştırın veya bunları kaynaktan derleyin.
---

Bir dağıtım iki imajdan oluşur:

| İmaj | İçerik | Bağlantı noktası |
|---|---|---|
| `ghcr.io/cove-suite/covechat-server` | Go sunucusu | 4000 ve UDP bağlantı noktaları |
| `ghcr.io/cove-suite/covechat-webclient` | Web istemcisini sunan nginx | 80 (3000'e eşlenir) |

## Üretim için compose dosyası

```yaml title="docker-compose.yml"
services:
  backend:
    image: ghcr.io/cove-suite/covechat-server:latest
    ports:
      - "4000:4000"
      - "3478:3478/udp"
      - "50000-50100:50000-50100/udp"
      - "9090:9090/udp"
    volumes:
      - ./data:/app/data
      - ./config.toml:/app/config.toml
    restart: unless-stopped

  frontend:
    image: ghcr.io/cove-suite/covechat-webclient:latest
    ports:
      - "3000:80"
    environment:
      - VITE_API_URL=https://chat.example.com
    depends_on:
      - backend
    restart: unless-stopped
```

- `./data` veritabanını ve yüklenen dosyaları barındırır. **Yedekleyin.**
- `./config.toml` yapılandırmanızdır. [`config.toml.example`](../../configuration/reference/) dosyasından başlayın.
- `VITE_API_URL` kapsayıcı başlatılırken web istemcisinin içine yerleştirilir, böylece tek bir imaj her alan adı için çalışır.

## Sürümleri sabitleyin

`latest` bir deneme için uygundur. Üretimde bir sürüm etiketi sabitleyin ve yükseltmeleri bilinçli olarak yapın. Bkz. [Yükseltme](../upgrading/).

## Ortam değişkenleri

Sırları `config.toml` dışında tutabilirsiniz:

```yaml
    environment:
      - COVE_MASTER_PASSWORD=${COVE_MASTER_PASSWORD}
```

Tam liste için bkz. [Ortam değişkenleri](../../configuration/environment-variables/).

## İmajları kendiniz derlemek

Deponun bir kopyasından, kök dizindeki `docker-compose.yml` her iki imajı da kaynaktan derler:

```bash
docker compose up -d --build
```
