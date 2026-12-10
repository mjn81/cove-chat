---
title: Установка из бинарного файла
description: Запуск сервера Cove как обычного исполняемого файла или системной службы.
---

Скачайте zip-архив сервера для своей платформы со страницы [последнего релиза](https://github.com/cove-suite/cove-chat/releases/latest). В каждом архиве один исполняемый файл.

| Платформа | Файл |
|---|---|
| Linux (amd64) | `cove-server-linux-amd64.zip` |
| Windows (amd64) | `cove-server-windows-amd64.zip` |
| macOS Intel / Apple silicon | `cove-server-darwin-amd64.zip` / `cove-server-darwin-arm64.zip` |

## Запуск

```bash
unzip cove-server-linux-amd64.zip
curl -o config.toml https://raw.githubusercontent.com/cove-suite/cove-chat/main/backend/config.toml.example
chmod +x cove-server-linux-amd64
./cove-server-linux-amd64
```

Сервер читает `config.toml` из рабочего каталога. Чтобы использовать другой путь, задайте `COVE_CONFIG`. При первом запуске он создает мастер-пароль и записывает его в файл: **сделайте его резервную копию**.

:::tip[Видеосообщения]
Установите `ffmpeg` (в комплекте с `ffprobe`), чтобы загруженные видео преобразовывались в MP4. В образе Docker он уже есть. См. [Требования](../requirements/).
:::

:::note
Бинарный файл обслуживает только API и WebSocket. Веб-клиент нужно раздавать отдельно: используйте образ `ghcr.io/cove-suite/covechat-webclient` или соберите `client-web` и разместите `dist/` за любым статическим веб-сервером. См. [Веб-клиент](../../clients/web/).
:::

## Служба systemd (Linux)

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

Запустите `cove-server-windows-amd64.exe` из папки, где лежит `config.toml`. Чтобы запускать его как службу, оберните его таким инструментом, как NSSM или WinSW, и задайте этой папке рабочий каталог.
