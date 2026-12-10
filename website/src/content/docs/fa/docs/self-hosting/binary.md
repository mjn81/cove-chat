---
title: نصب با فایل اجرایی
description: سرور Cove را به‌صورت یک فایل اجرایی ساده یا سرویس سیستمی اجرا کنید.
---

فایل zip سرور را برای پلتفرم خود از [آخرین نسخه](https://github.com/cove-suite/cove-chat/releases/latest) دانلود کنید. هر zip شامل یک فایل اجرایی است.

| پلتفرم | فایل |
|---|---|
| Linux (amd64) | `cove-server-linux-amd64.zip` |
| Windows (amd64) | `cove-server-windows-amd64.zip` |
| macOS اینتل / Apple silicon | `cove-server-darwin-amd64.zip` / `cove-server-darwin-arm64.zip` |

## اجرا

```bash
unzip cove-server-linux-amd64.zip
curl -o config.toml https://raw.githubusercontent.com/cove-suite/cove-chat/main/backend/config.toml.example
chmod +x cove-server-linux-amd64
./cove-server-linux-amd64
```

سرور فایل `config.toml` را از پوشه‌ی کاری می‌خواند. برای استفاده از مسیر دیگر، `COVE_CONFIG` را تنظیم کنید. در اولین راه‌اندازی یک گذرواژه‌ی اصلی (master password) می‌سازد و آن را در فایل می‌نویسد: **از آن پشتیبان بگیرید**.

:::tip[پیام‌های ویدیویی]
`ffmpeg` را نصب کنید (`ffprobe` همراه آن است) تا ویدیوهای بارگذاری‌شده به MP4 تبدیل شوند. ایمیج Docker از قبل آن را دارد. [نیازمندی‌ها](../requirements/) را ببینید.
:::

:::note
فایل اجرایی فقط API و WebSocket را ارائه می‌کند. کلاینت وب را جداگانه ارائه کنید: از ایمیج `ghcr.io/cove-suite/covechat-webclient` استفاده کنید، یا `client-web` را بسازید و `dist/` را پشت هر وب‌سرور ایستا قرار دهید. [کلاینت وب](../../clients/web/) را ببینید.
:::

## سرویس systemd (لینوکس)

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

فایل `cove-server-windows-amd64.exe` را از پوشه‌ای که `config.toml` در آن است اجرا کنید. برای اجرا به‌صورت سرویس، آن را با ابزاری مانند NSSM یا WinSW بپوشانید و پوشه‌ی کاری را همان پوشه قرار دهید.
