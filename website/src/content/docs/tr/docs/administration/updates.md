---
title: Sunucu güncellemeleri
description: Bir Cove sunucusunu yönetici panelinden güncelleyin, yeni sürümlerden haberdar olun, çevrimdışı güncelleyin ve geri alın.
---

Web istemcisinin kendi kurucusu yoktur: sunucunuz tarafından sunulur, dolayısıyla sunucuyu güncellemek web istemcisini de günceller. **Yönetim > Genel bakış > Sunucu güncellemesi**, bunu yapmanın tek yeridir.

Güncellemeler Cove'un her yerinde tek bir kurala uyar: **Cove sessizce kontrol eder ve sizi bilgilendirir, ama siz istemeden hiçbir şeyi indirmez ya da yüklemez.**

:::caution
Yeniden başlatma ve yükleme adımları yenidir. Birim testleriyle kapsanmıştır ancak her platformda uçtan uca denenmemiştir (özellikle Linux, macOS ve Windows'taki gerçek yeniden başlatma). İlk güncellemeyi bir test kurulumunda deneyin ve önem verdiğiniz bir sunucuyu güncellemeden önce bir [yedek](../../self-hosting/backups-restore/) alın.
:::

## Çevrimiçi güncelleme

1. **Yönetim > Genel bakış > Sunucu güncellemesi** bölümünü açın. Çalışan sürümü, en son sürümü, sürüm notlarını ve bilgilerin kaynağını gösterir. 10 dakikalık önbelleği atlamak için **Şimdi kontrol et** düğmesini kullanın (bu denetim günlüğüne kaydedilir).
2. Yüklemeyi yalnızca **sahip** yapabilir. **Sunucuyu güncelle** düğmesine basın ve onaylayın. Yöneticiler durumu görebilir ama düğme yalnızca sahibe açıktır.
3. Sunucu, kendi platformu için sürümü indirir, SHA-256 sağlama toplamını doğrular, ikili dosyayı çalışan sürümün yanına açar ve yerlerini değiştirir. Önceki ikili dosya `<binary>.old` olarak saklanır.
4. Sunucu yeniden başlar: önce istemcilerin bağlantısını keser, veritabanını kapatır ve bağlantı noktalarını boşaltır. Linux ve macOS'ta yerinde yeniden çalışır (aynı süreç kimliği, böylece systemd veya kabuğunuz onu denetlemeye devam eder); Windows'ta ayrı bir yeni süreç başlatır. İstemciler kendi kendine yeniden bağlanır.
5. Yeni ikili dosya başlayamazsa sunucu `.old` sürümünü geri getirir ve onunla başlar.

Her adım denetim günlüğündedir (`server.update.start`, `server.update.installed`, `server.update.failed`).

Sunucu zaten en son sürümdeyken, sürüm sizin platformunuz için sağlama toplamı içermiyorken veya sağlama toplamı eşleşmediğinde güncelleme reddedilir. Bu durumlarda hiçbir şey değiştirilmez.

### Sürüm bilgisi nereden gelir

Cove sırayla şunları kontrol eder:

1. **Sürüm manifesti**, varsayılan olarak `https://covechat.dev/releases/manifest.json`.
2. **GitHub releases API'si** (`cove-suite/cove-chat`), manifeste ulaşılamazsa veya geçersizse.

Çalışan sürümden daha yeni olan en yüksek sürüm kazanır. Sunucunun kendisi 0.x veya ön sürüm bir derleme çalıştırırken ön sürümler de önerilir. Bir sürüm, sizin platformunuz için dosyayı ve sağlama toplamını taşıdığında dikkate alınır. Çalışan sürümünüz sürümün `min_version` değerinden daha eskiyse panel, önce bir ara sürüm yüklemenizi söyler.

### Düğmenin çalışmadığı durumlar

Panel bir yükleme `mode` bildirir ve sunucu kendini güncelleyemediğinde düğmeyi devre dışı bırakır:

| Mod | Neden | Ne yapmalı |
|---|---|---|
| `docker` | Bir kapsayıcıda çalışıyor (`/.dockerenv` ile, cgroup içindeki kapsayıcı işaretleriyle veya `COVE_IN_DOCKER=1` ile algılanır) | İmajı güncelleyin, bkz. [Docker](#docker) |
| `unknown` | `go run`, salt okunur bir kurulum dizini ya da sürüm derlemesi olmayan bir platform | İkili dosyayı elle değiştirin, bkz. [Yükseltme](../../self-hosting/upgrading/) |

## Yöneticilere duyurular

Sunucu çalışmaya başladıktan sonra 12 saatte bir bir arka plan kontrolü çalışır (ilki başlangıçtan 2 dakika sonra). Yeni bir sürüm mevcut olduğunda **sahip ve yöneticiler** (başkası değil), sürümü, kısa notları ve **Ayarlar > Yönetim** sayfasını açan bir bağlantı içeren tek bir doğrudan mesaj alır. Her sürüm bir kez duyurulur.

`[update]` altında `notify_admins = false` ile kapatın (Yönetim > Ayarlar > Güncellemeler bölümünden de yapılabilir).

## Docker

Kapsayıcıya alınmış bir sunucu asla kendini güncellemez. Yeni imajı çekin ve kapsayıcıyı yeniden oluşturun:

```bash
docker compose pull && docker compose up -d
```

Ne zaman geçeceğinizi seçmek istiyorsanız compose dosyanızda `latest` yerine bir sürüm etiketi sabitleyin. Watchtower gibi araçlar da iş görür. Bkz. [Docker ve Compose](../../self-hosting/docker/).

## İnternetsiz güncelleme (havadan kopuk)

GitHub'a veya covechat.dev'e ulaşamayan Docker olmayan bir kurulum için:

1. İnterneti olan bir bilgisayarda, sunucunun platformu için [sürüm sayfasından](https://github.com/cove-suite/cove-chat/releases) `cove-server-<os>-<arch>.zip` dosyasını ve `SHA256SUMS` dosyasını indirin.
2. **Yönetim > Genel bakış > Sunucu güncellemesi** bölümünde **Manuel güncelleme (internet yok)** seçeneğini açın.
3. Dosyayı seçin, **sürümü** yazın (örneğin `0.10.0`) ve sağlama toplamını yapıştırın: ya o dosya için 64 karakterlik SHA-256 değeri ya da `SHA256SUMS` içeriğinin tamamı.
4. Yükleyin. Dosya özel geçici bir dizine akıtılır (asla bellekte tutulmaz, 256 MiB ile sınırlıdır) ve kontrol edilir: zip tam olarak tek bir kayıt, bu işletim sistemi ve mimari için ikili dosyayı içermeli; bir sağlama toplamı verdiyseniz eşleşmeli; ve sürüm çalışan sürümden daha yeni olmalı. Bu kontroller sırasında dosyadan hiçbir şey çalıştırılmaz.
5. **Yüklenen sürümü kur** düğmesine basın. Çevrimiçi güncellemeyle aynı takas, `.old` kopyası ve yeniden başlatmayı kullanır.

Bilinmesi gereken sınırlar: sürüm bilgisi yazdığınızdan gelir, çünkü dosya çalıştırılmadan doğrulanabilen bir sürüm bilgisi taşımaz; bu yüzden yanlış bir sürüm yalnızca kurulumu yanlış etiketler. Sağlama toplamı olmadan dosya yüklendiği hâliyle güvenilir sayılır ve panel bunu belirtir. Her zaman sağlama toplamını yapıştırın.

## Kendi yansınızı kullanın

Manifesti kendiniz barındırabilirsiniz; böylece kapalı bir ağ içindeki sunucular çevrimiçi kontrolleri ve duyuruları almaya devam eder.

```toml
[update]
manifest_url = "https://updates.example.internal/releases/manifest.json"
github_fallback = false   # do not try GitHub when the mirror is down
notify_admins = true
```

`manifest_url` ve `github_fallback` yalnızca sahibin değiştirebildiği ayarlardır ve değiştirmek yeniden başlatma gerektirir. **Yönetim > Ayarlar > Güncellemeler** bölümünden de düzenlenebilirler.

### Manifest biçimi

O URL'de **HTTPS** üzerinden bir JSON belgesi sunun:

```json
{
  "channel": "beta",
  "version": "0.10.0",
  "released_at": "2026-11-02T10:00:00Z",
  "notes": "Markdown release notes",
  "release_url": "https://github.com/cove-suite/cove-chat/releases/tag/v0.10.0",
  "min_version": "0.9.0",
  "assets": {
    "server-linux-amd64": { "url": "https://updates.example.internal/files/cove-server-linux-amd64.zip", "sha256": "<64 hex characters>", "size": 31457280 },
    "server-windows-amd64": { "url": "https://updates.example.internal/files/cove-server-windows-amd64.zip", "sha256": "<64 hex characters>", "size": 31457280 }
  }
}
```

- `channel`, `stable` veya `beta` olur; `stable` dışındaki her şey ön sürüm sayılır.
- `min_version` isteğe bağlıdır: doğrudan bu sürüme yükselmesine izin verilen en düşük çalışan sürüm.
- Sunucu platform anahtarları `server-<os>-<arch>` biçimindedir: `server-linux-amd64`, `server-linux-arm64`, `server-darwin-amd64`, `server-darwin-arm64` ve `server-windows-amd64`. Masaüstü anahtarları `windows-amd64`, `linux-amd64` ve `darwin-universal` olur; `android` APK'dır. Yalnızca yansıttığınız platformları listeleyin.
- Her varlık (asset) bir HTTPS `url` ve zorunlu bir `sha256` gerektirir. Eksik veya bozuk sağlama toplamı, HTTPS olmayan bir URL ya da geçersiz bir sürüm içeren bir manifest bütünüyle reddedilir (`github_fallback = false` değilse Cove sonra GitHub'a döner).
- Varlık dosyaları ulaşılabilen her yerde bulunabilir; resmi manifest GitHub sürüm indirmelerini gösterir.

Bir manifest üretmenin en kolay yolu, resmi `https://covechat.dev/releases/manifest.json` dosyasını kopyalamak (sürüm başına bir kopyası `/releases/<version>.json` yolunda bulunur), istediğiniz dosyaları indirmek ve `url` değerlerini yeniden yazmaktır. `sha256` değerlerini koruyun: barındırdığınız dosyalarla eşleşmeleri gerekir.

## Güvenlik modeli

- İndirmeler HTTPS kullanmalıdır.
- Herhangi bir şey değiştirilmeden önce her dosya, manifest'ten ya da `SHA256SUMS`'tan gelen bir SHA-256 ile kontrol edilir. Eksik veya farklı bir sağlama toplamı güncellemeyi durdurur.
- İndirmeler ve açma işlemleri boyutla sınırlıdır ve arşivler yol geçişi (path traversal) ve symlink kaçışlarına karşı korumayla açılır.
- Sağlama toplamları dosyalarla aynı yerden gelir. Bozulmaya ve eksik yüklemelere karşı korur; sürüm deposuna veya alan adına yayımlama yetkisi olan birine karşı **değil**. Manifestin, açık kısmı uygulamaların içinde dağıtılan bir anahtarla imzalanması planlanmıştır ama henüz yapılmadı.
- Bir güncelleme yalnızca sahibin açık bir tıklamasıyla uygulanır.

## Geri alma

- **İkili dosya kurulumu:** sunucuyu durdurun, `<binary>.old` dosyasını ikili dosyanın adına geri çevirin, başlatın. Daha eski bir sunucuyu, daha yeni bir sürümün zaten geçişini yaptığı veri üzerinde çalıştırmayın; şema değiştiyse güncellemeden önce alınan [yedeği](../../self-hosting/backups-restore/) geri yükleyin.
- **Docker:** önceki imaj etiketini ayarlayın ve `docker compose up -d` çalıştırın.
- Takastan sonra yeni ikili dosya başlayamazsa sunucu ayrıca kendi kendine geri döner.

## İlgili

- Masaüstü ve Android uygulamaları, aynı izin kurallarıyla kendi kendilerine güncellemeleri kontrol eder: [Masaüstü uygulaması](../../clients/desktop/#güncellemeler), [Android uygulaması](../../clients/android/#güncellemeler).
- Sunucu yapılandırma anahtarları: [config.toml başvurusu](../../configuration/reference/).
- Yönetim uç noktaları: [REST API başvurusunda](../../api/rest/) `GET /api/admin/update`, `POST /api/admin/update`, `POST /api/admin/update/upload`.
