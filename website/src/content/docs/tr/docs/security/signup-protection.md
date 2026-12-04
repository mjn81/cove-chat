---
title: Kayıt koruması (ALTCHA)
description: Kendi sunucunuzda botları ve toplu kayıtları, her Cove istemcisinin otomatik çözdüğü kendi barındırdığınız bir iş kanıtı (proof-of-work) kontrolüyle durdurun.
---

Açık bir sunucu sahte hesaplarla boğulabilir. Cove, kayıtlar için açık [ALTCHA](https://altcha.org) biçimine dayalı **kendi barındırdığınız bir iş kanıtı kontrolü** içerir. Varsayılan olarak kapalıdır ve herhangi bir yönetici açabilir.

## Nasıl çalışır

1. Kayıt formunu açan bir istemci sunucudan bir **challenge** ister: rastgele bir değer ve bir sayı aralığı.
2. İstemci az miktarda CPU işi yapar: SHA-256 hash'i challenge ile eşleşen sayıyı aralıkta arar. Normal bir cihazda bu bir saniyenin çok altında sürer.
3. Sonucu kayıtla birlikte gönderir. Sunucu imzayı, hash'i, geçerlilik süresini ve çözümün **daha önce kullanılmamış** olduğunu kontrol eder.

Bir kez kaydolan tek bir kişi için maliyet görünmez. Binlerce hesap oluşturan bir betik için ise hızla birikir, çünkü her hesabın kendi taze çözümüne ihtiyacı vardır.

| | |
|---|---|
| Üçüncü taraflar | Yok. Harici servis yok, çerez yok, izleme yok, verileriniz sunucudan çıkmaz. |
| Kullanıcı etkileşimi | Yok. Uygulamalar arka planda çözer ve kısa bir "İnsan olduğunuz kontrol ediliyor" satırı gösterir. |
| Çalıştığı yerler | Web, masaüstü ve Android istemcileri, hepsinde gömülü çözücülerle. |
| İlk hesap | Her zaman muaftır, böylece yeni bir sunucu kurabilirsiniz. |

## Açma

**Yönetici panelinden (yeniden başlatma gerekmez):** **Yönetim → Ayarlar → Güvenlik** bölümünü açın ve **Kayıt kontrolü** seçeneğini etkinleştirin. Zorluk derecesini de oradan seçebilirsiniz. Değişiklikler anında uygulanır.

**`config.toml` üzerinden:**

```toml
[captcha]
enabled = true
difficulty = "medium"   # low | medium | high
```

| Zorluk | Kayıt başına ortalama iş | Tipik süre |
|---|---|---|
| `low` | yaklaşık 12.000 hash | birkaç milisaniye |
| `medium` (varsayılan) | yaklaşık 50.000 hash | yarım saniyenin altında |
| `high` | yaklaşık 200.000 hash | bir telefonda yaklaşık bir saniye |

Kötüye kullanım görürseniz zorluğu artırın; çok eski cihazlardaki kişiler şikâyet ederse azaltın.

## İstemciler ne görür

İstemciler kontrolü, herkese açık `GET /api/server-info` yanıtından öğrenir (`captcha_required: true`); böylece bunu bilmeyen eski bir istemci, bozuk bir form yerine sunucudan açık bir hata alır. Güncel Cove istemcileri bunu kendi kendine çözer ve kontrol bittiğinde kayıt düğmesini etkinleştirir. Çözme başarısız olursa **Tekrar dene** seçeneğini sunarlar.

## Bilmeniz iyi olur

- **Tekrar oynatma koruması ve yeniden başlatmalar:** çözülmüş challenge'lar süreleri dolana kadar bellekte tutulur (beş dakika). Sunucuyu yeniden başlatmak, yeniden başlatmadan önce verilmiş challenge'ları da geçersiz kılar; istemciler yalnızca yenisini ister.
- **Diğer sınırlarla birleştirin:** bu kontrol kötüye kullanımın maliyetini artırır ama kayıt modunun (`open`, `invite_only`, `closed`), IP başına hız sınırlarının (`rate_limit.auth_rps`) veya herkese açık demolar için `[demo]` sınırlarının yerini almaz. Bkz. [Yapılandırma](../../configuration/reference/).
- **Proxy arkasında:** kontrol ettiğiniz bir proxy öndeyse `server.trust_proxy_headers = true` ayarlayın, böylece hız sınırları gerçek istemci adresini görür.
- **Üçüncü taraf istemciler:** API standart ALTCHA v1 biçimidir, dolayısıyla resmi ALTCHA bileşeni `GET /api/captcha/challenge` karşısında da çalışır.

## API

```text
GET  /api/captcha/challenge   → { algorithm, challenge, maxnumber, salt, signature }   (404 when disabled)
POST /api/register            { username, password, captcha: "<base64 JSON>" }
```

`captcha` değeri, `{"algorithm":"SHA-256","challenge":…,"number":…,"salt":…,"signature":…}` yapısının base64 kodlanmış hâlidir. Hatalar: `auth.errors.captcha_required` (400, eksik) ve `auth.errors.captcha_failed` (403, geçersiz, süresi dolmuş veya tekrar kullanılmış). Bkz. [REST başvurusu](../../api/rest/).

## Gizlilik bildirimi

Bir sunucu, kişilerin hesap oluşturabilmeden önce bir gizlilik bildirimini (örneğin KVKK veya GDPR için) kabul etmesini isteyebilir. Metni `config.toml` yanına bir Markdown dosyası olarak koyun ve açın:

```toml
[privacy]
notice_version = "2026-01"
notice_file = "privacy-notice.md"
```

- Web, masaüstü ve Android istemcilerinin kayıt ekranları, metni açan bir bağlantıyla birlikte bir onay kutusu gösterir. Kutu işaretlenene kadar düğme devre dışı kalır.
- `GET /api/server-info`, `privacy_notice: { version, text }` alanlarını taşır. `POST /api/register` aynı sürümle `privacy_notice_version` göndermeli, aksi hâlde yanıt `400 auth.errors.privacy_notice_required` olur ve hesap oluşturulmaz.
- Kabul edilen sürüm ve zaman hesapta saklanır; denetim günlüğüne yalnızca sürümü içeren bir `user.privacy_notice_accepted` kaydı düşer.
- Metin değiştiğinde `notice_version` değerini değiştirin. Mevcut hesaplar engellenmez; yalnızca yeni kayıtlar yeni metni görür.
- `notice_version` ayarlıysa ama dosya eksik, boş veya 64 KB'tan büyükse sunucu başlamayı reddeder. Özelliği kapatmak için `notice_version` boş bırakın.
