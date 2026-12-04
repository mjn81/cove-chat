---
title: Ses ve aramalar
description: WebRTC SFU ile şifreli UDP medya yönlendiricisi karşılaştırması, TURN, genel IP ve aramalar için güvenlik duvarı kurulumu.
---

Cove'un `voice.mode` ile seçilen iki arama motoru vardır.

| | `webrtc` (varsayılan) | `raw_udp` |
|---|---|---|
| Ses | Evet | Evet |
| Video ve ekran paylaşımı | Evet | Evet (yalnızca yerel istemciler) |
| Şifreleme | DTLS-SRTP | Oturum başına AES-256-GCM (docs/udp-media.md) |
| Web istemcisi | Evet | Hayır: arama düğmeleri devre dışıdır; masaüstü veya Android uygulamasını kullanın |
| NAT geçişi | ICE, STUN ve gömülü TURN | Yok; istemciler sunucuya doğrudan ulaşmalıdır |
| En uygun | İnternete açık sunucular | İnternetten kopuk ya da güvenilir LAN'lar |

## WebRTC modu

Sunucu seçici bir iletme birimi (SFU) çalıştırır: her katılımcı bir kez yayımlar ve sunucu akışları diğerlerine aktarır.

1. **Bağlantı noktalarını açın.** UDP `voice.webrtc_port_min` ile `voice.webrtc_port_max` arası (varsayılan 50000-50100) ve TURN etkinse UDP `voice.embedded_turn_port` (varsayılan 3478).
2. **İstemcilere nerede olduğunuzu söyleyin.** NAT, bir bulut yük dengeleyici ya da bir Docker bağlantı noktası eşlemesi arkasında `voice.public_ip` değerini ayarlayın:
   - `"auto"` (varsayılan) başlangıçta tek seferlik bir STUN sorgusuyla keşfeder
   - `"1.2.3.4"` açıkça ayarlar
   - `""` yalnızca LAN dağıtımları içindir ve asla dışarı arama yapmaz
3. **Gömülü TURN'i açık tutun** (`voice.embedded_turn_enabled = true`), her istemci aynı LAN'da değilse. Kısıtlayıcı NAT arkasındaki kullanıcılar için medyayı, `voice.turn_shared_secret` değerinden türetilen kısa ömürlü, arama başına kimlik bilgileriyle aktarır.
4. **Oda büyüklüğünü sınırlayın**: `voice.max_participants_per_call`.

Tarayıcılar mikrofon, kamera ve ekran görüntüsü alımına yalnızca HTTPS (veya localhost) üzerinde izin verir. Bkz. [Ters proxy ve TLS](../../self-hosting/reverse-proxy-tls/).

## Ham UDP modu

```toml
[voice]
mode = "raw_udp"
```

Aramalar, şifreli UDP medya yönlendiricisi üzerinde çalışır (ses, video ve ekran paylaşımı; oturum başına AES-256-GCM; bkz. `docs/udp-media.md`), UDP bağlantı noktası `server.udp_port` (varsayılan 9090) üzerinden ve ICE, STUN veya TURN olmadan. İnternet çıkışı olmayan izole ağlarda kullanın. `webrtc` modunda `server.udp_port` üzerinde hiçbir şey dinlemez.

Bunu yalnızca yerel istemciler konuşabilir. Windows masaüstü uygulaması bu aramaları yapabilir ve katılabilir (ses, kamera ve ekran paylaşımı; webview'in WebCodecs desteğini gerektirir, gerçek donanım üzerinde hâlâ test ediliyor). Android uygulaması da yapabilir (ses, kamera ve ekran paylaşımı; bir öykünücüde test istemcisine karşı test edildi, henüz gerçek telefonlarda değil). Web istemcisi arama düğmelerini devre dışı bırakır, çünkü bir tarayıcı ham UDP yapamaz. Daha eski, şifrelenmemiş, yalnızca sesli UDP biçimi kaldırılmıştır.

## Sorun giderme

- **Herkes bağlanıyor ama ses yok.** Medya bağlantı noktaları engelli ya da `voice.public_ip` yanlış.
- **LAN'da çalışıyor, dışarıdan çalışmıyor.** UDP aralığını ve TURN bağlantı noktasını yönlendirin ve `public_ip` değerini doğrulayın.
- **Docker.** UDP aralığını `-p 50000-50100:50000-50100/udp` ile yayımlayın; kapsayıcı ana makinenin genel IP'sini duyurmalıdır.
