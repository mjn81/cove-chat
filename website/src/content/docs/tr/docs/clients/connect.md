---
title: İstemciyi sunucuya bağlama
description: Cove masaüstü ve Android uygulamalarını (veya web istemcisini) kendi sunucunuza yönlendirin ya da herkese açık demoyu deneyin.
---

Her Cove istemcisi ilk açılışta bir **sunucu adresi** ister. Bu sayfa ne yazacağınızı, uygulamaların adresi nasıl kontrol ettiğini ve yalnızca bir alan adının yeterli olması için sunucunuzun ve proxy'nizin ne sağlaması gerektiğini anlatır.

## Herkese açık demoyu deneyin

Bir sunucu kurmadan önce bir göz atmak ister misiniz? **`demo.covechat.dev`** adresindeki demoyu kullanın.

- Masaüstü ve web: sunucu ekranında **Herkese açık demo sunucusunu kullan** düğmesine basın ya da `demo.covechat.dev` yazın.
- Android: `demo.covechat.dev` yazın ve **Bağlan** düğmesine basın.
- Web istemcisini doğrudan [demo.covechat.dev](https://demo.covechat.dev) adresinden açın.

Demo herkese açık ve sınırlıdır (hesap sınırları, küçük yüklemeler, kısa aramalar) ve **her gece sıfırlanır**. Asla özel bir şey girmeyin.

## Ne yazmalı

| Yazdığınız | Uygulamanın denediği |
|---|---|
| `chat.example.com` | önce `https://chat.example.com`, sonra `http://chat.example.com` |
| `https://chat.example.com` | tam olarak o, başka hiçbir şey |
| `192.168.1.20:4000`, `localhost:4000`, `nas.local` | önce `http://` (yerel ve LAN adreslerinde nadiren genel sertifika olur), sonra `https://` |
| `chat.example.com:8443` | önce `http://`, sonra `https://`, çünkü açık bir bağlantı noktası genellikle doğrudan, proxy'siz bir sunucudur |

Yollar ve sondaki eğik çizgiler yok sayılır. Uygulama adaya `/api/version` isteği gönderir, bir Cove sunucusu gibi yanıt veren ilkini kullanır ve o adresi kaydeder. Hiçbiri yanıt vermezse tek bir hata alırsınız ve adresi düzeltebilirsiniz.

:::note
Neden önce https? Bir TLS proxy'sinin arkasındaki sunucu, düz `http` isteklerini `https`'e yönlendirmeyle yanıtlar. REST çağrıları yönlendirmeyi izler, ama mesajları ve aramaları taşıyan WebSocket izlemez; bu yüzden bir `http` adresi bağlanmış gibi görünür ve sonra hiçbir şey iletmez. Önce `https` denemek bunu önler.
:::

## Sunucunuzun neye ihtiyacı var

Uygulamalar **her şey için tek bir adres** kullanır: aynı sunucu üzerinde REST API `/api/*` ve WebSocket `/ws`. Ters proxy ile bu şunun anlamı gelir:

1. Alan adınızı sunucuya yönlendiren bir DNS kaydı.
2. O alan adında HTTPS (Caddy sertifikaları kendi kendine alır ve yeniler, bu onu en kolay seçenek yapar).
3. `/api/*` **ve** `/ws` yollarının Cove sunucusuna iletilmesi, WebSocket yükseltmelerine izin verilmesi. Diğer her şey web istemcisine gidebilir. [Federasyon](../../self-hosting/federation/) kullanmak isterseniz `/fed/*` ve `/.well-known/cove/*` yollarını da sunucuya iletin.
4. Arama medyası **proxy'lenmez**: WebRTC UDP aralığını ve TURN bağlantı noktasını doğrudan açın (bkz. [Ters proxy ve TLS](../../self-hosting/reverse-proxy-tls/)).

Tüm alan adı için eksiksiz bir Caddy kurulumu:

```text title="Caddyfile"
chat.example.com {
    @backend path /api/* /ws /fed/* /.well-known/cove/*
    handle @backend {
        reverse_proxy cove-server:4000
    }
    handle {
        reverse_proxy cove-webclient:80
    }
}
```

Ve sunucunun `config.toml` dosyasında:

```toml
[server]
domain = "chat.example.com"
frontend_origin = "https://chat.example.com"
trust_proxy_headers = true   # only when a proxy you control sits in front
```

`trust_proxy_headers`, hız sınırlarının ve kayıt sınırlarının proxy'nin adresi yerine gerçek istemci adresini görmesini sağlar. İstemciler sunucuya doğrudan bağlanırken `false` bırakın, çünkü istemciler aksi hâlde adreslerini sahteleyebilir.

## Web istemcisi

Tarayıcı derlemesi, kendisi için derlendiği origin ile konuşur. Docker imajında `VITE_API_URL` değerini genel adrese ayarlayın (örneğin `https://chat.example.com`) ve kapsayıcı başlangıçta onu yeniden yazar. Yukarıdaki Caddy düzeniyle web istemcisi ve API tek bir origin paylaşır, böylece çerezler ve CORS sorunsuz çalışır.

## Sorun giderme

| Belirti | Olası neden |
|---|---|
| Anında "Sunucuya bağlanılamadı" | Yanlış sunucu, DNS henüz yayılmamış ya da sertifika henüz verilmedi (proxy'nizin `docker logs` çıktısına bakın) |
| Bağlanıyor ama mesajlar hiç gelmiyor ya da durum çevrimdışı kalıyor | `/ws` sunucuya iletilmiyor ya da proxy `Upgrade` başlıklarını düşürüyor |
| Evde Wi-Fi üzerinde çalışıyor, mobil veride çalışmıyor | Yalnızca LAN adresi açılmış; gerçek bir alan adı ve 443 bağlantı noktası yayımlayın |
| Aramalar bağlanıyor ama ses veya video yok | UDP medya aralığı ya da 3478/udp engelli; kendi sunucunuzu barındırma rehberindeki güvenlik duvarı notlarına bakın |
| Uygulama `http://` üzerinde çalışıyor ama gizlilikten endişeliysiniz | Düz `http` LAN ve test sunucuları için kabul edilir ama aktarım sırasında şifrelenmez; internetteki her şey için bir HTTPS alan adı kullanın |

## İlgili

- [Ters proxy ve TLS](../../self-hosting/reverse-proxy-tls/)
- [Docker dağıtımı](../../self-hosting/docker/)
- [Android uygulaması](../android/) ve [Masaüstü uygulaması](../desktop/)
