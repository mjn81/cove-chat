---
title: Sürüm çıkarma
description: Bakımcılar bir Cove sürümünü nasıl derler ve yayımlar.
---

## Varlıkları derleyin

```bash
make release
```

Bu; sunucuyu Linux, Windows ve macOS için (Intel ve Apple silicon) derler, masaüstü uygulamalarını derler ve her şeyi `scripts/package_release.sh` üzerinden `release/dist/` altına zip'ler.

## Yayımlama

1. Commit'i etiketleyin: `git tag v0.1.0 && git push origin v0.1.0`.
2. Etiket için bir GitHub release oluşturun ve notları yazın.
3. `release/dist/` içindeki dosyaları yükleyin:
   - `cove-server-linux-amd64.zip`, `cove-server-windows-amd64.zip`, `cove-server-darwin-*.zip`
   - `cove-desktop-mac-universal.zip`, `cove-desktop-windows-amd64.zip`, `cove-desktop-linux-amd64.zip`
   - Android APK'sı ve bir `SHA256SUMS` dosyası
4. Docker imajlarını itin: `make docker/build-multi DOCKER_USER=<name>`.

## Web sitesi

İndirme sayfası, en son sürümü derleme sırasında okur ve varlık adlarını örüntüyle eşleştirir, bu yüzden yukarıdaki adlandırmayı koruyun. Yayımladıktan sonra web sitesini yeniden derleyin (deploy iş akışı bunu `release: published` üzerinde otomatik yapar).

## Güncelleme manifesti

Her sürüm ayrıca otomatik güncelleme sistemini besler. Web sitesi derlemesi `/releases/manifest.json` (sunucuların, masaüstü uygulamasının ve Android uygulamasının ilk okuduğu kontrol noktası; GitHub releases API'si yedektir) ve sürüm başına bir kopyayı `/releases/<version>.json` yayımlar. Parçalar:

- `website/src/lib/release-manifests.ts`, derleme sırasında GitHub API'sinden en yeni on taslak olmayan sürümü ve her sürümün `SHA256SUMS` varlığını çeker.
- `website/src/lib/release-manifest.ts`, bir sürümü manifest biçimine çevirir. `SHA256SUMS` içinde sağlama toplamı olmayan bir dosya dışarıda bırakılır, bu yüzden her zaman `SHA256SUMS` yükleyin ve yukarıdaki varlık adlarını koruyun.
- `website/src/pages/releases/manifest.json.ts`, en yüksek semver'lı sürümün manifestini sunar; `[version].json.ts` her sürümü sunar.
- Sürüm iş akışının `publish` işi, web sitesi iş akışını başlatarak biter (`gh workflow run website.yml`), böylece manifest her sürümden sonra yeniden derlenir.

GitHub'a site derlemesi sırasında ulaşılamazsa `manifest.json`, `{"error": ...}` olarak yayımlanır. İstemciler bunu "manifest yok" sayar ve GitHub'a döner; böylece başarısız bir derleme asla güncellemeleri engellemez, ama bir sürümden sonra yayımlanan dosyayı kontrol edin: `curl https://covechat.dev/releases/manifest.json`.

Biçim ve güncelleme kuralları [Sunucu güncellemeleri](../../administration/updates/#manifest-biçimi) sayfasında anlatılır. Güncelleyicinin çıkışından sonraki ilk sürüm aynı zamanda onun ilk gerçek çalışması olduğundan, onu güncelleyicinin kendisinin bir testi olarak ele alın: bir test sunucusunu, masaüstü uygulamasını ve Android kurulumunu onun üzerinden güncelleyin, duyurmadan önce.
