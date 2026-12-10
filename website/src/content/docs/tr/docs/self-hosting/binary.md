---
title: İkili dosya ile kurulum
description: Cove sunucusunu düz bir çalıştırılabilir dosya ya da bir sistem servisi olarak çalıştırın.
---

Sunucu zip dosyasını platformunuza uygun olarak [en son sürümden](https://github.com/cove-suite/cove-chat/releases/latest) indirin. Her zip tek bir çalıştırılabilir dosya içerir.

| Platform | Dosya |
|---|---|
| Linux (amd64) | `cove-server-linux-amd64.zip` |
| Windows (amd64) | `cove-server-windows-amd64.zip` |
| macOS Intel / Apple silicon | `cove-server-darwin-amd64.zip` / `cove-server-darwin-arm64.zip` |

## Çalıştırma

```bash
unzip cove-server-linux-amd64.zip
curl -o config.toml https://raw.githubusercontent.com/cove-suite/cove-chat/main/backend/config.toml.example
chmod +x cove-server-linux-amd64
./cove-server-linux-amd64
```

Sunucu `config.toml` dosyasını çalışma dizininden okur. Farklı bir yol kullanmak için `COVE_CONFIG` ayarlayın. İlk başlatmada bir ana parola oluşturur ve dosyaya yazar: **yedekleyin**.

:::tip[Video mesajları]
Yüklenen videoların MP4'e dönüştürülmesi için `ffmpeg` kurun (`ffprobe` dahilidir). Docker imajında zaten bulunur. Ayrıntılar için [Gereksinimler](../requirements/#ffmpeg-hakkında) sayfasına bakın.
:::

:::note
İkili dosya yalnızca API'yi ve WebSocket'i sunar. Web istemcisini ayrı olarak sunun: `ghcr.io/cove-suite/covechat-webclient` imajını kullanın ya da `client-web` projesini derleyip `dist/` dizinini herhangi bir statik web sunucusunun arkasına koyun. Bkz. [Web istemcisi](../../clients/web/).
:::

## systemd servisi (Linux)

```ini title="/etc/systemd/system/cove.service"
[Unit]
Description=Cove server
After=network-online.target
Wants=network-online.target

[Service]
User=cove
WorkingDirectory=/opt/cove
ExecStart=/opt/cove/cove-server
Restart=on-failure
# Keep the master password out of config.toml if you prefer:
# Environment=COVE_MASTER_PASSWORD=...

[Install]
WantedBy=multi-user.target
```

```bash
sudo useradd --system --home /opt/cove cove
sudo chown -R cove:cove /opt/cove
sudo systemctl enable --now cove
journalctl -u cove -f
```

## Windows

`config.toml` dosyasını içeren bir klasörden `cove-server-windows-amd64.exe` dosyasını çalıştırın. Servis olarak çalıştırmak için NSSM veya WinSW gibi bir araçla sarın ve çalışma dizinini o klasöre ayarlayın.
