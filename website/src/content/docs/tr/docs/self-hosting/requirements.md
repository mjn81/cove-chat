---
title: Gereksinimler
description: Bir Cove sunucusu barındırmak için gereken donanım, yazılım ve ağ bağlantı noktaları.
---

## Donanım

Cove gömülü veritabanına sahip tek bir Go sürecidir, bu yüzden küçük makinelerde rahatça çalışır. Küçük bir topluluk için 1 CPU çekirdeği, 1 GB RAM ve birkaç GB disk içeren bir sanal makine makul bir başlangıçtır. Grup aramaları CPU ve bant genişliğinin ana belirleyicisidir: SFU medyayı kod dönüştürmeden aktarır, bu yüzden yük katılımcı sayısına ve video kalitesine göre büyür; sohbet hacmine göre değil.

### Küçük makineler

Sunucunun 1 GB veya daha az belleği olduğunda (bir kapsayıcı sınırı ya da Linux'ta makinenin kendi belleği), daha küçük veritabanı arabellekleri kullanır ve aynı anda yalnızca birkaç parolayı denetler; böylece sunucunun belleği tükenmek yerine oturum açmalar kısa süre sıraya girer. Bunu yaptığında başlangıçta bir `memory:` satırı yazar. Yapılandırılacak bir şey yoktur; bütçeyi kendiniz seçmek için `GOMEMLIMIT` ortam değişkenini ayarlayın (örneğin `GOMEMLIMIT=400MiB`).

Düşük boyutlar yazılı sohbet içindir. `ffmpeg` ile video dönüştürme, grup aramaları ve yönetim panelinin yedeği (bellekte oluşturulur) daha fazlasını gerektirir.

Disk alanını yüklemeler (`data/uploads`) ve veritabanı (`data/db`) için planlayın.

## Yazılım

| Gereken | Ne zaman |
|---|---|
| Compose ile Docker | Önerilen kurulum yolu |
| Linux, macOS veya Windows bir makine | İkili dosyayı doğrudan çalıştırmak için |
| Go 1.25, Node ve pnpm | Yalnızca kaynaktan derlemek için |
| `PATH` üzerinde `ffmpeg` ve `ffprobe` | İsteğe bağlı, video mesajları için. Docker imajında dahilidir |
| Bir alan adı ve TLS sertifikası | LAN ötesinde her şey için gereklidir |

### ffmpeg hakkında

Sunucu, yüklenen videoların her yerde oynatılabilmesi için bunları MP4'e (H.264/AAC) dönüştürmek üzere `ffmpeg` kullanır ve sürelerini okumak için `ffprobe` kullanır. `ghcr.io/cove-suite/covechat-server` Docker imajı ikisini de zaten içerir. İkili dosyayı kendiniz çalıştırıyorsanız ffmpeg'i paket yöneticinizle kurun (`apt install ffmpeg`, `brew install ffmpeg`, `winget install ffmpeg`).

Olmadan da diğer her şey çalışır. Videolar yüklendikleri biçimde saklanır ve sunulur, dolayısıyla yalnızca izleyicinin tarayıcısı veya uygulaması özgün biçimi destekliyorsa oynar ve süreleri eksik olabilir. `server.ffmpeg_path` özel bir `ffmpeg` dosyasını gösterebilir; `ffprobe` her zaman `PATH` üzerinden aranır.

## Ağ bağlantı noktaları

| Bağlantı noktası | Protokol | Amaç | Yapılandırma anahtarı |
|---|---|---|---|
| 4000 | TCP | API ve WebSocket | `server.http_port` |
| 3478 | UDP | Gömülü STUN/TURN | `voice.embedded_turn_port` |
| 50000-50100 | UDP | WebRTC medyası | `voice.webrtc_port_min` / `voice.webrtc_port_max` |
| 9090 | UDP | Şifreli UDP medyası (yalnızca internetten kopuk `raw_udp` modu) | `server.udp_port` |
| 3000 | TCP | Web istemcisi kapsayıcısı | compose dosyası |

UDP bağlantı noktalarını güvenlik duvarınızda açın ve sunucu NAT arkasındaysa yönlendirin. Bkz. [Ses ve aramalar](../../configuration/voice-and-calls/).
