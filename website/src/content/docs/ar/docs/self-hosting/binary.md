---
title: التثبيت الثنائي
description: شغّل خادم Cove كملف تنفيذي عادي أو كخدمة نظام.
---

نزّل ملف zip الخاص بالخادم لمنصتك من [أحدث إصدار](https://github.com/cove-suite/cove-chat/releases/latest). يحتوي كل ملف zip على ملف تنفيذي واحد.

| المنصة | الملف |
|---|---|
| Linux (amd64) | `cove-server-linux-amd64.zip` |
| Windows (amd64) | `cove-server-windows-amd64.zip` |
| macOS Intel / Apple silicon | `cove-server-darwin-amd64.zip` / `cove-server-darwin-arm64.zip` |

## شغّله

```bash
unzip cove-server-linux-amd64.zip
curl -o config.toml https://raw.githubusercontent.com/cove-suite/cove-chat/main/backend/config.toml.example
chmod +x cove-server-linux-amd64
./cove-server-linux-amd64
```

يقرأ الخادم `config.toml` من مجلد العمل. اضبط `COVE_CONFIG` لاستخدام مسار آخر. عند أول تشغيل يولّد كلمة مرور رئيسية ويكتبها في الملف: **انسخها احتياطيًا**.

:::tip[رسائل الفيديو]
ثبّت `ffmpeg` (ويتضمن `ffprobe`) حتى تُحوَّل مقاطع الفيديو المرفوعة إلى MP4. صورة Docker تحتوي عليه بالفعل. راجع [المتطلبات](../requirements/#about-ffmpeg).
:::

:::note
يقدّم الملف الثنائي واجهة API وWebSocket فقط. قدّم عميل الويب بشكل منفصل: استخدم صورة `ghcr.io/cove-suite/covechat-webclient`، أو ابنِ `client-web` وضع `dist/` خلف أي خادم ويب ثابت. راجع [عميل الويب](../../clients/web/).
:::

## خدمة systemd (Linux)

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

شغّل `cove-server-windows-amd64.exe` من مجلد يحتوي على `config.toml`. لتشغيله كخدمة، غلّفه بأداة مثل NSSM أو WinSW واضبط مجلد العمل على ذلك المجلد.
