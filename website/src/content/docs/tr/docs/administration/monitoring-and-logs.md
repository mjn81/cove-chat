---
title: İzleme ve günlükler
description: Sunucu günlüğünü okuyun ve bir Cove kurulumunun sağlıklı olduğunu kontrol edin.
---

## Günlükler

Sunucu, yapılandırılmış günlük satırlarını standart çıktıya yazar. Sırlar, token'lar, anahtarlar, parolalar ve mesaj gövdeleri asla günlüğe yazılmaz; kayıtlar bunun yerine kimliklere (ID) atıfta bulunur.

- Docker: `docker compose logs -f backend`
- systemd: `journalctl -u cove -f`

Yakalanan günlüklerde ANSI renklerini devre dışı bırakmak için `NO_COLOR=1` ayarlayın. Geliştirme modu (`GO_ENV=development`) ek ayrıntı ekler.

## Bozulmuş bir veritabanından kurtarma

Bir elektrik kesintisi ya da öldürülen bir süreç, veritabanının tablo dosyalarından birini (`data/db/main/*.sst`) sıfırlarla dolu bırakabilir. Sunucu sonra başlamayı reddeder ve günlük `table file 000011.sst is damaged (it contains only zeros)` der.

Varsayılan olarak sunucu bir sonraki başlatmada bunu kendisi onarır (`[database]` altında `auto_repair = true`): çalışmaya devam eder ve sahip ile yöneticiler, Cove hesabından hangi dosyaların atıldığını ve özgün kopyanın nerede olduğunu bildiren bir mesaj alır. Durmasını ve kararı size bırakmasını tercih ederseniz `auto_repair = false` ayarlayın.

Elle yapmak için sunucuyu durdurun ve tek bir komut çalıştırın. Komut yalnızca bozulmuş dosyayı atar, özgünün tam bir kopyasını yanına bırakır ve diğer tüm kayıtları ile şifreleme anahtarlarını olduğu gibi teslim eder:

```bash
./cove-server repair
```

Docker ile:

```bash
docker compose stop backend
docker compose run --rm backend ./cove-server repair
docker compose up -d
```

Yalnızca bozulmuş dosyada yaşamış olan her şey, genellikle en son değişiklikler, kaybolur. Elinizde bir yönetim paneli yedeği varsa ve o kayıtlara ihtiyacınız varsa, ardından `COVE_BACKUP_PASSPHRASE=... ./cove-server restore <file> --force` ile geri yükleyin. Sağlıklı bir veritabanı bu şekilde raporlanır ve ona dokunulmaz.

## Sağlık kontrolleri ve ölçütler

Üç operasyonel uç nokta oturum gerektirmez ve yük dengeleyiciler, Kubernetes yoklamaları ve izleme için tasarlanmıştır:

| Uç nokta | Yanıtı |
| --- | --- |
| `GET /healthz` | Süreç çalıştığı sürece `200` (canlılık). |
| `GET /readyz` | Basit bir veritabanı okuması ve depolama kontrolü başarılı olduğunda `200`. Sunucu kapanıyor ya da bir kontrol başarısızken `503` (hazırlık). |
| `GET /metrics` | Prometheus metin biçimi. Varsayılan olarak kapalıdır: siz etkinleştirene kadar `404`. |

```bash
curl -fsS https://chat.example.com/healthz
curl -fsS https://chat.example.com/readyz
```

`GET /api/version` de herkese açıktır ve basit bir yoklama olarak çalışmaya devam eder.

### Prometheus ölçütleri

Uç noktayı `config.toml` içinden etkinleştirin. `token` ayarlandığında toplayıcıların `Authorization: Bearer <token>` göndermesi gerekir:

```toml
[metrics]
enabled = true
token = "a-long-random-string"
```

Eşleşen bir toplama işi:

```yaml
scrape_configs:
  - job_name: cove
    authorization:
      credentials: a-long-random-string
    static_configs:
      - targets: ["chat.example.com:443"]
    scheme: https
```

Uç nokta yalnızca sayaçları açığa çıkarır, asla mesaj içeriği veya kişisel veri açmaz:

- `cove_ws_connections`: açık WebSocket bağlantıları.
- `cove_messages_sent_total`: sürecin başlamasından bu yana saklanan mesajlar.
- `cove_call_rooms` ve `cove_call_participants`: aktif aramalar ve içindeki kişiler.
- `cove_sfu_*`: katılmalar, reddedilen katılmalar, yayımlanan izler ve WebRTC arama sunucusunun aktardığı paket ve baytlar.
- `cove_udpmedia_packets_total{outcome}`: şifreli UDP medya yönlendiricisinin (internetten kopuk mod) sonuca göre gördüğü paketler.
- `go_*` ve `process_*`: Go çalışma zamanı ve süreç ölçütleri.

`/metrics` yolunu özel bir ağda tutun ya da [ters proxy'nizde](../../self-hosting/reverse-proxy-tls/) kısıtlayın ve başka yerden erişilebilirse bir token belirleyin.

## İzlenmeye değer şeyler

- `data/` dizininin disk kullanımı (yüklemeler zamanla büyür)
- Yoğun aramalar sırasında boş UDP bağlantı noktaları ve bant genişliği
- Tekrarlayan `429` yanıtları; bunlar `rate_limit` sınırına takılıldığını gösterir
- Yükseltmeler veya yapılandırma düzenlemeleri sonrası sunucu yeniden başlatmaları
