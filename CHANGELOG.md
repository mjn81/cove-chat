# Changelog

## [0.13.2](https://github.com/cove-suite/cove-chat/compare/v0.13.1...v0.13.2) (2026-12-12)


### Bug Fixes

* bot Explore opens the profile, long command descriptions wrap, used commands show in the chat ([a6fbc38](https://github.com/cove-suite/cove-chat/commit/a6fbc3886ef97087bb3afb7efb478211bbcf5cc1))
* bot Explore opens the profile, long command descriptions wrap, used commands show in the chat ([ae87bbf](https://github.com/cove-suite/cove-chat/commit/ae87bbf70a8bc92e853b2351c49fa1cd9d3c2927))

## [0.13.1](https://github.com/cove-suite/cove-chat/compare/v0.13.0...v0.13.1) (2026-12-12)


### Features

* find listed server bots in search, bot profiles, clickable names ([07cc0c0](https://github.com/cove-suite/cove-chat/commit/07cc0c09afd38de7f7452e6037f7dd56f8a948a9))
* let members find listed server bots in search, open bot profiles and names for non-members ([1967c9e](https://github.com/cove-suite/cove-chat/commit/1967c9eb4fe42ea25957d67f79d819028b83b7be))

## [0.13.0](https://github.com/cove-suite/cove-chat/compare/v0.12.2...v0.13.0) (2026-12-12)


### Features

* **bots:** make every uploaded-bot sandbox limit tunable and let network waits not count against the event budget ([476c321](https://github.com/cove-suite/cove-chat/commit/476c321a82382cc812aed0a9b8621d7db0e2f037))
* **bots:** tunable sandbox limits, network waits don't eat the event budget ([6a772f7](https://github.com/cove-suite/cove-chat/commit/6a772f71f1191c3819d0f86cf4ca51a2a988b293))
* moderator role; admins install bots, owner manages the team ([d7ba82e](https://github.com/cove-suite/cove-chat/commit/d7ba82ef7d486d56d2262b588b0279933b4a746e))
* moderator role; admins install bots, owner manages the team ([bd0ab8e](https://github.com/cove-suite/cove-chat/commit/bd0ab8e19be98ed5fca5cffff4ad9c00d21566f3))


### Bug Fixes

* **web:** explain why a bot package cannot be installed ([b17d992](https://github.com/cove-suite/cove-chat/commit/b17d99222dcf8cd3d39db2c340420229f05c8b5b))
* **web:** say why a bot package cannot be installed, next to the Install button ([b29a88e](https://github.com/cove-suite/cove-chat/commit/b29a88e1b9b593cfc534d26fda52d4d9ceb745d3))


### Miscellaneous Chores

* release 0.13.0 ([4084949](https://github.com/cove-suite/cove-chat/commit/408494982851476f35cbd7cd5d51cf9715603cf6))

## [0.12.2](https://github.com/cove-suite/cove-chat/compare/v0.12.1...v0.12.2) (2026-12-11)


### Features

* **android:** point to the web for uploaded bots in Server admin &gt; Bots ([7dbe591](https://github.com/cove-suite/cove-chat/commit/7dbe591c14abe9b0e940f332e40d39c103efc9f9))
* **bots:** ask for the password on code bots, advertise uploads over the socket, SDK tests and docs ([d7e4847](https://github.com/cove-suite/cove-chat/commit/d7e4847ba6a16bcf9d3a67e2acbd5cb26ec24627))
* **bots:** upload bot packages with a wazero sandbox runtime, API and Go SDK ([d038684](https://github.com/cove-suite/cove-chat/commit/d038684d51d1fc426bb3b2aa5c8ee81324b8ec85))
* **ops:** official production instance at chat.covechat.dev ([620036b](https://github.com/cove-suite/cove-chat/commit/620036b2a09ae5aa86d4e959117b2fc60e18937b))
* **ops:** official production instance at chat.covechat.dev ([284cb90](https://github.com/cove-suite/cove-chat/commit/284cb9074b824659dd098231aeafe1fa86854f63))
* server admins can upload their own bots (.covebot, wazero sandbox) ([52b1bfb](https://github.com/cove-suite/cove-chat/commit/52b1bfbcefe2a9c556166a3fbc7a363cab664d33))
* verified badge for official bots ([0356fa3](https://github.com/cove-suite/cove-chat/commit/0356fa342ee9d1d4ac0db481a3b014723fd9164a))
* verified badge for official bots ([77dd9ae](https://github.com/cove-suite/cove-chat/commit/77dd9ae847841649a58f7e3b994b9bd61ca05ca4))
* **web:** admin screens for uploaded bots (upload, review, install, detail, logs) ([dfcb78a](https://github.com/cove-suite/cove-chat/commit/dfcb78a7b09499fc46cd612a2c2ca5e4edd69e4b))


### Bug Fixes

* **botrt:** give module start a floor of 10s so slow CI machines do not time out ([3032d3e](https://github.com/cove-suite/cove-chat/commit/3032d3e641fe23c59676e0ed35704a15bf1cb7fb))


### Performance Improvements

* connect the realtime socket at once and recover from drops in under a second ([681140a](https://github.com/cove-suite/cove-chat/commit/681140a2bf7bc8c814603fb53fe089831ffedd87))
* connect the realtime socket at once and recover from drops quickly ([5d91e9e](https://github.com/cove-suite/cove-chat/commit/5d91e9ea94698c8bc244fcf05e8ae5234574b192))

## [0.12.1](https://github.com/cove-suite/cove-chat/compare/v0.12.0...v0.12.1) (2026-12-11)


### Bug Fixes

* **ops:** demo reset reads .last-good like deploy.sh, pulls before down ([a5d5315](https://github.com/cove-suite/cove-chat/commit/a5d5315569ee1eb2053d8b522f2c27b9a67c5d51))
* **ops:** nightly demo reset reads .last-good like deploy.sh and pulls before going down ([a5188c3](https://github.com/cove-suite/cove-chat/commit/a5188c3b318ee7c28ecc2e135246e027f3bf15ea))

## [0.12.0](https://github.com/cove-suite/cove-chat/compare/v0.11.14...v0.12.0) (2026-12-10)


### Features

* **video:** clients use the server's video limits; measure headerless WebM uploads ([79bf1ea](https://github.com/cove-suite/cove-chat/commit/79bf1ea06f016296e3c0f48434038090ce23157b))
* **video:** clients use the server's video limits; measure the length of headerless WebM uploads ([d84edc2](https://github.com/cove-suite/cove-chat/commit/d84edc2f5c09295fd1e3d24491ab9e7c4a07d334))


### Bug Fixes

* **ci:** releases without desktop files, ci-gate on cancelled mac job, rollback image names ([e7a9f6e](https://github.com/cove-suite/cove-chat/commit/e7a9f6ec709ff3729339db8b7c5000a5b2506084))
* **desktop:** Windows version resource uses language 0409 so File Properties shows the version ([e6146fe](https://github.com/cove-suite/cove-chat/commit/e6146fe6db4459eace57a2f1d854a6501aaca00d))
* **postgres:** retry conflicting transactions for a time budget, not a fixed number of attempts ([a8bb5a8](https://github.com/cove-suite/cove-chat/commit/a8bb5a85c3de48ef4ac5b92e8c7dc58d5cc2fc05))
* **release:** publish from a draft only once files are attached, tolerate a missing macOS build, roll back to the images actually deployed ([8d002df](https://github.com/cove-suite/cove-chat/commit/8d002df1fb2a21792bad83dc9e07f45c25aa5e6b))
* **storage:** harden S3 storage and delete stored files with their messages ([e5117cc](https://github.com/cove-suite/cove-chat/commit/e5117cc8e01a1141ce265a035410c0cf480f4180))
* **storage:** harden S3 storage and delete stored files with their messages ([d1943bf](https://github.com/cove-suite/cove-chat/commit/d1943bf017b28df108ce759ee92dd7b87f65b5ab))
* **tests:** flaky slow mode, SFU and Postgres tests ([a70f0c8](https://github.com/cove-suite/cove-chat/commit/a70f0c8a885fe73d2538f1c820484023d5673e61))
* **tests:** wait for the admin's typed message before counting in the slow mode scheduled test ([8586f66](https://github.com/cove-suite/cove-chat/commit/8586f668c8e95093a4c50a8910a7deae3aea2236))
* **tests:** wait for the state, not a guessed time, in the SFU unpublish test and give test clients a deep signaling queue ([53f977e](https://github.com/cove-suite/cove-chat/commit/53f977e6bfff921c0c8cf3eb0f06966a6e5fb959))
* **version:** server default tracks VERSION; Windows exe version resource ([1e44304](https://github.com/cove-suite/cove-chat/commit/1e443042cdccbfca2c9681c5e7908dc4a903d3fd))
* **version:** unstamped server builds report the version in the VERSION file ([01482a5](https://github.com/cove-suite/cove-chat/commit/01482a5dfe7438996723783e3fbf991ba8d166e0))
* **web:** recorded video messages rejected as too long ([5ba4d8c](https://github.com/cove-suite/cove-chat/commit/5ba4d8cf95b0cd483656aa57118f23499f6f7d65))
* **web:** stop rejecting recorded videos as too long ([1fbd6de](https://github.com/cove-suite/cove-chat/commit/1fbd6de56707a8506f29a331a12cb58e120fb2e0))


### Miscellaneous Chores

* release 0.12.0 ([1e62aab](https://github.com/cove-suite/cove-chat/commit/1e62aab2231f85f11ba9e227fcc92ae95e38dd0b))

## [0.11.14](https://github.com/mjn81/cove-chat/compare/v0.11.13...v0.11.14) (2026-12-09)


### Features

* **android:** chat-start doodle replaces channel-welcome, no-files crab without the half-removed ball (same data as web) ([533dcc3](https://github.com/mjn81/cove-chat/commit/533dcc3f8a77673128f939bca7017fdadb1b27ce))
* **android:** federation tab in the server admin panel ([3b4d256](https://github.com/mjn81/cove-chat/commit/3b4d2562fa47d09c93638916e5dc2d70180fc6d8))
* **android:** icon style setting (Standard default), chat-start doodle, no-files fix, Telegram tail ([f44c835](https://github.com/mjn81/cove-chat/commit/f44c835c34f60f3945bf575f059ba3b67e6d5745))
* **android:** icon style setting, Standard by default, Hand-drawn optional (CoveStyledIcons everywhere, CompositionLocal at the root, Appearance row with preview, en/fa/ar/ru/tr) ([2b0b6db](https://github.com/mjn81/cove-chat/commit/2b0b6db1e0757d3c7d9c8b1121353c8a32a89bc1))
* **android:** Join with invite link in the + menu; hint in the search placeholder ([40e1f22](https://github.com/mjn81/cove-chat/commit/40e1f226ccc8df7eba168c27762067a6f1c3e503))
* **android:** moderation queue for admins and channel owners ([2f6eaa8](https://github.com/mjn81/cove-chat/commit/2f6eaa850aac511bc34d34d0af577c51f7d1fa84))
* **android:** round 4 parity with web ([ca2af2a](https://github.com/mjn81/cove-chat/commit/ca2af2a795577a003ff5f27bc03fd8d51c37bd9c))
* **android:** round 4 parity with web (fitted bubble tail, own-message ticks, plain send with long-press schedule, slow-mode exempt hint, link-preview footer, account header card, forward spacing, cups doodle, plurals) ([df5c40c](https://github.com/mjn81/cove-chat/commit/df5c40c0996779ac8ff2999b94a464da4afa4b10))
* **android:** seen-by row moves from under the bubble into the long-press menu ([629ee93](https://github.com/mjn81/cove-chat/commit/629ee9328569370fb26e290100a5bb4e5d70dc9c))
* **android:** seven new wallpapers (Coastal, Botanical, Mythic, Memphis, City, Studio, Science), balanced 3-stop gradients, doodle empty states with the web's plain copy in five languages ([5ef50db](https://github.com/mjn81/cove-chat/commit/5ef50dbe171817e28c894d455979b4978418da60))
* **android:** Tidewater Harbour Blue palette, coral unread badges, Cove icon pack replaces Material icons ([e6d7681](https://github.com/mjn81/cove-chat/commit/e6d76812b1fcc26990259a12bb7b3ed925eaddce))
* **android:** Tidewater logo, wallpaper clearing and readable pills, curved bubble tail, split send control, read-only composer notice, tests ([a93f38d](https://github.com/mjn81/cove-chat/commit/a93f38d6eb31a4783408c1a5229d2dfe18473fd7))
* **android:** Tidewater redesign ([ea6633d](https://github.com/mjn81/cove-chat/commit/ea6633d5e68d059668357c98cec3239a958ab107))
* bot marketplace ([7199de6](https://github.com/mjn81/cove-chat/commit/7199de61f87bdb4fb70a8bf1af1d25ccd5bf6a9c))
* **bots:** sub-bots created by bots, with a per-bot limit and visible tags ([ec064dd](https://github.com/mjn81/cove-chat/commit/ec064dd4982dba5978026bee4fea99772789edae))
* **bots:** sub-bots created by bots, with a per-bot limit and visible tags ([f498a4e](https://github.com/mjn81/cove-chat/commit/f498a4eca496135582b5630859743754c13c1666))
* **desktop:** Harbour Blue app and taskbar icons, Tidewater window and tray colours ([22f88ab](https://github.com/mjn81/cove-chat/commit/22f88ab4d572932bed1dadbfdbdfe222cf222d66))
* **icons:** Cove icon pack (SVG, React, Android drawables, Compose ImageVectors) ([61388c1](https://github.com/mjn81/cove-chat/commit/61388c1ff00e26422a3a6e4a721765f2b3842c39))
* **icons:** Cove icon pack (SVG, React, Android, Compose) ([88af769](https://github.com/mjn81/cove-chat/commit/88af769d464c8d578cc362574af4d42c9be74830))
* **icons:** standard and hand-drawn icon styles, standard is the default ([f9e2484](https://github.com/mjn81/cove-chat/commit/f9e2484167724658712f7ae57d12d2e0c54da0af))
* let server admins turn Whisper off ([a42ffa2](https://github.com/mjn81/cove-chat/commit/a42ffa22841f1a25f97221ac3bbdd920d5289a85))
* let server admins turn Whisper off ([114c9c0](https://github.com/mjn81/cove-chat/commit/114c9c04145c025f54a45b2684b2f30ce91466c3))
* **marketplace:** bot marketplace with signed catalog, declarative engine, admin UI and website page ([b065a5d](https://github.com/mjn81/cove-chat/commit/b065a5d4f1dd76e01df8b8a987923671edec0c16))
* **marketplace:** installed bots wear the catalog avatar, avatars served and embedded by the server ([4bf7ee3](https://github.com/mjn81/cove-chat/commit/4bf7ee31fe742e2c8f57d01da4618ee75825d0c4))
* open an invite link by pasting it into the conversation search ([3598faa](https://github.com/mjn81/cove-chat/commit/3598faaf2fd4614104a627b7fb69348d3c4a4518))
* **seo:** per-locale titles and descriptions, FAQ and breadcrumb structured data, sitemap hreflang, faster first paint ([d16f8d7](https://github.com/mjn81/cove-chat/commit/d16f8d75efcaea8907b5b60de2b6de59bbd1b104))
* **seo:** website SEO, README and GitHub discoverability ([b223152](https://github.com/mjn81/cove-chat/commit/b223152a8384330a38217a5d0ee11c2d0b38a37f))
* walkie-talkie doodle at the start of a direct message (web, Android) ([6824ce8](https://github.com/mjn81/cove-chat/commit/6824ce8d30657685546982be12dd22f89c4accf0))
* **web,android:** walkie-talkie doodle at the start of a direct message ([1d100cb](https://github.com/mjn81/cove-chat/commit/1d100cb27b2ece15b9559caf761cb791c11fc366))
* **web,desktop:** Cove icon pack in client-web, wallpaper clearing, Harbour Blue desktop icons ([4550709](https://github.com/mjn81/cove-chat/commit/455070982ccf3ebe4eeb7c677711cce8139733a3))
* **web:** account header is one card; camera is a corner badge, thin cut-out ring, name beside the avatar, [@handle](https://github.com/handle) ([42dbdd0](https://github.com/mjn81/cove-chat/commit/42dbdd06d16b86387ec1c88095859a36d4926f03))
* **web:** balanced three-colour wallpapers, smooth bubble tail, split send/schedule control, centred avatar glyphs, Cove avatar in profile, composer notices, readable empty pane ([6fc259f](https://github.com/mjn81/cove-chat/commit/6fc259ff15265e0b7e3b478a93192a0eadc2d489))
* **web:** chat-start doodle (two cups on a string) replaces the pier, clean the no-files crab claw ([393ba45](https://github.com/mjn81/cove-chat/commit/393ba45323b6171ee411a0300cb38a521746de6f))
* **web:** empty chat page doodle and clearer online status picker ([4384e66](https://github.com/mjn81/cove-chat/commit/4384e663265476df1b3ef1642666e64561ac489b))
* **web:** empty chat page doodle, stronger selected state in the online status picker ([368eee8](https://github.com/mjn81/cove-chat/commit/368eee85a27d10eebb25dc80e3d62392773fd366))
* **web:** Join with invite link in the + menu; hint in the search placeholder ([8e42d78](https://github.com/mjn81/cove-chat/commit/8e42d7889ebfdcb7b97e9ec9a6ce83db22d3641e))
* **web:** new chat patterns registered, illustrated empty states, 404 rebuilt, copy in five languages ([72fa389](https://github.com/mjn81/cove-chat/commit/72fa389bb9e9f2703642c23aea45ad5b9add618a))
* **web:** recolour the Cove logo bubble to Harbour Blue ([70ca4d7](https://github.com/mjn81/cove-chat/commit/70ca4d7e6181f68fa7fc98072c6bd167304ec89d))
* **web:** richer wallpaper packs, 60+ distinct motifs per tile from two sheets each, thin lines emboldened, solid blobs hollowed ([2708d20](https://github.com/mjn81/cove-chat/commit/2708d2065a43f47bebc1fb4aea22efbfa0ca95e9))
* **web:** seamless tiles for 7 new chat patterns and Tidewater design sources ([e3459f1](https://github.com/mjn81/cove-chat/commit/e3459f1d119bd1bfe06bfd567922bb0968fa4fb2))
* **web:** send button is a plain round button; schedule via right-click, long press, and the + menu ([7a3fde8](https://github.com/mjn81/cove-chat/commit/7a3fde81df91731464f32af0b7b4a7d245fc724c))
* **web:** sent, seen, sending and failed status marks in every own message's time row ([4a6a9bc](https://github.com/mjn81/cove-chat/commit/4a6a9bc454de63009b5f23e5811e3898c95dcd27))
* **website:** hand-drawn hover and focus for buttons and links ([c1bf5fd](https://github.com/mjn81/cove-chat/commit/c1bf5fdac05ed9b18adbe715c1f0524218f5d575))
* **website:** Tidewater landing redesign (Harbour Blue) ([de51b98](https://github.com/mjn81/cove-chat/commit/de51b9868af1d392c4a988460d5d1e3150209fb8))
* **website:** Tidewater landing redesign in Harbour Blue ([4dd9e64](https://github.com/mjn81/cove-chat/commit/4dd9e64d9a3ae4aa385536291da27791b7fd7f2f))
* **web:** slow mode hint tells owners and admins they are exempt ([35ca413](https://github.com/mjn81/cove-chat/commit/35ca413e8446bff07b03c282bf98e66cb84625c9))
* **web:** soft clearing in the wallpaper instead of a card behind the empty-chat and chat-intro text ([59afc20](https://github.com/mjn81/cove-chat/commit/59afc2029d1e6e01c4d5eff0efdfb7c2d208699c))
* **web:** swap lucide-react for the Cove icon pack ([3971486](https://github.com/mjn81/cove-chat/commit/3971486d54f8342d79dd7a1b8003dd12a89266dc))
* **web:** three new motifs in each of the 7 wallpaper packs ([bdf3de0](https://github.com/mjn81/cove-chat/commit/bdf3de0261e8b9c8f092964bb36f754ad375149b))
* **web:** three new motifs per wallpaper pack from a new Recraft sheet, tiles and Android patterns regenerated ([4eba011](https://github.com/mjn81/cove-chat/commit/4eba0114e83581c0897fddcef1afa992ded015c9))
* **web:** Tidewater default palette, accent-brand token, calmer blue wallpaper gradient ([db9d57a](https://github.com/mjn81/cove-chat/commit/db9d57a9bd8668bfccbd5b1e6ba6f6bac4bb1cce))
* **web:** Tidewater redesign (Harbour Blue palette, 7 patterns, illustrated empty states) ([002f6ae](https://github.com/mjn81/cove-chat/commit/002f6ae42d1c80add428d70531cb5a9b7d7d1405))
* **web:** time and ticks go under the link preview card, right-aligned ([b183fc4](https://github.com/mjn81/cove-chat/commit/b183fc4076b7f44ed733a932af6bc82e44839067))


### Bug Fixes

* **admin:** keep the Whisper switch on the right of its row, shorter description ([b629502](https://github.com/mjn81/cove-chat/commit/b6295024e485d6776a9f099b40becb39547b7cbc))
* **android,desktop:** parity with the Tidewater web client ([50ec073](https://github.com/mjn81/cove-chat/commit/50ec073c9aedafdf6072c98d5148ce33bb5e804f))
* **android,desktop:** status picker selected state, centred empty-chat start block, window background follows the theme ([e2509f2](https://github.com/mjn81/cove-chat/commit/e2509f2495ffa1f808f0bea7ae5d71120685a2ae))
* **android:** account banner defaults to the theme primary like the web, web banner presets; re-shot QA screenshots ([c0c96e8](https://github.com/mjn81/cove-chat/commit/c0c96e8da2d2f8acd5fde16f97312693fcab2a08))
* **android:** account header avatar row height, round 4 QA screenshots ([71d28cf](https://github.com/mjn81/cove-chat/commit/71d28cf9ca566e79b199b3ae7a129f3dd03a5e48))
* **android:** clearing sized from the text block, Saved avatar uses primary like web, 14dp bubble gutter so the tail reads, stronger split send control, round-2 QA shots ([9dc40f6](https://github.com/mjn81/cove-chat/commit/9dc40f60efd53ed9d7d4d08d4ba079d60c9a8641))
* **android:** larger ringed reader avatars in the seen row, Arabic comma between names in fa and ar ([af51e36](https://github.com/mjn81/cove-chat/commit/af51e36f55233863ed52a58c1334ff53bdfa4715))
* **android:** resolve the real lint errors ([69270b5](https://github.com/mjn81/cove-chat/commit/69270b56b02027dd57080c405af7c4b34df4512f))
* **android:** seen-by row moves into the message long-press menu ([05abdaa](https://github.com/mjn81/cove-chat/commit/05abdaa7fa0fa8e003690098c2761b4decdb3dd1))
* **android:** sticker patterns keep their white fills (memphis was blank), centred intro text, QA screenshots ([10021b5](https://github.com/mjn81/cove-chat/commit/10021b559b36360fbd3b26e8ad25a7506da38d4d))
* **android:** Telegram-shaped bubble tail (10x20, blunt rounded tip 8.6dp out), 12dp row gutter ([bd0bba9](https://github.com/mjn81/cove-chat/commit/bd0bba93810ecd3bf1fb71bbde77b0c1ec604269))
* **android:** trailing backslash is no longer part of a link ([1e428f9](https://github.com/mjn81/cove-chat/commit/1e428f90e7d8eef4293d1928dc256932dd4fe329))
* **android:** trailing backslash is no longer part of a link ([5e35292](https://github.com/mjn81/cove-chat/commit/5e35292ff89e760d0b525c9504352bc99a15f361))
* **android:** UI polish - slide transitions, palette icon, smooth clearing glow, invite card time, bigger ticks, Files in chat menu ([56c82c7](https://github.com/mjn81/cove-chat/commit/56c82c7bc74774644dafa6cde47ad1a9186d5741))
* **icons:** standard Android icons joined their strokes with a relative moveto, so check-check, close, send, arrows and 50 more drew wrong; start each element absolute ([dfa8719](https://github.com/mjn81/cove-chat/commit/dfa8719a2783938365da53f08e377874119c8b8a))
* **marketplace:** satisfy golangci-lint (EqualFold, unused helpers, avatar cache test) ([3942ffc](https://github.com/mjn81/cove-chat/commit/3942ffc11521e2d0a1ca7e2a83bff84bcb6044db))
* select chevron inset, rail footer aligned with composer, calmer Paper wallpaper ([651695d](https://github.com/mjn81/cove-chat/commit/651695d1be20494029d8a4ef2cd824c4518db845))
* **web,android:** quieter, warmer Paper wallpaper (hue 35, opacity 0.2) ([7fbfedd](https://github.com/mjn81/cove-chat/commit/7fbfedd3f5e1d9613175afaa937ef20ca60108d9))
* **web,android:** select chevron inset, rail footer height matches composer row, calmer Paper wallpaper ([77c548f](https://github.com/mjn81/cove-chat/commit/77c548f1f7b1c2feb95e573147be0af30d28f01d))
* **web:** an invite link survives sign-in and sign-up ([40b8bc5](https://github.com/mjn81/cove-chat/commit/40b8bc583a1c77949e109c8bcfb0600bd529265a))
* **web:** bubble tail fitted numerically to the Telegram reference (IoU 0.996, max 0.14pt) ([ac87f58](https://github.com/mjn81/cove-chat/commit/ac87f583d34bc5d2a7d9c4ee7d652be311aa66d7))
* **web:** bubble tail matches Telegram, a short concave flick with a small rounded tip ([e678a6a](https://github.com/mjn81/cove-chat/commit/e678a6aa1516b7168b1553629c530050f55f6f8e))
* **web:** bubble tail with a concave underside and rounded hook tip, like Telegram ([96dbaf8](https://github.com/mjn81/cove-chat/commit/96dbaf8a2df74a3763e89760c12f0e1e5884bad8))
* **web:** chat-start doodle cups no longer show the old string's slit in light themes ([081128c](https://github.com/mjn81/cove-chat/commit/081128c3c70d4784c1d745657f13d4182f1316d3))
* **web:** contained invite card in chat bubbles ([fb5baaa](https://github.com/mjn81/cove-chat/commit/fb5baaaf7fd438e8a5599fcfe9a4d4e51887e798))
* **web:** contained invite card in chat bubbles; backslash no longer part of a link ([a922283](https://github.com/mjn81/cove-chat/commit/a9222837d68be6b8f6649211eead380d9c3b59ed))
* **web:** forward dialog spacing, even insets and 56px rows ([bebf885](https://github.com/mjn81/cove-chat/commit/bebf885e4e15e187dac0bf5675a4a6473a093fba))
* **web:** let the 'Seen by' menu row wrap, add QA screenshots ([fb20e7d](https://github.com/mjn81/cove-chat/commit/fb20e7d809a216f2048bff0db087e5a4044f710e))
* **web:** move 'Seen by' from a row under the bubble into the message menu (readers submenu in groups, seen time in DMs) ([90cf2c5](https://github.com/mjn81/cove-chat/commit/90cf2c5107eafcf50317cfaf6d05e9a565f1b685))
* **web:** new wallpaper packs scattered like the originals ([8cfce41](https://github.com/mjn81/cove-chat/commit/8cfce41327d781b030690e543db6fe37ac79f845))
* **web:** new wallpaper packs scattered like the originals, rotated and resized motifs, no empty patches ([f1964c9](https://github.com/mjn81/cove-chat/commit/f1964c96592e04c6ae0866d00584ff83ee7fe25f))
* **web:** no hairline at the top of the bubble tail join ([8b84993](https://github.com/mjn81/cove-chat/commit/8b84993a3e342af2054fececd9f890070194303b))
* **web:** one AvatarInitial primitive centres every initial circle by its measured ink ([1a477da](https://github.com/mjn81/cove-chat/commit/1a477dacef1f0c28f2795f4788879235d27351c2))
* **web:** plain copy, no stray doodle blobs, evenly weighted new wallpaper tiles ([91a5bd0](https://github.com/mjn81/cove-chat/commit/91a5bd0de43c27ba933aab02886a666276ee529d))
* **web:** proper singular and Arabic plural forms for counts ([d833866](https://github.com/mjn81/cove-chat/commit/d833866fca228c4ef804540a669d44269af24afc))
* **web:** readable composer notice and chat intro card, restriction tests, round-3 QA shots ([ed75dda](https://github.com/mjn81/cove-chat/commit/ed75ddad9c0c6edfdb700365a7625d20a4abcb46))
* **web:** server select hero scrolls on short screens, footer in flow ([0752bdc](https://github.com/mjn81/cove-chat/commit/0752bdca23cff557a545406536bf7a137b760a0b))
* **web:** show the start block in every empty chat ([49eca1d](https://github.com/mjn81/cove-chat/commit/49eca1d808b7cf0ade0d6e3d58cee5bcc6396955))
* **web:** show the start block in every empty chat once its history has loaded ([b27f331](https://github.com/mjn81/cove-chat/commit/b27f331a7750e7b5db71fd68f99ab211f1dcfbc5))
* **web:** show who has seen a message in its menu, not under the bubble ([1efda35](https://github.com/mjn81/cove-chat/commit/1efda35ddc93438d5abaf9562db0cb715f50f2ac))
* **web:** signing out empties the query cache ([873b9d8](https://github.com/mjn81/cove-chat/commit/873b9d8d0d5f3bfaf020496e3c4044c79863dd45))
* **website:** hand-drawn button outline hugs the pill and uses palette colours ([a6cbb27](https://github.com/mjn81/cove-chat/commit/a6cbb278a5d71cc43e51b878cdf80d47b1f3c2a4))
* **website:** menu close, centred stacked layouts, calm motion, plainer copy ([aab7b9e](https://github.com/mjn81/cove-chat/commit/aab7b9e153535fe80b84b116b2ed1429c2b2f5a5))
* **website:** tighten docs header logo gap ([0c70f55](https://github.com/mjn81/cove-chat/commit/0c70f55b6032b92c3618518fead1ce09adef4521))
* **website:** tighten docs header logo-to-title gap ([87d60c6](https://github.com/mjn81/cove-chat/commit/87d60c608ac1bd3f05c38a4a0b9590abbd996564))
* **web:** Telegram-style bubble tail ([9b27c98](https://github.com/mjn81/cove-chat/commit/9b27c98799a4ff7c4f80c849282aa502b7eae306))
* **web:** the reaction picker opened from the message menu no longer closes a frame after it opens ([ea368a7](https://github.com/mjn81/cove-chat/commit/ea368a71dcfb88f5559316b4bc3ffc520e8ea3d4))
* **web:** wallpaper motifs the size and spread of the originals, one def per motif with the stroke on each use, tiles 50-190 KB ([7e07708](https://github.com/mjn81/cove-chat/commit/7e077084e804af6a7d3f829af3edd8b1eebacd46))


### Performance Improvements

* **api:** channel list reuses the memberships it already read; measure mean over 200 calls ([ba91ef8](https://github.com/mjn81/cove-chat/commit/ba91ef83e18d6cc1df2c74c170e7b963a4909254))
* **api:** read each user once per channel list request ([c3b4cf9](https://github.com/mjn81/cove-chat/commit/c3b4cf9eda9a1bd73380ceb71c794ee0d9cd8a22))
* **web:** load translations of other languages on demand ([b0d6e48](https://github.com/mjn81/cove-chat/commit/b0d6e48a1df1c38f22897611ab2474892872b1e7))
* **web:** long chat lists reorder without per-row layout animation; add channel list measurement ([1e26c68](https://github.com/mjn81/cove-chat/commit/1e26c68c060d6bfafc0648ed4597f5d8bcda7c45))
* **website:** smaller landing font subsets (Latin, Persian, code), search snippet length tests ([e2ea578](https://github.com/mjn81/cove-chat/commit/e2ea5789c816caa245dc3955dbe1024e35a64f10))

## [0.11.13](https://github.com/mjn81/cove-chat/compare/v0.11.12...v0.11.13) (2026-12-07)


### Features

* **android:** chat bubbles (Telegram geometry, tails, grouping), Telegram-style wallpaper, WCAG field contrast, message layout setting ([c1237e4](https://github.com/mjn81/cove-chat/commit/c1237e4479ba10a7aae1776932b6d42ebe9e932e))
* **android:** compact account screen (short banner, photo thumbnail row, grouped fields, segmented presence, About me counter) and LTR-isolated [@name](https://github.com/name) in RTL placeholder ([53f1c23](https://github.com/mjn81/cove-chat/commit/53f1c239cb1bbb222e9801faa1fea49a89ca2eb5))
* **android:** filled full-height swipe action strip instead of the round badge ([c634f61](https://github.com/mjn81/cove-chat/commit/c634f619c31490dfbdabcae7b5eb2101a2ed4ddd))
* **android:** Layout direction setting (Match language / Left to right / Right to left) ([8f52b02](https://github.com/mjn81/cove-chat/commit/8f52b02c68616ffad7b03812183f6e24add56dfc))
* **android:** mark the matched word in the message the search is on ([3354583](https://github.com/mjn81/cove-chat/commit/335458323b0890049b8e4c9aba39b48daab2ba60))
* **android:** mirror the web palette tokens (Cove default, selectable Telegram theme); links use the link token, swipe reply fill is primary, muted badges use muted-foreground, read ticks use the tick token ([fab7543](https://github.com/mjn81/cove-chat/commit/fab754336dd57eb37b4a8baa2c971820ff83556a))
* **android:** re-pixel image upload card and swelling file pill in theme colours, soft borders on the chat and GIF search fields ([77d6ce8](https://github.com/mjn81/cove-chat/commit/77d6ce85d52b9e3d37d73a1fdef2763dc23cfb0e))
* **android:** ticks stay put during swipe, media controls stay LTR in RTL, Telegram-style link preview card, content-direction file names ([f81fa55](https://github.com/mjn81/cove-chat/commit/f81fa5554385635cc236138ff025aa78027b21a2))
* **android:** upload cards match the web re-pixel card and goo file pill ([4151d25](https://github.com/mjn81/cove-chat/commit/4151d25bbd863ef636041dcf711dd0d9341682cf))
* **android:** upload progress cards (image develops, file pill), audio/document attachment cards ([56a316c](https://github.com/mjn81/cove-chat/commit/56a316c0c3196b85d0449df47533dd71fe509da3))
* **android:** vivid default palette mirrored from the web owner-UI PR ([25ad6bd](https://github.com/mjn81/cove-chat/commit/25ad6bd6d28b12de0a7d60cffe570fa5ac10f437))
* **android:** warm default palette (paper/stone light, warm charcoal dark) ([4fab853](https://github.com/mjn81/cove-chat/commit/4fab853590ae8a2defb0fd0be0ec2172fc865e9d))
* bubble outlines (no shadow), Telegram-style wallpaper (gradient through the doodle pattern, --chat-background / --chat-pattern-fill hooks), 3:1 field boundaries and focus rings, default pattern for Cove and Telegram ([01da423](https://github.com/mjn81/cove-chat/commit/01da42317c79fda4d3adf6e7b661127c0828ff97))
* calm wallpaper (muted stops, 1.15-1.9:1 pattern), Telegram-style time and ticks (trailing spacer, on the reactions row when reacted), reaction pills readable inside own bubbles ([b4543ed](https://github.com/mjn81/cove-chat/commit/b4543edd97e4b6e1c388c6ee30e27cff0c7cae33))
* chat intro block readable over photo backgrounds ([a12ae0e](https://github.com/mjn81/cove-chat/commit/a12ae0e3ffced8d4de2b67d6c0200f3fb93bdc9a))
* **chat:** emoji reactions on messages ([74ecb14](https://github.com/mjn81/cove-chat/commit/74ecb14dc79ee8a66bdcfdce5c3a23682a4ee728))
* **chat:** emoji reactions on messages ([f6c11f6](https://github.com/mjn81/cove-chat/commit/f6c11f6e6ca28d54ac2360f3cee8bd18b3eb98c4))
* **chat:** mention notifications with [@everyone](https://github.com/everyone) and [@here](https://github.com/here) ([4c78f49](https://github.com/mjn81/cove-chat/commit/4c78f4942ad4d5d8e43c5dad4caa08de6f219c5d))
* **chat:** mention notifications with [@everyone](https://github.com/everyone) and [@here](https://github.com/here) ([378d02e](https://github.com/mjn81/cove-chat/commit/378d02e5ed09d5657b8aef32da9449fb4f8c5bac))
* **chat:** new-messages divider with jump to first unread, and Seen receipts ([36e466c](https://github.com/mjn81/cove-chat/commit/36e466c35dd4d3c29abfe69595d8d629eac06457))
* **chat:** new-messages divider with jump to first unread, and Seen receipts ([1ac2f78](https://github.com/mjn81/cove-chat/commit/1ac2f78e0fcd879bf6ce6f97ef6dc8a22ae2c11a))
* **chat:** publish shifted pins, clear history for Saved Messages, translate labels ([230be48](https://github.com/mjn81/cove-chat/commit/230be48e8cda8db7de2fa483725d6d6ac56f37d8))
* **chat:** Saved Messages ([f8e8eea](https://github.com/mjn81/cove-chat/commit/f8e8eeae59af46b50600a4628e8f9162b79bb37c))
* **chat:** Saved Messages, a private self-chat with a Save action on every message ([71cb659](https://github.com/mjn81/cove-chat/commit/71cb659181ec4f96805e29d745a84a3d91e529f0))
* **chats:** per-chat mute, pinned and archived chats synced across devices ([3527ff1](https://github.com/mjn81/cove-chat/commit/3527ff14aa2bcd35c05d08fcedc8692c6e4f2358))
* **chat:** typing indicators on web and Android ([338fb6d](https://github.com/mjn81/cove-chat/commit/338fb6dd87a32b7862491b649aeae7aadf7b1f8a))
* custom calendar and time picker across web and Android ([760ed01](https://github.com/mjn81/cove-chat/commit/760ed01d74e97230bcb623e293b99a0d5b91fcc7))
* custom calendar and time picker across web and Android ([a4e14f5](https://github.com/mjn81/cove-chat/commit/a4e14f5dafca06351e548e99798d6cded7d712fa))
* deeper own-message tint so own bubbles read at a glance (Cove light, Telegram light) ([40c7e64](https://github.com/mjn81/cove-chat/commit/40c7e64a7361107124f39906b6c3a2d06ba0ada9))
* every theme gets a calm wallpaper derived from its palette (default pattern for all, custom themes included) ([3a1f6eb](https://github.com/mjn81/cove-chat/commit/3a1f6ebf44994a4bd07d9a0f5855343d1b708d8c))
* export chat (HTML, JSON, Markdown, optional ZIP with attachments) ([c9d9365](https://github.com/mjn81/cove-chat/commit/c9d9365b405e56d52d3bf071016f31bf6e8fb7f7))
* export chat (HTML, JSON, Markdown, optional ZIP) ([3d6ca66](https://github.com/mjn81/cove-chat/commit/3d6ca66e7da2663ace4d0a12a51ab01cd9aefac5))
* GIF search (server-proxied GIPHY picker, web and Android) ([edc466e](https://github.com/mjn81/cove-chat/commit/edc466e2b9a88e956ed600e20487e4f261ccd536))
* GIF search (server-proxied picker, web and Android) ([a4399eb](https://github.com/mjn81/cove-chat/commit/a4399eb38e0e1f794d6d588dd08e7613f5e6ae20))
* Layout direction setting (match language / LTR / RTL) routed through one resolver ([14013d2](https://github.com/mjn81/cove-chat/commit/14013d27992030a55d73e7111bc6843df3b0c635))
* **link-previews:** secure link previews ([1f2a7f7](https://github.com/mjn81/cove-chat/commit/1f2a7f791aa384011600a907c8bc0e82079c5ed7))
* **link-previews:** secure link previews built by the sender and sent inside the encrypted message ([c555f53](https://github.com/mjn81/cove-chat/commit/c555f53fb80fba380d545d324781731aacb503f1))
* message bubbles (Telegram style) with a Bubbles / Rows setting, media as the bubble, no bubble in bubble ([140d38f](https://github.com/mjn81/cove-chat/commit/140d38fe06589ce9fd59c86ff41d5a907b81db4a))
* one reaction per user, message context menu, calmer seen-by, swipe and badge polish, flush composer bar ([698c432](https://github.com/mjn81/cove-chat/commit/698c432d8dee267bd844483c09ad288eebeb5efc))
* **pins:** pinned messages per chat ([221a98f](https://github.com/mjn81/cove-chat/commit/221a98f77f9b1a01179d986ead69dfb743ac556d))
* **pins:** pinned messages per chat on server, web and Android ([3ec90f7](https://github.com/mjn81/cove-chat/commit/3ec90f75d15c7636b15d380fcc7ca93770534a0d))
* **polls:** polls with encrypted options, per-index votes and anonymous mode ([5987d03](https://github.com/mjn81/cove-chat/commit/5987d03d3443da5107b07cc10f9eb97899daf2a3))
* **polls:** polls with encrypted question and options, per-option-index votes, anonymous mode ([aa8ba29](https://github.com/mjn81/cove-chat/commit/aa8ba29f179cc1e574c139998d247168082d089f))
* Preview in app carries the chat background; bubble outline colours leave the editor ([bb7bde2](https://github.com/mjn81/cove-chat/commit/bb7bde2e289ab7c43fb4fe01350be38785b727c0))
* **push:** opt-in Web Push and UnifiedPush wake-ups for offline members ([7233327](https://github.com/mjn81/cove-chat/commit/7233327c5e1f11eb755a96e5b4c1e988ffde558d))
* **push:** opt-in Web Push and UnifiedPush wake-ups for offline members ([6fc50a1](https://github.com/mjn81/cove-chat/commit/6fc50a11b968b87e6e5475d24e4d1b0f46845208))
* real re-pixel upload effect (1-bit, grey dither, colour pixel grid, sharp) from theme colours; pill follows the new reference ([4998e50](https://github.com/mjn81/cove-chat/commit/4998e502ac970988b1cf6ab7b02e449823954b9b))
* refresh default theme, redesign shared files panel and DM profile, flatten nested boxes ([3a2aec1](https://github.com/mjn81/cove-chat/commit/3a2aec10dfe3fb6a625fc1b6724d079d6884ed76))
* report message/user and per-channel slow mode ([e55f2e2](https://github.com/mjn81/cove-chat/commit/e55f2e2548dd6dae7fbbb6d7974bcee492c47860))
* report message/user and per-channel slow mode (backend, web, Android) ([7473316](https://github.com/mjn81/cove-chat/commit/74733168310eb7b674fdce035b7e2e65f4fcf671))
* scheduled messages ([7ae4cb5](https://github.com/mjn81/cove-chat/commit/7ae4cb5de9adbde10d7205bdf16568d85723eea3))
* scheduled messages (backend, web, Android) ([dbd7508](https://github.com/mjn81/cove-chat/commit/dbd7508986416f73d722ca1757d262b3c30ea1a2))
* show GIFs and animated images as GIFs (web, Android) ([18ed98e](https://github.com/mjn81/cove-chat/commit/18ed98efdf49ed549f1ed652b22ba76ab8e5f614))
* synced drafts (backend, web, Android) ([cbce5de](https://github.com/mjn81/cove-chat/commit/cbce5de492d70a9d16d19cc73e60756e312b3bb0))
* synced drafts (backend, web, Android) ([c529346](https://github.com/mjn81/cove-chat/commit/c529346dd2a07bc568896f70400e588c874ff331))
* Telegram bubble geometry (15px/6px radii, SVG tail on the last bubble, 1px soft shadow, no border), softer field borders (45%, solid on hover, ring on focus), larger bubble padding ([ecec6af](https://github.com/mjn81/cove-chat/commit/ecec6afcbd4218e40a30fca60cfc0d3d9ce0c393))
* Telegram-style Cove default palette, Telegram built-in palette, link/message/tick tokens ([23e35a5](https://github.com/mjn81/cove-chat/commit/23e35a57f713511290be5cab49340bdcf4920414))
* theme refresh, files panel redesign, full DM profile, flatter settings ([d948257](https://github.com/mjn81/cove-chat/commit/d948257862ca6285cca99b808ceaec4294163990))
* **theme:** vivid graphite palette, hover and selected tokens with tests ([101a0bd](https://github.com/mjn81/cove-chat/commit/101a0bd36bf9862fc35c6e183663e6f8afe0ee02))
* ticks stay put while swiping, LTR media controls and isolates in RTL, content-direction alignment, selection cursor, radius test ([5a1ab76](https://github.com/mjn81/cove-chat/commit/5a1ab76160812608134cff395d4c6f09f050527e))
* warm default palette plus two warm variants, filled swipe strip, readable selected row text ([05a2f9d](https://github.com/mjn81/cove-chat/commit/05a2f9d29391efed82030ba1febbc9af2e6c25a5))
* **web:** dark pill surface, roomier composer upload card, drop overlay in Whisper rooms ([e03f9f2](https://github.com/mjn81/cove-chat/commit/e03f9f270d475d632468df3cda764157c341d12d))
* **web:** drag preview badge from MIME, longer Uploaded state, tests ([c89c6b0](https://github.com/mjn81/cove-chat/commit/c89c6b01551b3dac93d8fe998edbeac1325f9ec2))
* **web:** pointer swipe for mouse/touch, overlay feed scrollbar, selection band ([7a83106](https://github.com/mjn81/cove-chat/commit/7a8310622c6dc1b00f3dd60dabfefbb32020b5ff))
* **website:** redesign the social preview cover ([d9cd478](https://github.com/mjn81/cove-chat/commit/d9cd4789cf4ee2b0a3a86e649f61b3259e2b2675))
* **website:** redesign the social preview cover and complete its meta tags ([65720b2](https://github.com/mjn81/cove-chat/commit/65720b2c88cdb338c2350fd0b0e1d6a1cf7f08a2))
* **web:** upload UI - image drop card, file drop pill, typed attachment previews, link preview card ([1f3578e](https://github.com/mjn81/cove-chat/commit/1f3578ecac3453445083d70a226bc110480021b6))


### Bug Fixes

* **android:** build dex clash, empty Media tab, squashed count badges (QA pass) ([9fa9c8a](https://github.com/mjn81/cove-chat/commit/9fa9c8a6e9758ab5ede825a7522c830f2d5ae927))
* **android:** debug/release build dex clash, empty Media tab, squashed count badges ([da8ea59](https://github.com/mjn81/cove-chat/commit/da8ea59e98921ef5c9811e0da95b6306668a1b69))
* **android:** forced layout direction keeps UI string order (content paragraph direction), account screen matches web (banner chip + sheet, tap avatar, inline grouped rows, icon-above-label presence, unsaved strip) ([fe1574d](https://github.com/mjn81/cove-chat/commit/fe1574daf2e5b99b48ed06bca48e6f44bbce1ff9))
* **android:** images/videos by extension never fall to the file card, bidi-isolated chat-list previews, content-direction quotes and chips, ticks fade during swipe, avatar and group photo upload cards ([818e4e1](https://github.com/mjn81/cove-chat/commit/818e4e1b8f4fa0134f7896de5eb50ed0c14f9bdb))
* **android:** isolate times and dates in RTL, message text follows its own direction, plain search counter ([6ae2800](https://github.com/mjn81/cove-chat/commit/6ae280009dc896e73382e46bc1e809eca75bd6b4))
* **android:** message text direction follows its content, soft field edges on account/search/emoji fields, embedded cards flattened inside bubbles ([e773ee4](https://github.com/mjn81/cove-chat/commit/e773ee43a102afc1468757ece0a2ec0c1b73cac9))
* **android:** stack the voice player and pinned bar cleanly ([54be684](https://github.com/mjn81/cove-chat/commit/54be684aeb9cfa2b68df590ab52c710bfb489cab))
* centre text in fixed-height fields via font metric overrides, swipe painted by transform without React re-renders ([3a93043](https://github.com/mjn81/cove-chat/commit/3a93043964471ff74d7e7d353dfa7f333c87682f))
* **chat:** count mentions off the WebSocket read loop, in batches ([f59f953](https://github.com/mjn81/cove-chat/commit/f59f9535346287e809f53475325e4a0dbf18bc3e))
* dense 1-bit first look, no empty paper, fine pixel grid; stages built in a worker; pill becomes one capsule while uploading ([8656fea](https://github.com/mjn81/cove-chat/commit/8656fea38a9057a27bb7021b1eda579dc997c752))
* DM shared files and links, link preview cards for history ([d9f253f](https://github.com/mjn81/cove-chat/commit/d9f253fbad86ddf185d4c5788251570d028eb5c6))
* flat account settings, grouped lists, labelled presence control, merged photo header ([379d420](https://github.com/mjn81/cove-chat/commit/379d420aefd07a44b610aff65899ded0f7649161))
* forced layout direction must not reorder UI strings (bidi plaintext + layout-side alignment) ([9dc57ae](https://github.com/mjn81/cove-chat/commit/9dc57aebe03cc63ab68815180c430d591a67d5c1))
* keep the media grid off the Links tab, sort files on the client, update Android theme fixtures ([6989d44](https://github.com/mjn81/cove-chat/commit/6989d4496dae0754acd6c62d6e6dea8a4d2b41fd))
* keep the message menu inside the viewport, align composer bar to the footer rows ([f534345](https://github.com/mjn81/cove-chat/commit/f534345ff1c3e0d4584269250d758a9240a7c1a4))
* layout direction is independent of the language ([936d024](https://github.com/mjn81/cove-chat/commit/936d02485ee9dfe6dbaad21031acaf0a33b0ab5b))
* layout direction is independent of the language (Left to right default, no Match language) ([5507a90](https://github.com/mjn81/cove-chat/commit/5507a902b4e50aa00e5e50b7f5c55c0e98e65013))
* light wallpapers as visible as Cove (per-stop lightness equalised to 1.75:1), chosen reaction pill uses the theme primary on light themes, pills 85% card ([184d8cb](https://github.com/mjn81/cove-chat/commit/184d8cb986713eabb77aa1a647eb2b7ced763ea8))
* **link-preview:** do not cache transient preview failures, expire cache entries after 10 min ([6a70216](https://github.com/mjn81/cove-chat/commit/6a702161476bc98b2597a2eb03b7185851d95b1b))
* **link-preview:** reader path uses the server route only, never a direct fetch ([fe03a62](https://github.com/mjn81/cove-chat/commit/fe03a62ff80af0cb7e99f01b309ed07c6b29dd67))
* **link-preview:** web setting hint says the server sees the link, hide it when no fetch path, quiet routine preview errors ([e8a239f](https://github.com/mjn81/cove-chat/commit/e8a239f0b47664fbc66e9dc8e48c4ef04bd8726a))
* login, register and server-select fields use the shared Input style; migrate the old stored chat wallpaper default 'none' to the theme wallpaper once (settings v2) ([6142674](https://github.com/mjn81/cove-chat/commit/6142674e65987e80405ce73321e0edd9aac40a56))
* never truncate presence labels, avatar badges only on hover/focus (always on touch) ([520a558](https://github.com/mjn81/cove-chat/commit/520a558090dffefef840d0511fdec1c5118a45d2))
* no blank or duplicate upload card after sending; forced layout direction no longer aligns message text ([5fe3bae](https://github.com/mjn81/cove-chat/commit/5fe3bae09186b35e622ffec977e2b937fa4df43a))
* owner UI issues (palette, composer, swipe, scrollbar, RTL, profile, selection) ([5c38517](https://github.com/mjn81/cove-chat/commit/5c385170dfae1a3d576bd11ac5d1eae96895cefd))
* **pins:** refresh pinned bar after edit and history clear, no pin action in the system chat ([ab13976](https://github.com/mjn81/cove-chat/commit/ab1397614efa8974f4d4cebbea4059758a315f35))
* polish message interactions (one reaction per user, context menu, badges, composer bar) ([7282551](https://github.com/mjn81/cove-chat/commit/7282551b6a90a5d9773401273c76efcb59519f98))
* **polls:** no Save for polls, pinned bar shows the question, quick taps on a multiple-choice poll accumulate ([5e3495a](https://github.com/mjn81/cove-chat/commit/5e3495a0cb4c5bf6a0c6333498d06962c70e39df))
* portal menu submenus, composer bar alignment ([3230615](https://github.com/mjn81/cove-chat/commit/3230615b9a6d36aa70baafbc5aa271489421c355))
* **profile:** single-line equal tiles ([ce5611b](https://github.com/mjn81/cove-chat/commit/ce5611b457ccdf9e5d94d0459063779ab1030993))
* QA follow-ups (CI assemble, raw attachments, previews, labels, slow mode) ([bbbf2ca](https://github.com/mjn81/cove-chat/commit/bbbf2cae6cc5be524171dbad4ff90bb34cca31a9))
* QA follow-ups (CI assemble, raw attachments, previews, labels, slow mode) ([6353ff1](https://github.com/mjn81/cove-chat/commit/6353ff1a9ce18b68af5d09c2a326cdaeb58e6080))
* radius scale, hover tokens on rows and menus, esc closes members drawer, aligned message text ([9eec4dc](https://github.com/mjn81/cove-chat/commit/9eec4dc25a72b121770f611063ca1133b13c5eee))
* re-pixel round 2: ~4px 1-bit cells with error diffusion on a stretched tone range, no scan line seams ([f4caf19](https://github.com/mjn81/cove-chat/commit/f4caf1950edf0be309b62886c631526768fda097))
* rtl alignment helper, ltr isolates, badges ([43d63b5](https://github.com/mjn81/cove-chat/commit/43d63b5d29e1ce9c9eca2aff146017b12cde6cc2))
* **saved:** drop dead channel_created handler, show empty state, clear preview after Clear history ([2afdf84](https://github.com/mjn81/cove-chat/commit/2afdf841fe3d522607adac89bcdfa5acc2f5f3a6))
* **seen:** divider placement waits for the divider row, sits below the edge; blocks hide read receipts both ways ([50b674f](https://github.com/mjn81/cove-chat/commit/50b674f7abe9c5dfbeda39c34625381bff1a184b))
* shared files and links in direct messages, link preview cards for messages without one ([2c2d1a5](https://github.com/mjn81/cove-chat/commit/2c2d1a596ae763eab786bb69d5863f57bb3b6030))
* stack player and pinned bars in flow; rtl slide directions ([6e487f7](https://github.com/mjn81/cove-chat/commit/6e487f7dd72b921057d86d31c3ada57d01e15cd3))
* **tests:** make the log capture in the invite-code test safe to read while parallel tests log ([26dfa5a](https://github.com/mjn81/cove-chat/commit/26dfa5a69e2e89af725724ba6e5ad840cfaedede))
* **tests:** mentions test no longer discards channel_prefs that arrives before the message ([62755d2](https://github.com/mjn81/cove-chat/commit/62755d293386ba24beb2a723e8ef54f93c3cbd70))
* **tests:** remove remaining flaky backend tests; fix bot gateway limit and mention counter races ([2848b27](https://github.com/mjn81/cove-chat/commit/2848b278cdd737dae972b8ca0079ee698ecff891))
* **tests:** remove remaining flaky tests, fix bot gateway limit race and mention counter races ([7b59c94](https://github.com/mjn81/cove-chat/commit/7b59c94535ca4070bfd6342be646e89bcf471036))
* **tests:** stop WS tests spending 5 s per open socket in teardown ([ed2af58](https://github.com/mjn81/cove-chat/commit/ed2af586e33dd3f6d7f23df7f4e393621c99ef91))
* **tests:** stop WS tests spending 5 s per open socket in teardown ([91c0b21](https://github.com/mjn81/cove-chat/commit/91c0b21a0974b2c98856a73429bb8e70384e76f1))
* translucent hover on message rows so the wallpaper shows through ([6c7f887](https://github.com/mjn81/cove-chat/commit/6c7f887a856a41302e3cb69dc07ff1d211acf0a7))
* **web:** optical centring of avatar glyphs and one row rhythm for list rows ([ec0a9a5](https://github.com/mjn81/cove-chat/commit/ec0a9a5ae063ab2f8acd5728a95ff6f81795785d))
* **web:** pin react-direction exactly and force a single copy via pnpm override ([c8c8c7e](https://github.com/mjn81/cove-chat/commit/c8c8c7ebb824d3b475efab3c77edd4258baa0d95))
* **web:** search header layout at narrow widths, focus on open, in-message highlight, clear on close ([0e94c8b](https://github.com/mjn81/cove-chat/commit/0e94c8b70014d66e03271940a92985cd4991c7e0))
* **web:** second UI review pass (RTL, mobile search, channel info, Radix direction, skeleton) ([77dae77](https://github.com/mjn81/cove-chat/commit/77dae77bc3323fbec57da76b435e6819a10e6d76))
* **web:** second UI review pass (RTL, mobile search, channel info, Radix direction, skeleton) ([444b1e4](https://github.com/mjn81/cove-chat/commit/444b1e4c9c4f580f0989602fb2632e80cf532141))
* **web:** Telegram-style in-chat search and slim sidebar search field ([14f98d8](https://github.com/mjn81/cove-chat/commit/14f98d8950b9beb8bf3fe3c9c0d0d94ba45cf09d))
* **web:** UI review fixes (RTL scroll areas, mobile overflow, empty state, contrast, ws fallback) ([7f753d5](https://github.com/mjn81/cove-chat/commit/7f753d5d1e20421a944834ba70782d7436ebf526))
* **web:** UI review fixes (RTL, mobile overflow, empty state, contrast, ws fallback) ([853055b](https://github.com/mjn81/cove-chat/commit/853055b3c1cbef9107b8225f006f995df3747406))
* write the GIF badge separator as UTF-8 ([393cfa0](https://github.com/mjn81/cove-chat/commit/393cfa09f00f205cf6aa0aae45b144ff68da9e43))
* **ws:** never touch a socket's send channel outside the hub lock in typing fan-out ([622867a](https://github.com/mjn81/cove-chat/commit/622867a4ada166bdc8dad9280d18dc839aa8e9de))


### Performance Improvements

* **android:** upload card, file pill, bubble burst and voice waveform animate through draw lambdas and derived state instead of recomposing per frame ([1913524](https://github.com/mjn81/cove-chat/commit/19135245bf9d5d702a88264c487d53c2c7f1b4fb))
* drag pointer tracking via refs, goo filter only while held, dither buffer reuse, one state update per drag ([cbd321a](https://github.com/mjn81/cove-chat/commit/cbd321ab87069584caf25d6a7a81359b61694267))
* file work in a Web Worker (WebP, ZSTD, AES), transform-based pill slide, scrim instead of live backdrop blur ([1b91806](https://github.com/mjn81/cove-chat/commit/1b9180658ea3a355b6c5d7d625df40d031548a79))
* overlay scrollbar paints by transform once per frame, no colour transitions while a theme switch lands; fix: links keep together (overflow-wrap anywhere, not break-all) ([279617a](https://github.com/mjn81/cove-chat/commit/279617ac0dbcb8479cd1749168af413d5011ef83))
* overlay scrollbar paints by transform once per frame, no colour transitions while a theme switch lands; fix: links keep together (overflow-wrap anywhere, not break-all) ([77fffe0](https://github.com/mjn81/cove-chat/commit/77fffe0401ee0618011373166b2f6fb9155976ca))
* rows no longer re-render on every send (stable channel and seen props, message identity kept by id across refetches) ([be347fb](https://github.com/mjn81/cove-chat/commit/be347fb367558a449f3635f6b5e2fce0aa490589))

## [0.11.12](https://github.com/mjn81/cove-chat/compare/v0.11.11...v0.11.12) (2026-12-06)


### Features

* **clients:** links tab and in-chat search filters ([1218f92](https://github.com/mjn81/cove-chat/commit/1218f92e7d469feab3b88b371b3ecbde3cad8875))
* **clients:** links tab and in-chat search filters ([103e677](https://github.com/mjn81/cove-chat/commit/103e677c95cbef049732cb67414707be761a94fc))


### Bug Fixes

* **clients:** stop idle CPU and audio-daemon load in the background ([af0c316](https://github.com/mjn81/cove-chat/commit/af0c316a63836f864f7b51a6baaf9dcd5b01b18b))
* **clients:** stop idle CPU and audio-daemon load in the background ([c1eea37](https://github.com/mjn81/cove-chat/commit/c1eea37c4aaf0ac0f0f163132c07124b789cc172))
* **desktop:** Dock &gt; Quit on macOS now quits instead of hiding ([b28ef31](https://github.com/mjn81/cove-chat/commit/b28ef3166f12ecc115f78d4406878178879f1e9a))
* **desktop:** macOS Dock &gt; Quit quits the app ([6c04e86](https://github.com/mjn81/cove-chat/commit/6c04e86df1fa58dc6b59b333b142e2abb58f5652))
* **web:** keep the chat feed where a jump put it ([e9094a0](https://github.com/mjn81/cove-chat/commit/e9094a0a9c4a73178966b06f2b16debc0ac5b2ac))

## [0.11.11](https://github.com/mjn81/cove-chat/compare/v0.11.10...v0.11.11) (2026-12-05)


### Bug Fixes

* **db:** allow more retries of a serialization failure on a hot row ([d37526b](https://github.com/mjn81/cove-chat/commit/d37526bfa6e89562f326f493314cc9b14b699e8d))
* **ws:** close a socket whose session ended during the upgrade ([3b249b8](https://github.com/mjn81/cove-chat/commit/3b249b80dc837273facf29bf88d3b6223d3af800))
* **ws:** close a socket whose session ended during the upgrade ([baae40b](https://github.com/mjn81/cove-chat/commit/baae40ba649fde5ab8a4ecf3c64602ff00bdaa45))

## [0.11.10](https://github.com/mjn81/cove-chat/compare/v0.11.9...v0.11.10) (2026-12-05)


### Features

* **admin:** message retention is an owner-only live setting in the admin panel ([8d32c3e](https://github.com/mjn81/cove-chat/commit/8d32c3eae14a8bc7652e99689749960f595c7946))
* **android:** notify channel admins when a federated invitation is refused ([4c89e00](https://github.com/mjn81/cove-chat/commit/4c89e008157ed3185b66e6d3bc02d8054054c0e9))
* **android:** shared channels, adding people by address, and missing error texts ([4f1e982](https://github.com/mjn81/cove-chat/commit/4f1e982ac0c023337ec73dddf1261d4fb5184f9c))
* **android:** show federated people and channels (Phase 3.6) ([adf4c3e](https://github.com/mjn81/cove-chat/commit/adf4c3e58267c64bc2ac37347c122c4739896e1b))
* clients reload message history after a reconnect ([f6a40e1](https://github.com/mjn81/cove-chat/commit/f6a40e10020ec215f9132b05bc48bcf46e47c118))
* **db:** index channel members per channel and look bots up without listing members ([da3562e](https://github.com/mjn81/cove-chat/commit/da3562eee769efb1b66f6fd63587bbf38b1465bd))
* federated channels (Phase 3.5) and attachment fixes ([4248938](https://github.com/mjn81/cove-chat/commit/4248938bc8697e0b16cdde44595e63e9049ac605))
* low-memory profile and flow control for constrained hosts ([dac1ba4](https://github.com/mjn81/cove-chat/commit/dac1ba488a4787014f94e2d1fca553d4a8f9450f))
* optional mTLS towards federation peers; hide admin actions a cluster refuses ([add0d86](https://github.com/mjn81/cove-chat/commit/add0d86aa50ca00bf121394524c753a37db7a13c))
* Phase 2 - several Cove nodes behind one address with Redis ([3d59196](https://github.com/mjn81/cove-chat/commit/3d59196ec3af225fb081fb233a82c208b9f9e5bf))
* Phase 3 stage 1 - opt-in federation with federated direct messages ([d4edcdd](https://github.com/mjn81/cove-chat/commit/d4edcddd62d527bed96fa09676cf687b667e74ff))


### Bug Fixes

* **bench:** publish the benchmark stacks on the loopback interface only ([d6f251d](https://github.com/mjn81/cove-chat/commit/d6f251d44a334e667f664e1cbe7ebb009becf10f))
* **calls:** a camera arriving after a screen share is not labelled as a screen share ([d138fa8](https://github.com/mjn81/cove-chat/commit/d138fa858818e4267ac09aef9ce0ed71be532636))
* **config:** save settings when config.toml is a single-file bind mount ([ed64bbd](https://github.com/mjn81/cove-chat/commit/ed64bbd6ec32fe0f3047f54d9cc7e1f5984cd531))
* **docs:** point at the GHCR images; releases do not publish to Docker Hub ([9ff09ea](https://github.com/mjn81/cove-chat/commit/9ff09eab4604c0212f2026d9b223cd6c8a1425c2))
* **federation:** tell admins when a remote server refuses an invite, on every failure path ([c85a137](https://github.com/mjn81/cove-chat/commit/c85a13797e95306c636876069f4ab22833b1909b))
* **ops:** stop clients choosing the IP address the server rate-limits ([3c8b035](https://github.com/mjn81/cove-chat/commit/3c8b03516e038890ffbf42322188f482996bbf8d))
* **web:** translate sidebar tab labels and keep line breaks in document-mode paragraphs ([72ede74](https://github.com/mjn81/cove-chat/commit/72ede74cd560a2eacb7220b2a81da634cda0d6a6))

## [0.11.9](https://github.com/mjn81/cove-chat/compare/v0.11.8...v0.11.9) (2026-12-03)


### Features

* **i18n:** add Turkish (tr) language support ([d56c93b](https://github.com/mjn81/cove-chat/commit/d56c93bc93c59bcee1211fa6cbf3e0890da0bf78))
* **i18n:** bundle Turkish (latin-ext) Roboto font faces ([e43734d](https://github.com/mjn81/cove-chat/commit/e43734d209845be13c97aea5b5d4ad75921b2233))
* **i18n:** make Turkish fully usable across web, Android, desktop and server ([0175e7e](https://github.com/mjn81/cove-chat/commit/0175e7ec84699961fc191878ff129fa67d1cbe33))
* Phase 0 edges - observability, tamper-evident audit, retention, Files tab, call telemetry, KVKK and local-AI bots ([b4ab749](https://github.com/mjn81/cove-chat/commit/b4ab74920eee9753b1ff862e4f43605eb04b64e2))
* Phase 1 - pluggable database (Badger or PostgreSQL) and file storage (local or S3) ([9a6db06](https://github.com/mjn81/cove-chat/commit/9a6db06445357b398a0d52d277487c71cb4e1454))
* **web:** show channel roles and singular member counts in the UI language ([b4468a9](https://github.com/mjn81/cove-chat/commit/b4468a92a0de3de61d25605942c85aa6c2d91b32))


### Bug Fixes

* **backend:** errcheck lint failures on main ([d93aff5](https://github.com/mjn81/cove-chat/commit/d93aff51d04fab06a5de59351472f873c72a0426))
* **backend:** satisfy errcheck in lossbench and enginetest ([0b3ca54](https://github.com/mjn81/cove-chat/commit/0b3ca544e06e9c2b86bbaa3c1a04e26cfa26e5a7))
* **db:** back off and retry more on badger write conflicts ([91e89cc](https://github.com/mjn81/cove-chat/commit/91e89cc46c57f352ff6c44825842ec468cac1fe7))
* **dev:** stop Windows asking for network access on every dev start ([ad8f1d5](https://github.com/mjn81/cove-chat/commit/ad8f1d52a8b519d5a315d1babdede7f48194af73))
* **server:** write the update-failed audit entry before publishing the failed state ([1ea5b46](https://github.com/mjn81/cove-chat/commit/1ea5b46603e323c83a7c969e75c33e3acea182cd))
* **server:** write the update-failed audit entry before publishing the failed state ([99daba1](https://github.com/mjn81/cove-chat/commit/99daba167b4755c5b54ed4a632a514cb82e2d9aa))

## [0.11.8](https://github.com/mjn81/cove-chat/compare/v0.11.7...v0.11.8) (2026-11-25)


### Bug Fixes

* **release:** publish 0.x versions as full releases ([1bffef9](https://github.com/mjn81/cove-chat/commit/1bffef9c1296254c6f37ef9bc47cf0261ee9508e))
* **release:** publish 0.x versions as full releases ([c6c5b62](https://github.com/mjn81/cove-chat/commit/c6c5b62ba548e56e33770bdbfcc7c05c56ffd2c4))

## [0.11.7](https://github.com/mjn81/cove-chat/compare/v0.11.6...v0.11.7) (2026-11-25)


### Bug Fixes

* **calls:** deliver screen shares over encrypted UDP ([878fd57](https://github.com/mjn81/cove-chat/commit/878fd5767ceaa3568d39e24e008cd6a96a8d8755))
* **calls:** deliver screen shares over encrypted UDP ([0ef8abe](https://github.com/mjn81/cove-chat/commit/0ef8abebd6950e918ad21b5762c72d5f8bb1c567))
* **i18n:** call Cove source-available instead of open source ([4ca4447](https://github.com/mjn81/cove-chat/commit/4ca4447e54ce9a34307c8b7be1a80d1ac1e1a5df))
* translate the docs preview, correct license wording, update the roadmap ([bcf6bc5](https://github.com/mjn81/cove-chat/commit/bcf6bc5c507f19e381388824182d238e0899336f))
* **website:** translate the docs preview, wrap diagram subtitles, correct the license wording ([c9d8ae4](https://github.com/mjn81/cove-chat/commit/c9d8ae4aa6f7db1b3931f3e5036a2e078d2add75))

## [0.11.6](https://github.com/mjn81/cove-chat/compare/v0.11.5...v0.11.6) (2026-11-25)


### Features

* **android:** add Russian (ru) language ([d7f28d0](https://github.com/mjn81/cove-chat/commit/d7f28d0161e49013e3e5f1e1fce63c081233ea07))
* **i18n:** add Russian across web, desktop, Android, website and docs ([5e4ab6c](https://github.com/mjn81/cove-chat/commit/5e4ab6c25a657331c6d4a0e024b78040f2c03650))
* **web:** add Russian (ru) language with a self-hosted Cyrillic font ([1b299f6](https://github.com/mjn81/cove-chat/commit/1b299f6b1b6a7fe8bae3f0a104e31aabecfe74a9))
* **website:** add Russian landing pages and docs ([ffa34d5](https://github.com/mjn81/cove-chat/commit/ffa34d5537acea41408e11fda90f61b488fdec5c))
* **website:** rebuild the hero product shot with Stageshow ([e508d54](https://github.com/mjn81/cove-chat/commit/e508d548348966e25665df995c3e29c1ba5255d9))
* **website:** Stageshow redesign of the landing page ([af2e040](https://github.com/mjn81/cove-chat/commit/af2e0404eb9344f5793a50980714d619f2a228aa))
* **website:** Stageshow scene for the docs preview ([15067d1](https://github.com/mjn81/cove-chat/commit/15067d1ff9adf1843361c2bdefcf56f4544c8d6e))
* **website:** Stageshow scenes for How it works and Encrypted by default ([2052403](https://github.com/mjn81/cove-chat/commit/205240349ade79801651e73034cbec55dbd51940))
* **website:** Stageshow scenes for the Calls and Platforms feature cards ([ab0a69e](https://github.com/mjn81/cove-chat/commit/ab0a69e8337e40bac2ed30adbf8adc901681ae10))


### Bug Fixes

* **android:** translate strings found in English on a device ([e108113](https://github.com/mjn81/cove-chat/commit/e108113b67b24939ba13e152a2ae20ebcbf7869f))
* **web:** keep reloaded, new and restored tabs in step with the shared socket ([a726510](https://github.com/mjn81/cove-chat/commit/a726510135add23b0cab58ead77efcf3f358a996))
* **website:** faint warm scene shadows so they no longer smear the page background ([d9eefe3](https://github.com/mjn81/cove-chat/commit/d9eefe3efea706894ca6aba87f00196f0a2ca88b))
* **website:** flat, crisp How it works diagram; keep encrypted card text inside its box ([f4f5cc2](https://github.com/mjn81/cove-chat/commit/f4f5cc2cdd3f2119b2557359a50122239e355d73))
* **website:** hero phone sits above the moving stack badges ([62f5dff](https://github.com/mjn81/cove-chat/commit/62f5dffbe2ced959b9d9ee5395cd72f4265f6c0d))
* **website:** skip linting the vendored Stageshow kit ([44c0035](https://github.com/mjn81/cove-chat/commit/44c0035074ffd5233dd1d4132e0e5070c538745b))
* **website:** stack badge strip gets a solid background and sits over the hero phone ([9e5bb96](https://github.com/mjn81/cove-chat/commit/9e5bb96b2f52977f0d84290155309ade5048af23))
* **website:** stop clipping scene shadows at the stage and hero edges ([80448da](https://github.com/mjn81/cove-chat/commit/80448da7ec840866de580295936d915af294f3b6))
* **website:** stop the landing page scrolling sideways on small screens ([86aa817](https://github.com/mjn81/cove-chat/commit/86aa8179395e4aae9d7a0cdcec9c18f1c8aba9e6))
* **website:** translate hero mock strings and widen the docs language picker ([a61f422](https://github.com/mjn81/cove-chat/commit/a61f422d2888f24d469b139b3c676d128d9720c9))
* **website:** warm theme tokens, brand bubbles and wallpaper, compact layout under 760px ([5a97525](https://github.com/mjn81/cove-chat/commit/5a9752577ddafb49d5a6572a25edb4934502da35))
* **web:** translate remaining hard-coded strings, keep the chosen language, fit long Russian labels ([b9b6895](https://github.com/mjn81/cove-chat/commit/b9b68959de2edb29a5828d3a34556679462c8e9b))

## [0.11.5](https://github.com/mjn81/cove-chat/compare/v0.11.4...v0.11.5) (2026-11-24)


### Features

* **license:** relicense to the Cove Community License 1.0 ([d619da0](https://github.com/mjn81/cove-chat/commit/d619da05c70eda79d766795aa9e304e6a47ebffa))

## [0.11.4](https://github.com/mjn81/cove-chat/compare/v0.11.3...v0.11.4) (2026-11-12)


### Bug Fixes

* **ops:** deploys never reset server-side caps or local overrides ([3b7d884](https://github.com/mjn81/cove-chat/commit/3b7d8849875aff142f51d3847a053d6038742928))
* **ops:** deploys never reset server-side caps or local overrides ([dc8db12](https://github.com/mjn81/cove-chat/commit/dc8db12948d05e1271802029657981abfcd22f19))

## [0.11.3](https://github.com/mjn81/cove-chat/compare/v0.11.2...v0.11.3) (2026-11-11)


### Features

* **android:** bot API parity (badge, bot messages, slash commands, action menu, management) ([4687e8d](https://github.com/mjn81/cove-chat/commit/4687e8d697f254e6a102c698ef9e985a9e087593))
* **backend:** bot API (accounts, tokens, install, commands, interactions, keyboards, gateway, webhooks) ([8c566da](https://github.com/mjn81/cove-chat/commit/8c566dab359a3d242e17fe698b9ea11772231245))
* Bot API, security audit, markdown, performance ([b1b9b07](https://github.com/mjn81/cove-chat/commit/b1b9b0705598cb73c317d3bf18af0cc5da17c29c))
* bots in Explore (discover with command count, start a chat) on web and Android ([0a78582](https://github.com/mjn81/cove-chat/commit/0a785826cd4674b1da5a49575ed0c94f909c8fb9))
* **chat:** safe Markdown rendering and text selection on web and Android ([7a603b2](https://github.com/mjn81/cove-chat/commit/7a603b2a3472dc91063361f44faba12b2e586623))
* clear history and remove conversation in bot DMs (web, Android, backend) ([701719b](https://github.com/mjn81/cove-chat/commit/701719b258bba0f1fbc0000cb47184ebcfa027ad))
* **clients:** connection quality signal bars for the WebSocket link ([cd7ba14](https://github.com/mjn81/cove-chat/commit/cd7ba14c49dd6569ee360c5f7cfbb24370dfef34))
* **dev:** sample bot seed and runnable example (make dev-seed-bots, make dev-bot) ([dd6289d](https://github.com/mjn81/cove-chat/commit/dd6289db4253a91d91c5ad5fd276dc8ff79994d5))
* **web:** bot UI (badge, glass buttons, bot messages, slash commands, action menu, management) ([57711fa](https://github.com/mjn81/cove-chat/commit/57711fa36930ed83c5e238be08ca9cfe84d207b5))
* **web:** register the bot error codes in the API standard list ([038d799](https://github.com/mjn81/cove-chat/commit/038d799cbb9204a2155c284f2d9416c4466cb541))


### Bug Fixes

* **backend:** delete a user's bots when their account is deleted ([ea2db87](https://github.com/mjn81/cove-chat/commit/ea2db87029564c88336ce1ce3871c777bab79acd))
* **dev:** seed solves the sign-up captcha and explains the admin requirement ([439d286](https://github.com/mjn81/cove-chat/commit/439d286fcda839db68ef39a93199a4b26a0f8c07))
* **i18n:** translate remaining hard-coded English in web chat, members, settings and sign-in; Android strings ([69da1de](https://github.com/mjn81/cove-chat/commit/69da1de497805479c20499515c69b249578c56a6))
* **security:** add a header read deadline and header size cap to the HTTP server ([449e8fd](https://github.com/mjn81/cove-chat/commit/449e8fdcbc80c34cda4646774d61280eb6e94ceb))
* **security:** cap live sessions per account at 50 ([9a74fc3](https://github.com/mjn81/cove-chat/commit/9a74fc3736db29c95878d2e039c4e7008cb00920))
* **security:** cap the size of a chat message ciphertext ([447c4b8](https://github.com/mjn81/cove-chat/commit/447c4b884fd3bd95b633e842cd40d67049ef6c7b))
* **security:** end every session and live socket on account deletion, sign-out and expiry ([b0677d3](https://github.com/mjn81/cove-chat/commit/b0677d3d2df5479758843ec9d6234c1844077d7d))
* **security:** keep non-video uploads away from ffmpeg and tighten upload storage ([f1f49e8](https://github.com/mjn81/cove-chat/commit/f1f49e88be3b01005e52432bc9339bfee50e0191))
* **security:** make rate-limit and calling settings owner-only ([dc4cfd3](https://github.com/mjn81/cove-chat/commit/dc4cfd3ce8eee8a7ec0768706db71c1995fa581e))
* **security:** move to Go 1.26.10 and patched x/net and compress ([d4f8103](https://github.com/mjn81/cove-chat/commit/d4f810301dda09be527f1e7422951acec91fda4b))
* **security:** never publish an Android release signed with the debug key ([35dbb72](https://github.com/mjn81/cove-chat/commit/35dbb72a6f8b0e1beca3548fb10f9b93bb319747))
* **security:** send security headers from the web image and drop privilege gain in compose ([194fa6d](https://github.com/mjn81/cove-chat/commit/194fa6d8086cbffd94de0b034702da24a4fc0168))
* **security:** stop bots impersonating accounts, drop installs with a deleted channel, redact interaction tokens from the access log ([c38a97d](https://github.com/mjn81/cove-chat/commit/c38a97d34c3ac59f8ff50dc74e970e2bc3b4fab0))
* **security:** stop the embedded TURN relay reaching loopback and link-local peers ([33894d8](https://github.com/mjn81/cove-chat/commit/33894d8a53f5f0b11175b9cc0cabab2d2fba68f5))
* **security:** throttle wrong passwords per account at sign-in ([d9ab9c6](https://github.com/mjn81/cove-chat/commit/d9ab9c65aab564624b1d87c9b81779911708f5af))
* **security:** update axios and react-router to patched releases ([95d6942](https://github.com/mjn81/cove-chat/commit/95d69424d6a7ad5156353a2f15e0f14cb013e10f))
* **security:** validate usernames and bound profile text ([ed486eb](https://github.com/mjn81/cove-chat/commit/ed486eb15dcc1bd2a83253a8191cc4d3bfc91ca9))
* **updates:** render GitHub release notes as Markdown on web, desktop and Android ([17bfe04](https://github.com/mjn81/cove-chat/commit/17bfe049b221818eaae40a68e03177249dcbdce6))


### Performance Improvements

* **android:** cache decrypted preferences and enable R8 for release builds ([69c4e90](https://github.com/mjn81/cove-chat/commit/69c4e90c1389e15208e5e73c521205f4530849e8))
* **web:** trim first-load bundle and cheapen the message feed ([cdf5d0c](https://github.com/mjn81/cove-chat/commit/cdf5d0c96f8506eb5d3fc69897bf2a18590a1c43))


### Reverts

* remove the connection signal bars from the sidebar header ([984b765](https://github.com/mjn81/cove-chat/commit/984b765b8570530995224af96b16b052bcf48d29))

## [0.11.2](https://github.com/mjn81/cove-chat/compare/v0.11.1...v0.11.2) (2026-11-09)


### Features

* **android:** emoji engine (bundled Noto sheet, on-demand styles), inline sprite rendering, big/jumbo emoji, pack API models ([bffb35e](https://github.com/mjn81/cove-chat/commit/bffb35efc802af743f20d1b539e74e756d8e62c6))
* **android:** Telegram-style emoji/sticker panel, sticker messages and share cards, emoji settings, fa/ar strings ([45e8cdf](https://github.com/mjn81/cove-chat/commit/45e8cdf800305118844bdd246ef79690e495597b))
* **android:** themes - eleven built-in palettes, .covetheme parser/validator/store, theme picker, preview bar, chat theme card, chat background from theme ([468eac7](https://github.com/mjn81/cove-chat/commit/468eac77f0a8ba4037df2f15b8c75be354b2b306))
* **desktop,web:** pass active theme tokens to the notification popup ([a7eac1b](https://github.com/mjn81/cove-chat/commit/a7eac1b70dc15653abc943a8851116af0a75bc61))
* **server:** embedded emoji styles, sticker packs and asset generator ([de05f22](https://github.com/mjn81/cove-chat/commit/de05f2295164db8212c0993a08b445d958579361))
* **server:** emoji, custom emoji and sticker pack endpoints ([4ac8437](https://github.com/mjn81/cove-chat/commit/4ac8437b3bde19e1e000a88b2af4443db23a2c01))
* **server:** pack data model, store and emoji/pack settings ([acf6b15](https://github.com/mjn81/cove-chat/commit/acf6b152018caf588230ae277f1c7b279ebd1678))
* **server:** sticker message type with server-side validation ([f6b983a](https://github.com/mjn81/cove-chat/commit/f6b983ac8273a9e2f4002849123d875bb6aa28cd))
* themes, emoji and stickers (web, desktop, Android), faster cold start, call share fixes ([a11e994](https://github.com/mjn81/cove-chat/commit/a11e994c6510d09ed683987356daadaa161bff87))
* **web:** .covetheme v1 parser, validator and writer with security tests ([81e072c](https://github.com/mjn81/cove-chat/commit/81e072c380f389b7044b5ceb14e0c5618de6e5ab))
* **web:** admin emoji and stickers tab, custom emoji upload, i18n en/fa/ar ([ee540c2](https://github.com/mjn81/cove-chat/commit/ee540c2958c341d78fd5bbed83ca364a20b3a4d0))
* **web:** built-in themes with contrast tests and theme resolution ([5c6fe2f](https://github.com/mjn81/cove-chat/commit/5c6fe2fc95181be847a81f1fbbe61cfbdf3de1ba))
* **web:** docked emoji panel for wide windows, fixed-position popover, composer bridge; docs for client emoji rules ([d997075](https://github.com/mjn81/cove-chat/commit/d997075c9c69e34587366a9357205ee956c5407b))
* **web:** emoji and stickers settings tab with pack manager and credits ([a85d0d1](https://github.com/mjn81/cove-chat/commit/a85d0d1bd9a9e6c34931f177ca3a4b78729881d4))
* **web:** emoji picker, shortcode autocomplete, asset cache and sticker utilities ([d7e59bf](https://github.com/mjn81/cove-chat/commit/d7e59bfecddc06ce11b91f4beaa75e10821b6484))
* **web:** emoji renderer in reply previews ([1074733](https://github.com/mjn81/cove-chat/commit/107473366cddb35626355451ca195d785fc74d0f))
* **web:** emoji sprite renderer, big animated emoji and custom emoji tokens in messages ([7b35f07](https://github.com/mjn81/cove-chat/commit/7b35f07a265980b894cc920313d0273ce1cc2469))
* **web:** emoji text tokenizer, big-emoji classifier and shortcode helpers ([1656da8](https://github.com/mjn81/cove-chat/commit/1656da82d5bce09c7874a412b44862db2ac5600e))
* **web:** sticker message type in every type list and decrypt condition ([960eda8](https://github.com/mjn81/cove-chat/commit/960eda854e394063e2f45bd71431128159f9b3a9))
* **web:** sticker panel, sticker bubble, pack share card and composer integration ([70e1699](https://github.com/mjn81/cove-chat/commit/70e169956fcf84b422595d57f68545a7454cd6a5))
* **web:** Telegram-style emoji panel: pill search, tone popover, underline tabs, active category indicator, preview bar ([494d7cc](https://github.com/mjn81/cove-chat/commit/494d7cc6ff23579ee67c57d87cffc544632d2aea))
* **web:** theme card in chat, floating preview bar and theme file inspection ([9e37be9](https://github.com/mjn81/cove-chat/commit/9e37be94786e3c52b461023b7a81652373b1ba52))
* **web:** theme colour maths, token allow-list, safe zip reader and image sniffing ([c2ac307](https://github.com/mjn81/cove-chat/commit/c2ac30700209c0676b7ef255921eb8d1ab386689))
* **web:** theme editor building blocks (picker, sample UI, background editor, draft actions) ([caef581](https://github.com/mjn81/cove-chat/commit/caef5818de52da4689c749975828a1a0412378c8))
* **web:** theme editor, share to chat, previews from the Themes page, origin labels and reset ([20f84c2](https://github.com/mjn81/cove-chat/commit/20f84c27e09e0e85d804b6347e777fa7157e213a))
* **web:** theme engine, settings migration, install library and IndexedDB storage ([2de4217](https://github.com/mjn81/cove-chat/commit/2de4217d0e69833de1cbde5511a4fb9ccd5df465))
* **web:** theme preview session, contrast auto-fix and editor draft logic ([9717665](https://github.com/mjn81/cove-chat/commit/971766504357f5ba2059f90e57f1d436112ff366))
* **web:** Themes settings page, chat background picker, .covetheme import/export, token cleanup ([bfd5219](https://github.com/mjn81/cove-chat/commit/bfd5219b8e7660cd9a4439f5c25c920e957e03ca))
* **web:** themes.* locale keys (en/fa/ar) and resetTheme store action ([37c3ec7](https://github.com/mjn81/cove-chat/commit/37c3ec75635554190d6978b9c565ac620c587f8b))


### Bug Fixes

* **android:** compact emoji panel header - tabs, search and skin-tone icons in one 44dp row, inline search, tone popup row; sticker search ([126c2fc](https://github.com/mjn81/cove-chat/commit/126c2fcdc530d2d3413d653b5e1579b6fd0245c9))
* **android:** do not decode or send frames of a stopped share/camera ([6fb3864](https://github.com/mjn81/cove-chat/commit/6fb3864f8cee4e4c208bad85e124e99fb46e0629))
* **android:** never leave the NavHost empty on logout/session end (popUpTo(0) -&gt; graph id, fallback navigate) ([214613c](https://github.com/mjn81/cove-chat/commit/214613cade204ebeabb534b84ed47c9f567dbe1f))
* **android:** phone-friendly panel (44dp targets, swipe tabs), Noto always default, larger theme buttons ([1f702cd](https://github.com/mjn81/cove-chat/commit/1f702cd9d78bdc816db58f11f07edb813a05a89d))
* **mediarouter:** drop uplink media of a stream its sender announced as stopped ([add8898](https://github.com/mjn81/cove-chat/commit/add889845bb5f2cbab27053ff926aa0671a83fd0))
* **web:** bundle Noto Color Emoji for glyph text, drop the composer mirror that made adjacent emoji overlap, tests for adjacent emoji ([d8d934b](https://github.com/mjn81/cove-chat/commit/d8d934b7f72248ceeb81a5b33442aeced77e1411))
* **web:** composer is a sprite-drawing rich input so emoji look exactly like in messages; tests over the whole emoji set ([8b1f50e](https://github.com/mjn81/cove-chat/commit/8b1f50e4c1b96c420c3ce783353d0ce932ac9f68))
* **web:** composer renders emoji as sprites over a mirror layer, repair stored recents ([badab27](https://github.com/mjn81/cove-chat/commit/badab27e24959fc716623f06a8803bc487fbef90))
* **web:** em-relative emoji sizing in text so web and desktop match ([aa66bbc](https://github.com/mjn81/cove-chat/commit/aa66bbce8bb898ba76b6a83ac3876049637eb7eb))
* **web:** emoji gaps use a fallback style, decode sheets before use, virtualised picker sections, prewarm at start ([5e27204](https://github.com/mjn81/cove-chat/commit/5e272044dd9661dbf5b8a4e7ae68c2f6d6f5cfa9))
* **web:** instant emoji picker, multi-pick at the caret, skin tone, keyboard nav, preload ([9bf2e3a](https://github.com/mjn81/cove-chat/commit/9bf2e3add8e578d15df8bf38f9e638a94bbc0b82))
* **web:** lint in emoji test ([2ebe5d8](https://github.com/mjn81/cove-chat/commit/2ebe5d87b7fee874658c2e18352df78efc596d77))
* **web:** no blank emoji (fallback sheet when the style has gaps), Telegram-style panel with width-driven grids, fixed panel size ([684ab20](https://github.com/mjn81/cove-chat/commit/684ab209e1b456f994cb5a1ccec85726c50a9fba))
* **web:** remove a remote screen tile when its owner reports the share ended ([37a23fc](https://github.com/mjn81/cove-chat/commit/37a23fc83574fa1afeca4dbdb5c25472525374e1))
* **web:** render emoji in sidebar previews, channel names, chat header and whisper messages through the emoji renderer ([3a0c8e0](https://github.com/mjn81/cove-chat/commit/3a0c8e02b28b60c347b9c8e00152f564acd8f670))


### Performance Improvements

* **android:** cold start from cache - saved chat list and last messages, decrypted body cache, per-channel SecretKey ([14c492b](https://github.com/mjn81/cove-chat/commit/14c492b5408ecac091c656848a469f5563664995))
* **web:** show the app from cache at cold start, parallel channel refresh and socket, cached channel CryptoKeys ([ab379a9](https://github.com/mjn81/cove-chat/commit/ab379a9f5eb4288c35b503ecc4543c72766ef4a1))

## [0.11.1](https://github.com/mjn81/cove-chat/compare/v0.11.0...v0.11.1) (2026-11-08)


### Bug Fixes

* keep message IDs in send order, label the notice.send audit action ([ede810a](https://github.com/mjn81/cove-chat/commit/ede810a4087a552cca524dcacfbb4e58ffcf7919))
* label the notice.send audit action on web and Android; note emulator checks in the parity doc ([91f34d5](https://github.com/mjn81/cove-chat/commit/91f34d507d2736444391d1e72ca24039514ec222))
* **server:** issue message IDs that keep send order within the same second ([b20d761](https://github.com/mjn81/cove-chat/commit/b20d7614f7bce00cd10d9bb3467fb70e4c3fbfd6))

## [0.11.0](https://github.com/mjn81/cove-chat/compare/v0.10.0...v0.11.0) (2026-11-07)


### ⚠ BREAKING CHANGES

* **clients:** desktop and Android lose their (unused) raw UDP audio path.
* **server:** the legacy UDP packet format (Register/Audio/Join/Leave on server.udp_port) is no longer served. Air-gapped calls use the encrypted media router (docs/udp-media.md); native clients for it are not built yet.
* **files:** serve channel files to active channel members only

### Features

* **android:** admin notices, server update (online and offline) and owner restart button ([d3cfaee](https://github.com/mjn81/cove-chat/commit/d3cfaee3e6fa969ea0fc550e994ab896fe1825d7))
* **android:** encrypted UDP call engine selected per call from server capabilities ([ba4387f](https://github.com/mjn81/cove-chat/commit/ba4387f4c69f2af0974f4d335fb5c4b1fbfea1da))
* **android:** encrypted UDP media protocol layer with Go-vector tests ([3775b50](https://github.com/mjn81/cove-chat/commit/3775b50c4c992b4a844d7c475d6402429b9daea3))
* **android:** explain that calls on raw_udp servers need the UDP client ([b51f7ad](https://github.com/mjn81/cove-chat/commit/b51f7ad61f5af4e0e75a55cdc80c68974aa76120))
* **android:** gate invite sharing on the invite_messages capability ([b062998](https://github.com/mjn81/cove-chat/commit/b0629987cfd31d58b25c01d29cebe07d48868c67))
* **android:** show the sender's profile photo in message notifications ([627b728](https://github.com/mjn81/cove-chat/commit/627b728a5c10deb1b23922c88aafbf27df046662))
* **android:** UDP call building blocks (signals, Opus, jitter buffer, SPS, policies, engine interface) ([5bc8674](https://github.com/mjn81/cove-chat/commit/5bc8674fcc321a065e4f2e8e11d27185a08a00b1))
* **api:** i18n keys for user-facing error messages; docs and invite/WS notes ([3121f78](https://github.com/mjn81/cove-chat/commit/3121f783f3ec82011cd2550e6f4f3010da527832))
* **calls:** encrypted UDP media router for air-gapped mode ([7760dab](https://github.com/mjn81/cove-chat/commit/7760dab6fb06e944076c1c0ea678ddd47ea6e116))
* database repair, notification popups, encrypted UDP calls, Android parity and more ([e3e5469](https://github.com/mjn81/cove-chat/commit/e3e5469184624285195f1213e7e88e0670c3608c))
* **desktop:** animate notification popups ([9437d92](https://github.com/mjn81/cove-chat/commit/9437d9265d27d28c95a1a5fd767ba599add3d622))
* **desktop:** media call core on the shared udpmedia client ([40f0f7d](https://github.com/mjn81/cove-chat/commit/40f0f7d8480686847e1dd2456ea7916b96445f2e))
* **desktop:** replace popup dismiss-all cross with a full-width "Close all" button ([20da515](https://github.com/mjn81/cove-chat/commit/20da515ce4453462e90c8569facc193eb32f6b6d))
* **desktop:** show the sender's avatar and name in notification popups ([8002502](https://github.com/mjn81/cove-chat/commit/8002502b4b3c389b0c2613afb79c8e654e760632))
* **desktop:** stack up to three popups, add dismiss-all, flatten cards ([9f0c384](https://github.com/mjn81/cove-chat/commit/9f0c38471778569edcce3ff4c0de9c4e2ce1313a))
* **desktop:** swipe popups away and tidy their layout ([19b9874](https://github.com/mjn81/cove-chat/commit/19b987458a1da0c74bdc1c4d3b3248c87a247591))
* **desktop:** Telegram-style notification popups on Windows and Linux ([817cdb4](https://github.com/mjn81/cove-chat/commit/817cdb40e67097c007643b9c4a813811e0878e34))
* **desktop:** Wails media bridge with batched frame transport for UDP calls ([3861019](https://github.com/mjn81/cove-chat/commit/3861019248800f477e19b832cb60a65ef58fc6c5))
* **server:** add owner-only POST /api/admin/restart ([002b820](https://github.com/mjn81/cove-chat/commit/002b8202aa283c2d8a43c2ebff44a124f989ffb3))
* **server:** cove-server repair drops a damaged database table and keeps the rest ([5810c59](https://github.com/mjn81/cove-chat/commit/5810c598d29d11d7af8d958717e5f378df94a3e2))
* **server:** repair a damaged database on start-up and tell the admins ([9357849](https://github.com/mjn81/cove-chat/commit/9357849a662523a9209c4e0f28eb31665ab69bfb))
* **web:** add Restart server button to the admin panel ([8af43c4](https://github.com/mjn81/cove-chat/commit/8af43c4e8cc27bb3e08c9c0807d98cd79bbf6277))
* **web:** disable calls on air-gapped servers and point users to native apps ([6c5c655](https://github.com/mjn81/cove-chat/commit/6c5c655b5161e7c5d113dd692e643c5a1abc53a2))
* **web:** enable UDP-mode calls in the desktop app ([2df0397](https://github.com/mjn81/cove-chat/commit/2df0397ee6fb7bab03f8f57febc72ba5ea553c0f))
* **web:** pure helpers for the UDP media path (batch codec, codec detection, playout) ([78e3c42](https://github.com/mjn81/cove-chat/commit/78e3c4232bc905c6585987a9b76b0dad8731eb3c))
* **web:** UdpMediaManager for calls over the encrypted UDP media path ([2b5a849](https://github.com/mjn81/cove-chat/commit/2b5a8499d7fbbece74314f20e9b3050c8112b178))


### Bug Fixes

* **android:** do not block calls on UDP servers now that the UDP engine exists ([b50fa80](https://github.com/mjn81/cove-chat/commit/b50fa803093b0d49d2ea134e2b656bc9e2c0b322))
* **android:** fall back to a plain MediaCodec H.264 encoder when libwebrtc rejects the device's codecs ([8e27c7a](https://github.com/mjn81/cove-chat/commit/8e27c7a227022854ae8ed73b55343ea26c7d4b3e))
* **android:** keep UDP socket I/O off the main thread, route audio on the network thread, isolate engines ([fe4b0e5](https://github.com/mjn81/cove-chat/commit/fe4b0e514c9baae72bb8d29eacb6ea33768cf962))
* **android:** publish a conversation shortcut so notifications show the sender photo when collapsed ([a932a23](https://github.com/mjn81/cove-chat/commit/a932a23b15d15b41e183bb7f1c15a6149b097a88))
* **android:** remove duplicated 'private set' that broke compilation ([eca93c6](https://github.com/mjn81/cove-chat/commit/eca93c61c235b38a078a9b7530185e7cb1952725))
* **android:** remove stray duplicate setter that broke compilation ([5cf23a5](https://github.com/mjn81/cove-chat/commit/5cf23a5010b508c51f2bbfc3579025913fe4f06f))
* **android:** translate remaining English-only UI strings into fa and ar ([5cccb94](https://github.com/mjn81/cove-chat/commit/5cccb94291c1ecd77337f25d64ae61d8be7475ed))
* **backend:** report a zero-filled database table as an error instead of panicking ([fe73fcc](https://github.com/mjn81/cove-chat/commit/fe73fcc2e6d00f54a1ef46dc9889575622757199))
* **calls:** close a Stop/Serve WaitGroup race in the media router ([a7890ab](https://github.com/mjn81/cove-chat/commit/a7890abb6936b50b8bc266e6e49a4cf6a76ba707))
* **desktop:** hidden window no longer suppresses notifications for the open chat ([779fef4](https://github.com/mjn81/cove-chat/commit/779fef42d9b43a02265f904f46749ddce3ab9edd))
* **files:** serve channel files to active channel members only ([8031356](https://github.com/mjn81/cove-chat/commit/803135692a442ecc4b4d72e42f31f5a8c169eb82))
* **rtc:** re-check channel membership on every call signal and evict on kick ([4934f6f](https://github.com/mjn81/cove-chat/commit/4934f6f5b4b6555504a6d9b1151b8aef9e4fe30f))
* **web:** selection highlight fills the whole message row ([886a802](https://github.com/mjn81/cove-chat/commit/886a802d9befdf709720b6a1dad97df815e69382))
* **ws:** validate invite messages against the sender's right to invite ([ba6497d](https://github.com/mjn81/cove-chat/commit/ba6497d5865dfbf6ee202c97e1e65b51bd67d636))


### Code Refactoring

* **clients:** remove dead legacy raw UDP voice clients ([97563d9](https://github.com/mjn81/cove-chat/commit/97563d955bc11034b2c229f0ff6eb0f1b16c50ef))
* **server:** remove the unencrypted audio-only UDP voice router ([e713dfb](https://github.com/mjn81/cove-chat/commit/e713dfb6e8410eafb5091cbe4ed4d97c2faf1db5))

## [0.10.0](https://github.com/mjn81/cove-chat/compare/v0.9.9...v0.10.0) (2026-11-05)


### ⚠ BREAKING CHANGES

* **android:** consume the paged API (api 2) and ask for the password on account deletion
* **web:** consume the paged API (api 2) and confirm account deletion with the password
* **api:** DELETE /api/users/me requires the current password
* **api:** paged list envelope, api_version 2

### Features

* **android:** consume the paged API (api 2) and ask for the password on account deletion ([ed108a8](https://github.com/mjn81/cove-chat/commit/ed108a85fa957b5a820e3444e562a84cf1d7f51a))
* **android:** in-app update check, verified download and system installer hand-off ([41ca663](https://github.com/mjn81/cove-chat/commit/41ca66343865d724b65672ad8ca7c378a878a1df))
* **android:** send X-Cove-Client, handle client_outdated and unknown message types ([d757da7](https://github.com/mjn81/cove-chat/commit/d757da79a8a6139a5ea30703ca90f502c71c0396))
* API standard v2, auto-update, audit hardening ([5939298](https://github.com/mjn81/cove-chat/commit/59392980dd3624b9680af425cb738c5ced77a0ec))
* **api:** add API standard, version negotiation and stable error codes ([d160098](https://github.com/mjn81/cove-chat/commit/d16009845d01c231de402e907ff0cd16657a7558))
* **api:** add owner-triggered server self-update (GET/POST /api/admin/update) ([72b5f77](https://github.com/mjn81/cove-chat/commit/72b5f7701f63d3ede8be01d58d9eaa3bdd21065e))
* **api:** DELETE /api/users/me requires the current password ([fc5579b](https://github.com/mjn81/cove-chat/commit/fc5579b84e50a7a3ed53a62d606cebe234675396))
* **api:** manifest update source, admin update notices and manual upload ([a68793a](https://github.com/mjn81/cove-chat/commit/a68793ad65dc2bb03631f7c914afd6113e18af17))
* **api:** paged list envelope, api_version 2 ([0022512](https://github.com/mjn81/cove-chat/commit/0022512032031dccbaada6f41876f4ac495f9851))
* **desktop:** add background auto-updater with verified staging and rollback ([5f0751b](https://github.com/mjn81/cove-chat/commit/5f0751ba33eed001118d05cec96a8e04346517dd))
* **desktop:** update source setting and opt-in downloads ([1917fe6](https://github.com/mjn81/cove-chat/commit/1917fe68ae7ac4bde8b8d0f8ad336ff9aa08d2ca))
* **site:** publish the release manifest at /releases/manifest.json ([aa61b03](https://github.com/mjn81/cove-chat/commit/aa61b0383cd1626fe6b5877c4abdfddbc8737d40))
* **update:** add shared self-update library (cove/update) ([33077a3](https://github.com/mjn81/cove-chat/commit/33077a3490d5be1c927f10613495846ceefea156))
* **web:** add server update card to the admin overview ([0f38ea6](https://github.com/mjn81/cove-chat/commit/0f38ea618048308bef8dc100021b46e05638392d))
* **web:** consume the paged API (api 2) and confirm account deletion with the password ([7908964](https://github.com/mjn81/cove-chat/commit/7908964825dd7f26bda46f4bb1900f2abb41a9c5))
* **web:** desktop update banner, settings and restart confirmation ([e4e67f9](https://github.com/mjn81/cove-chat/commit/e4e67f96211d147ea84da6277ed1d55e33083141))
* **web:** quiet update icon above the profile card, opt-in downloads and offline upload ([4bec7d8](https://github.com/mjn81/cove-chat/commit/4bec7d80b79d344eead21fd521432b115e29862a))
* **web:** send X-Cove-Client, handle client_outdated and unknown message types ([965988b](https://github.com/mjn81/cove-chat/commit/965988b90d717dcb418d409c8a8ebbd3efca4de9))


### Bug Fixes

* **api:** audit hardening - explore, roles, uploads, step-up, limits, error handling ([38e9df6](https://github.com/mjn81/cove-chat/commit/38e9df6ebb56a0e631e97420770fcedf8fac4063))
* **api:** one JSON error-envelope writer for every layer; 501 maps to feature_unsupported ([c7c3092](https://github.com/mjn81/cove-chat/commit/c7c30929e10e45f727d3e27b50c8bfebb340f6a3))
* **backend:** audit leftovers - rtc join status, voice log, ws headers, login timing ([ea62016](https://github.com/mjn81/cove-chat/commit/ea62016f7c6f8d08cd3cf90d5a9f60ecd36409ff))
* **server:** keep the Windows-only restart helpers in the Windows file so Linux lint passes ([47d9e4b](https://github.com/mjn81/cove-chat/commit/47d9e4bba0011656dfeae7875bfc6066ef2799b9))
* **web:** owner password for server update, restore field order, join public channels by id ([b3d321b](https://github.com/mjn81/cove-chat/commit/b3d321b1d27336bc262478294cbfb86c61e5ef7f))
* **ws:** enforce membership and ownership on read receipts, edits, whispers; rate-limit client events ([3ebb84a](https://github.com/mjn81/cove-chat/commit/3ebb84adc709b85b0e14614b86dab6c2205abab6))

## [0.9.9](https://github.com/mjn81/cove-chat/compare/v0.9.8...v0.9.9) (2026-11-02)


### Bug Fixes

* **desktop:** Cmd+Q quits for real on macOS and the nav rail icons sit closer to the traffic lights ([ec4357d](https://github.com/mjn81/cove-chat/commit/ec4357dbaf12d2c6d26dede7463bc7ef97e03d78))
* **desktop:** Cmd+Q quits on macOS, nav rail icons closer to the traffic lights ([6e3493e](https://github.com/mjn81/cove-chat/commit/6e3493ee110929bb2ca6867cccc872c0140c0a9b))

## [0.9.8](https://github.com/mjn81/cove-chat/compare/v0.9.7...v0.9.8) (2026-11-01)


### Features

* **android:** invites, multi-select, playlist, profile photos with cropper, Whisper on the chat UI, alerts, patterns ([22acaf2](https://github.com/mjn81/cove-chat/commit/22acaf23e6b50ed86b357ddb1f6d2108cb01ccd1))
* **backend:** invite message type, reject unknown message types, block editing invites ([6092eb3](https://github.com/mjn81/cove-chat/commit/6092eb3406beacdfb65e0a668b89f8048bf37383))
* invites, multi-select, playlist, profile photos, Whisper UI, alerts and patterns ([a175695](https://github.com/mjn81/cove-chat/commit/a1756950170438987c7543102de58bd339d22208))
* **web:** invite cards, multi-select, playlist, forward all types, whisper and call alerts, new chat patterns ([68d3ff0](https://github.com/mjn81/cove-chat/commit/68d3ff0458ee722df1cd1e00c1ab3de75ab26bd4))


### Bug Fixes

* **desktop:** hide from a goroutine on macOS close and use the toolbar title bar ([efa9656](https://github.com/mjn81/cove-chat/commit/efa9656d6c32c16674ad81fafb9fd08da7d32769))

## [0.9.7](https://github.com/mjn81/cove-chat/compare/v0.9.6...v0.9.7) (2026-10-30)


### Features

* **desktop:** themed tray menu with preference toggles, working tray clicks, forced quit ([a6fdf2e](https://github.com/mjn81/cove-chat/commit/a6fdf2e0798a2eaf3388b02b02bcdb3442fa0c20))


### Bug Fixes

* **web:** keep the demo banner below the desktop title bar and off signed-in screens ([d0484b9](https://github.com/mjn81/cove-chat/commit/d0484b9d09927631f9a737f0c4dbeb7cbca7b4a3))

## [0.9.6](https://github.com/mjn81/cove-chat/compare/v0.9.5...v0.9.6) (2026-10-30)


### Features

* **desktop:** glyph taskbar and tray icon that follows the Windows light/dark theme ([62b1679](https://github.com/mjn81/cove-chat/commit/62b1679bfa1e47d7580cb07fe198cae9074fa434))
* **desktop:** Telegram-style macOS window chrome, traffic lights inside the nav column ([bb4e305](https://github.com/mjn81/cove-chat/commit/bb4e305d93b26af220244218bf310a2760868f5a))


### Bug Fixes

* **backend:** allow the real macOS and Linux desktop origin (wails://wails) ([990daa8](https://github.com/mjn81/cove-chat/commit/990daa8ec3407fd9896fc797ebb3745646a58b1e))

## [0.9.5](https://github.com/mjn81/cove-chat/compare/v0.9.4...v0.9.5) (2026-10-30)


### Features

* **android:** passcode lock, devices page, invite cards, voice and video trimming, in-app video message recorder ([93e2fb9](https://github.com/mjn81/cove-chat/commit/93e2fb98c8e2ca92ad59291570bf8d4ad993e207))
* **backend:** active devices, login notices from a Cove system account, invite previews, offline GeoIP ([b50a92a](https://github.com/mjn81/cove-chat/commit/b50a92a87a6a6b78534395304b9f0fc039292f3e))
* **desktop:** OS keystore for the session, passcode lock, tray and autostart, safer downloads ([b1673a6](https://github.com/mjn81/cove-chat/commit/b1673a6517b1c66f6ec2754765c9a4708ab74add))
* **web:** devices list, owner notices, invite join cards, encrypted local cache and desktop passcode UI ([07a9fca](https://github.com/mjn81/cove-chat/commit/07a9fcad9abdfd88b32637adc634bb888d6c7825))
* **website:** refined navigation and responsive layout; regenerate API and config references ([60bcee5](https://github.com/mjn81/cove-chat/commit/60bcee51c779dd7eb4389b82a99007686701dd4c))


### Bug Fixes

* **desktop:** title bar stays above overlays and full-screen layers start below it ([4ab8394](https://github.com/mjn81/cove-chat/commit/4ab8394e13d15ff0cedaefe9bede461a76f124f0))
* **website:** download rows use one font size, tag stays beside the label, iOS no longer detected as macOS ([07ecf67](https://github.com/mjn81/cove-chat/commit/07ecf672992a6396f526742ee6955e311f8118a8))

## [0.9.4](https://github.com/mjn81/cove-chat/compare/v0.9.3...v0.9.4) (2026-10-28)


### Bug Fixes

* **auth:** don't throttle the sign-up challenge with the sign-in limiter ([e6d035e](https://github.com/mjn81/cove-chat/commit/e6d035ec16310aa47f49886070e7e17f3f6aca7a))

## [0.9.3](https://github.com/mjn81/cove-chat/compare/v0.9.2...v0.9.3) (2026-10-28)


### Features

* **auth:** replace Turnstile with a self-hosted ALTCHA sign-up check for every server ([6d93d88](https://github.com/mjn81/cove-chat/commit/6d93d88e4bb77de829cf641d22231d809068dbd1))


### Bug Fixes

* **dev:** make wails/dev rebuild the web client; add register page sign-up check tests ([9ef0c71](https://github.com/mjn81/cove-chat/commit/9ef0c71a4b1d935977ac14f75c673c3e9e92996e))
* **ws:** wait for connection work before the database closes ([73f4e15](https://github.com/mjn81/cove-chat/commit/73f4e15a58d11c263628e39841054ff947dfa936))

## [0.9.2](https://github.com/mjn81/cove-chat/compare/v0.9.1...v0.9.2) (2026-10-28)


### Features

* **clients:** https-first server addresses, public demo shortcut, connect docs ([b77ca22](https://github.com/mjn81/cove-chat/commit/b77ca225e791afb20f6f4f3d80f25961079ce10f))
* **demo:** Turnstile sign-up bot check and a dismissible demo banner ([d8f3853](https://github.com/mjn81/cove-chat/commit/d8f3853e7630b934db3887ef70813d6475415400))


### Bug Fixes

* **ci:** publish only our own artifacts, skip docker build records ([3434224](https://github.com/mjn81/cove-chat/commit/3434224b13aba840961d4d4b6ff59363bd995ae3))
* **clients:** save the https origin when http is redirected to https ([5150dbd](https://github.com/mjn81/cove-chat/commit/5150dbd2b1379cd26ad04f3204e8a2e64eb2c8e3))
* **website:** restore nav blur, per-arch download links, rebuild site after each release ([898075c](https://github.com/mjn81/cove-chat/commit/898075c1aa8be48270928f3bd475bdb5a8e33b1e))
* **ws:** allow the Wails desktop origins on the WebSocket ([af48b7f](https://github.com/mjn81/cove-chat/commit/af48b7f05f0aa9fdeb0d0bea07c44bd0b4b291ca))

## [0.9.1](https://github.com/mjn81/cove-chat/compare/v0.9.0...v0.9.1) (2026-10-28)


### Features

* add audio waveform generation and specialized file bubbles for media and voice messages ([b5cc54d](https://github.com/mjn81/cove-chat/commit/b5cc54dfd19edbbc526a41cbd6dcde6490563440))
* add channel settings UI, update active channel state on fetch, and broadcast channel updates to members ([8f8b492](https://github.com/mjn81/cove-chat/commit/8f8b49221ed839209bc6eaf76d9c93fb2c5a5778))
* add collapsible state and layout adaptivity to RightSidebar component ([bb3863e](https://github.com/mjn81/cove-chat/commit/bb3863eab76940e87bfe661aaa7b947aa2c3d2ff))
* add configurable CORS origins and file size limits to backend middleware ([8bbe125](https://github.com/mjn81/cove-chat/commit/8bbe125b1d04ef93701efed784b71b1fbfed6a66))
* add context menu component and expose member roles in channel API responses ([391259e](https://github.com/mjn81/cove-chat/commit/391259e94791544c015d99946b0ea9b0e56f4fda))
* add discard functionality to VoiceRecorder to prevent saving unwanted audio recordings ([8603f83](https://github.com/mjn81/cove-chat/commit/8603f83227a4db310a0912ddb2bd721ffc80a4d4))
* add Docker support, implement system stress test, and update project documentation. ([63b8e5c](https://github.com/mjn81/cove-chat/commit/63b8e5cbd94709117817bc9d3ebc0b62a5457139))
* add embedded WebRTC SFU and STUN/TURN server with frontend UI components ([53710b4](https://github.com/mjn81/cove-chat/commit/53710b4be830a7756c794ea1255d8606f7915c06))
* add file decryption progress bars to FileBubble and update API client to support progress tracking ([8599aaa](https://github.com/mjn81/cove-chat/commit/8599aaa2f403310e980bca657b413b9fe1ed49a0))
* add full-screen image/video preview and file name support to FileBubble component ([11bbf40](https://github.com/mjn81/cove-chat/commit/11bbf4041bd4342136eca51a46b499cf86168a57))
* add leave channel functionality with real-time broadcasting and optimize unread message counts using KSUID indexing ([9d5bfae](https://github.com/mjn81/cove-chat/commit/9d5bfaea73fa5437607d03d6e49d28abac13924d))
* add message search functionality to ChatTopbar and ChatArea ([9953f19](https://github.com/mjn81/cove-chat/commit/9953f19473141ff5700ca4bcd5bfef5214b8809b))
* add performance profiling, optimize sidebar rendering with memoization, and update backend models to support message replies. ([d11b977](https://github.com/mjn81/cove-chat/commit/d11b9771c8453d5c48144ea8467f53a32a482d0a))
* add personalized DM headers to message feed and clean up sidebar layout ([2cb6b1b](https://github.com/mjn81/cove-chat/commit/2cb6b1b8cdafbfa67e8f0808978be64cfe8590a8))
* add private channel support, implement membership authorization middleware, and update channel exploration API ([553b278](https://github.com/mjn81/cove-chat/commit/553b278f47e845ebcdf70bcd0e99c0a9d2d93fd5))
* add production docker-compose example and update base images and dependency installation ([904607d](https://github.com/mjn81/cove-chat/commit/904607dfd7be34e94792029aced7e49e192315e6))
* add release packaging script and documentation while removing project blueprint files ([9dcca60](https://github.com/mjn81/cove-chat/commit/9dcca60b8c5fad27d83ce58540e89bae0468d50b))
* add shared WebSocket manager, structured logger, and frontend error boundary ([699733a](https://github.com/mjn81/cove-chat/commit/699733a135d03aebfbe756131735a20833cae632))
* add support for interactive join invitations via URL parsing and chat previews ([c74d3af](https://github.com/mjn81/cove-chat/commit/c74d3afd28bdc4673a87ad7ed4a3f4e84a6b0dd4))
* add support for user avatars and implement light mode theme variables ([a400052](https://github.com/mjn81/cove-chat/commit/a400052e98df13a0ec43e786258e71820d7494e1))
* add swipe-to-reply functionality and mobile action menu to MessageItem ([7434349](https://github.com/mjn81/cove-chat/commit/743434953547d00182d4de5b71b31a16696925af))
* add tasks for modal gestures, light mode day tags, and Farsi i18n to TODO list ([7fb5251](https://github.com/mjn81/cove-chat/commit/7fb52512285e21ef14e858ee317c218dcd2e0949))
* add user volume and mute state management to voice store and UI components ([9b703be](https://github.com/mjn81/cove-chat/commit/9b703be9dfeaa485d15a2c8d4b2da11687781370))
* add Vazirmatn variable font support to tailwind configuration and global styles ([1caaa9d](https://github.com/mjn81/cove-chat/commit/1caaa9d449add001fdb94a0b67fe578462cc2b5b))
* add video messaging, client-side image compression, and new settings and chat features ([fea5642](https://github.com/mjn81/cove-chat/commit/fea56427b5f562f12de4a9488b9c8bb9561e3caf))
* add voice and microphone configuration tab to settings with input testing functionality ([7425787](https://github.com/mjn81/cove-chat/commit/74257878ee438965040642537de3821422d21b8b))
* add Wails environment detection, ServerSelection page, and platform configuration updates ([71552e5](https://github.com/mjn81/cove-chat/commit/71552e5cf8cd2f6ed569f3b004fb5e1d5ae8a3a4))
* add WebRTC keyframe request handling and improve remote media track routing ([c4d427e](https://github.com/mjn81/cove-chat/commit/c4d427e7808cee664ea5f78d44f79d51c9db38cd))
* add welcome header to top of chat feed and update loader visibility logic ([55afae1](https://github.com/mjn81/cove-chat/commit/55afae1ca2b4767a6f12c5fd0c134fbcb8ea825c))
* **admin:** restore a backup from the panel (replaces all data, signs everyone out) ([b9c7f78](https://github.com/mjn81/cove-chat/commit/b9c7f78f1deaf9588426db96180c5e80d01ab5c6))
* **admin:** restore subcommand, disconnect sockets on reset, README docs ([1358eb8](https://github.com/mjn81/cove-chat/commit/1358eb8aa35aefbfe8e4efc2d7d012be98a1b61c))
* **android:** add API client, WebSocket manager, models and crypto ([3da7afc](https://github.com/mjn81/cove-chat/commit/3da7afc9df4c3963b9cd48256cbc67167f776be0))
* **android:** add conversation list, chat and attachments ([74529c7](https://github.com/mjn81/cove-chat/commit/74529c711aec0d04e52227d0793f8326dfe7cc91))
* **android:** add Gradle project, manifest and resources ([488cb13](https://github.com/mjn81/cove-chat/commit/488cb1385929a1bdd2c7ebce420e9ba2b53c1bd4))
* **android:** add local message notifications ([ebc14e0](https://github.com/mjn81/cove-chat/commit/ebc14e06be154ec978958777ac1b8dcd8beb9195))
* **android:** add Persian and Arabic translations with RTL layout ([46f34f4](https://github.com/mjn81/cove-chat/commit/46f34f4655d89a848d6d3355cda71c4569f314da))
* **android:** add profile editing, avatars and remaining settings pages ([02b6645](https://github.com/mjn81/cove-chat/commit/02b664576a0e9ab9c8e0fe854d19ffe7572343c1))
* **android:** add server select, login and register screens ([15a5383](https://github.com/mjn81/cove-chat/commit/15a538316e2184436a2187fcc04883d8e8cc0e5a))
* **android:** add settings, friends and call screens ([af2c8f9](https://github.com/mjn81/cove-chat/commit/af2c8f96bb8be4bed7de1336bd4892e49f532f65))
* **android:** add theme, shared components and navigation ([ddeb37b](https://github.com/mjn81/cove-chat/commit/ddeb37b60715db3c315b462bae13ed9e6106179c))
* **android:** add voice and video messages ([db044fb](https://github.com/mjn81/cove-chat/commit/db044fb6de25cbf31d58d471f0848f79730a078c))
* **android:** add WebRTC and raw UDP calling engines ([1cac082](https://github.com/mjn81/cove-chat/commit/1cac0824e51a12eff90a7e1352b00e64a5dea2ec))
* **android:** add Whisper zero-persistence E2EE chats ([3cfc882](https://github.com/mjn81/cove-chat/commit/3cfc882444a80ddaad67cff6768c89217f6eff9e))
* **android:** Cove component kit, terracotta theme and renames ([02e2477](https://github.com/mjn81/cove-chat/commit/02e2477b65ba1c48614a19db8dd5209d6fef5fa7))
* **android:** in-place video playback with fullscreen and web-style voice player bar ([c559cba](https://github.com/mjn81/cove-chat/commit/c559cba430702f335644f88a50ceb4fdc66bd12d))
* **android:** long-press copy, mention profiles and [@mention](https://github.com/mention) suggestions ([1a214ae](https://github.com/mjn81/cove-chat/commit/1a214ae5e4191df76e573e760c4253397a77a274))
* **android:** mask invite codes and add expiry time ([ba76d68](https://github.com/mjn81/cove-chat/commit/ba76d68a83895e81429698412fc538fe3dc4ae27))
* **android:** match web conversation search/explore and message composer ([ab5bce1](https://github.com/mjn81/cove-chat/commit/ab5bce169fb92b57df7b044617146a8ed71a38ef))
* **android:** match web voice/video bubbles and date separator ([02b1d95](https://github.com/mjn81/cove-chat/commit/02b1d95d521dcc40286cadf78a47bf81525a5a44))
* **android:** mobile composer, chat backgrounds, full calls, Whisper, swipe reply/forward, new icon ([b2b4bfe](https://github.com/mjn81/cove-chat/commit/b2b4bfe7dfffbf1e9f8f5431467475ad83db79dd))
* **android:** native notification system with calls, inline reply and background connection ([6854ed8](https://github.com/mjn81/cove-chat/commit/6854ed8052ad49f1dd6305de214cec45aef52408))
* **android:** report unread count for launcher icon badges ([e471b29](https://github.com/mjn81/cove-chat/commit/e471b290d02325dabd179c0bedc2324547ea123c))
* **android:** restore backup from admin panel ([a65f841](https://github.com/mjn81/cove-chat/commit/a65f841fc3cf2295f332485dc9d6aae3677d88f2))
* **android:** rewrite group calls for the NodeTalk SFU protocol ([8c687fc](https://github.com/mjn81/cove-chat/commit/8c687fce82ef52f9cfa2edcb17624ae2960df933))
* **android:** server admin panel and invite-aware register screen ([2602198](https://github.com/mjn81/cove-chat/commit/2602198061eb987bf0ac1f4362654340cdda4aa5))
* **android:** show web-sent video files as playable video tiles ([9153d81](https://github.com/mjn81/cove-chat/commit/9153d817d1a8d973d230fc0bc4d71438ef33c650))
* **android:** tappable links, emails and mentions in messages ([1b23365](https://github.com/mjn81/cove-chat/commit/1b233658e7dd3380fce3a70b259e6d4120d70d46))
* **backend:** opt-in demo mode with user cap, per-IP signup limit and demo flag ([7dac285](https://github.com/mjn81/cove-chat/commit/7dac285c5f1fc2373217cabab56918cebe4e3825))
* **backend:** single-source version via root VERSION and ldflags ([048e249](https://github.com/mjn81/cove-chat/commit/048e2490288235b0b4518d5024e2cda3633987cf))
* **brand:** rename NodeTalk to Cove ([63c28a0](https://github.com/mjn81/cove-chat/commit/63c28a05aaebffacb6ad07eeea6d30bf9deac07b))
* broadcast encrypted channel keys to members via WebSocket upon channel creation ([4ba7162](https://github.com/mjn81/cove-chat/commit/4ba71622e97cef22f84f9c9475bb4bd9aec0822f))
* **calls:** call layout, controls and incoming-call refinements on web and Android ([e7ff645](https://github.com/mjn81/cove-chat/commit/e7ff645450b2a7c22ff0120907a24f24d71f1768))
* **docker:** ship ffmpeg in the server image and document it ([a4bef19](https://github.com/mjn81/cove-chat/commit/a4bef190ac0ee13263962931b352614345d3f79b))
* implement channel management with support for updating channel settings and deleting groups ([502180f](https://github.com/mjn81/cove-chat/commit/502180fea422423fbc3fcc36359b8d1b1c8b9b41))
* implement channel member role management with UI controls and refactor websocket logic into handlers ([ad2c138](https://github.com/mjn81/cove-chat/commit/ad2c138b386b37a026ba14ec65f3e3e7f5e554e7))
* implement custom AudioContext-based voice player with playback controls and seeking ([b09ff0a](https://github.com/mjn81/cove-chat/commit/b09ff0abff2dc7f44bf9b1407626d85bceb468d4))
* implement custom hooks for users, channels, and messages, enhance error translation, and refactor chat input logic ([8d00456](https://github.com/mjn81/cove-chat/commit/8d00456c05fac404d05eed1e2414d71b2681e059))
* implement DM de-duplication, add member names to channel responses, and update UI to display resolved display names ([6f24750](https://github.com/mjn81/cove-chat/commit/6f24750ec591c13dc388879b0df582f54cc8d71e))
* implement interactive speed control slider for the voice player ([bd9c1f0](https://github.com/mjn81/cove-chat/commit/bd9c1f018d03ed215d489ec5e5b0fcd05992e3fe))
* implement message editing and deletion with persistence, updated cursor-based pagination, and a reusable confirmation modal. ([90507b5](https://github.com/mjn81/cove-chat/commit/90507b5cd4b177f724c9c54feac05d36951b4ee1))
* implement mobile-responsive layout with sidebar navigation and navigation drawer ([c1ce395](https://github.com/mjn81/cove-chat/commit/c1ce395fc205108ecca206e5ad3cbc57b7e7f5e8))
* implement native cross-platform desktop notifications using beeep library ([cb11771](https://github.com/mjn81/cove-chat/commit/cb11771537549b7f54c7c007a450d1faaa7df39a))
* implement native macOS microphone permission requests and configuration for Wails app ([d7320f1](https://github.com/mjn81/cove-chat/commit/d7320f11247c4a42b4b113c6dd0682f463e43992))
* implement persistent message caching using IndexedDB with Dexie ([3e43bb8](https://github.com/mjn81/cove-chat/commit/3e43bb809222e5998a759636773320dcaa58f05b))
* implement public channel discovery and join functionality with user ID-based member management ([ff46a66](https://github.com/mjn81/cove-chat/commit/ff46a6683f8ceac975daebbf57ddfa7ea64684b7))
* implement realtime user presence tracking and update status display in UI ([5ce44c3](https://github.com/mjn81/cove-chat/commit/5ce44c3e7e01e9ae1291d5b265ae327f22232755))
* implement SaveFile functionality across frontend and backend ([116ad7e](https://github.com/mjn81/cove-chat/commit/116ad7e3b934701378c7a9b6a98d66e133b43ee0))
* implement secure file upload with ZSTD compression, AES-GCM encryption, and thumbnail generation, and add UI components for chat message rendering. ([b04abad](https://github.com/mjn81/cove-chat/commit/b04abad37237b3eb55549748803048b90847cda5))
* implement SendChannelKey and invoke it upon channel membership joining ([1f79823](https://github.com/mjn81/cove-chat/commit/1f79823e3848141966fa14f1c349da197b6255ef))
* implement system-wide notification sounds and browser desktop notifications for new messages and group joins ([446f0fc](https://github.com/mjn81/cove-chat/commit/446f0fc2243c0cdeb2da4ff523e71cd11fe17fd1))
* implement user presence status updates and real-time broadcasting ([19f8448](https://github.com/mjn81/cove-chat/commit/19f8448736b706f1f4d516f52cc0c11d18fe6ed6))
* implement virtualized message list with infinite scrolling and optimized grouping logic ([1770486](https://github.com/mjn81/cove-chat/commit/1770486f080c0e7b252c72919e07e9707506cc95))
* implement voice chat system with Wails-based UDP streaming and UI controllers ([2926201](https://github.com/mjn81/cove-chat/commit/2926201409717820fe4306abd8a88c56dc3a6d98))
* implement WebSocket connection fallback to direct sockets when SharedWorker is unavailable and support token authentication via query parameter ([a0ea9ab](https://github.com/mjn81/cove-chat/commit/a0ea9ab6ad47254bb1ce5532cc86a6a0096c594c))
* implement Whisper zero-persistence E2EE messaging and update video recorder modal layout ([8d684ab](https://github.com/mjn81/cove-chat/commit/8d684ab7ac5e2056ddec0d47ba95b9281e050a15))
* improve user authentication, session management, and chat mention functionality ([84cd875](https://github.com/mjn81/cove-chat/commit/84cd8756c33388f99f8cf81b7b86c84ae85c6567))
* include additional user profile fields in login response and update UI components for avatar and channel rendering ([e3d66c9](https://github.com/mjn81/cove-chat/commit/e3d66c90fcec37deced3d25c63a96a1b9930f463))
* initial NodeTalk implementation — Phases 0–4 ([df1b195](https://github.com/mjn81/cove-chat/commit/df1b1954b36425ecc14fb90f07fbbed162209b62))
* introduce status preference system and update UI to display granular user presence states ([174c8e7](https://github.com/mjn81/cove-chat/commit/174c8e7f63b3f3652d650abb44aed66191825ce9))
* migrate notification settings to global store and improve UI layout in settings tabs ([3efc662](https://github.com/mjn81/cove-chat/commit/3efc6624e37fe6313cc8d4c3954f0f91e8719eaf))
* migrate thumbnail generation to WebP format and enhance FileBubble UI animations ([5d77cb4](https://github.com/mjn81/cove-chat/commit/5d77cb45e51f8b0b5a51cd0f74da2ea0fb174693))
* restructure the entire project + adding complete light mode ([f9a20af](https://github.com/mjn81/cove-chat/commit/f9a20af9a31d5f32dcd3d5bbbe980ebd5ffb2ca1))
* return full channel response when joining or already a member of a channel ([5c25dd9](https://github.com/mjn81/cove-chat/commit/5c25dd97af6939d8ab834c4a3d68a2f9cda0881d))
* server admin panel with registration modes, invites and owner tools ([e5ab79e](https://github.com/mjn81/cove-chat/commit/e5ab79ed2add486898e938f924a018c56be702c0))
* update application and favicon assets with optimized raster image data ([8c090af](https://github.com/mjn81/cove-chat/commit/8c090af0265daa5712219e8569d44e14477c07c0))
* update build assets, add Vazirmatn font, and refresh desktop app bundle ([3df8e64](https://github.com/mjn81/cove-chat/commit/3df8e64cf99c2680263f9ffe04472e1d197b3fad))
* updating frontend left sidebar and its related apis ([1e7bc56](https://github.com/mjn81/cove-chat/commit/1e7bc56a995d455494b4d68c0221bb1f0a4b773a))
* **web:** long-press copy, clickable mention profiles, working mention suggestions; clean lint ([07e2632](https://github.com/mjn81/cove-chat/commit/07e2632ccf0cf0a711a00c1c670e242cc4b81106))
* **web:** make URLs and emails in messages clickable ([f0a4251](https://github.com/mjn81/cove-chat/commit/f0a42517980ad6baecdbbffcf09de5ba5a6b679e))
* **web:** mask invite codes, pointer cursor on menu items, reusable date-time picker ([38e4b04](https://github.com/mjn81/cove-chat/commit/38e4b045cc47792f13abeeb98b696817f3e487dc))
* **web:** mobile-friendly composer and topbar with a single record/send action button ([629f948](https://github.com/mjn81/cove-chat/commit/629f948a09989e81302f4270d87ff64246f63dd5))
* **web:** shared design system ([27245ac](https://github.com/mjn81/cove-chat/commit/27245acb07c68e756310673cda01617d4bbb7d08))
* **website:** accurate app mockup, star banner, faster theme ripple, number fixes ([3777cda](https://github.com/mjn81/cove-chat/commit/3777cda31fe0be140ac2601db1a564b87a522bb2))
* **website:** add landing site, docs and roadmap (EN/FA/AR) ([3ea4598](https://github.com/mjn81/cove-chat/commit/3ea4598a732d1bbc397e4bf1723b711e18e20c32))
* **website:** composer demo with mode dots, fix stat number sizing and layout ([a0e0533](https://github.com/mjn81/cove-chat/commit/a0e05338526f8f1ba56a99842ff4bc07ac2b5b1b))
* **website:** mark builds as Beta, read pre-releases from GitHub; update release plan ([2c8b436](https://github.com/mjn81/cove-chat/commit/2c8b4362b4c2a8c80c2de2be988ab4c27cf17d8b))
* **website:** per-card hover colors and subtle textures on the feature cards ([689b9a4](https://github.com/mjn81/cove-chat/commit/689b9a4402c491afa1766b1fc0b1165eb9fcecf5))
* **website:** SEO, covechat.dev, docs layout, rename fallout ([eb44553](https://github.com/mjn81/cove-chat/commit/eb44553b2165014e90f09c6c7ba917be5e07b155))
* **web:** terracotta theme and semantic tokens ([cdf5649](https://github.com/mjn81/cove-chat/commit/cdf564917f1d44c25a86584682f2673184147f5c))


### Bug Fixes

* **android:** fall back to sent duration for voice files without a duration header ([a8cec76](https://github.com/mjn81/cove-chat/commit/a8cec76864d6744143498bcb9f2c30527125ae65))
* **android:** load zstd-jni from its Android AAR so attachments decode ([2a71f1a](https://github.com/mjn81/cove-chat/commit/2a71f1a5b9ad1b026cb01637de1c003d3b5fbc1f))
* conditionally render context menu separator in RightSidebar based on promotion permissions ([e893488](https://github.com/mjn81/cove-chat/commit/e89348835c29562022dee9676b6a4beeaeab7877))
* constrain max width of reply preview text in MessageItem to prevent layout overflow ([ef6713a](https://github.com/mjn81/cove-chat/commit/ef6713a1e4825e21b8f1cc9d7b49c05bac4ce9c4))
* only display tooltip content in right sidebar when collapsed ([7a11794](https://github.com/mjn81/cove-chat/commit/7a11794a70432ecdd9c9306e90810694cde74f64))
* prevent duplicate channels in store during creation ([dd981f7](https://github.com/mjn81/cove-chat/commit/dd981f7cc2138fba855876a7ba98571c2dd64dc3))
* prevent websocket message reordering and shared worker memory leaks with comprehensive unit tests ([240beca](https://github.com/mjn81/cove-chat/commit/240beca4e978fb3a5d60876945edeefd81cd76de))
* resolve race condition in server initialization by reordering dependency startup ([44766d9](https://github.com/mjn81/cove-chat/commit/44766d9016dca51ad07ec78e6baa565ff0eb5a69))
* **rtc:** return an empty ICE server list and replace a stale session on rejoin ([f75004f](https://github.com/mjn81/cove-chat/commit/f75004f979f5e3981b04928dd766075c06445ba6))
* **web:** banner default, right sidebar leave button, whisper placeholder, icons ([80704c2](https://github.com/mjn81/cove-chat/commit/80704c24f122457b8bb580450e49b1e4d6ae2324))
* **web:** date picker clicks were swallowed inside dialogs; default minute shown ([f9e59dd](https://github.com/mjn81/cove-chat/commit/f9e59dd828a41da866e217a2bdb6fb3f11f3d4cb))
* **web:** harden the call manager (join timeout, mic retry, serialised publish offers) ([f816671](https://github.com/mjn81/cove-chat/commit/f8166718715b06f1f0a0af84273bebb58cc901bd))
* **website:** drop the loading-state [encrypted] preview from the app mockup ([2bb3ca7](https://github.com/mjn81/cove-chat/commit/2bb3ca71b7045b4fbeecdad49e098ebda9db6de9))
* **website:** keep 'Your keys.' on one line and stop the gradient clipping descenders ([a1e1c8c](https://github.com/mjn81/cove-chat/commit/a1e1c8c579330b5efd4964de15047084c85d0b91))
* **website:** keep card textures clear of the card border ([bf0aa0b](https://github.com/mjn81/cove-chat/commit/bf0aa0b77ffc51db53e6872745952baead0e450b))
* **website:** remove icon hover zoom and star banner wobble ([60341ca](https://github.com/mjn81/cove-chat/commit/60341ca8d6345564c154df10aa4b1366c210aec8))
* **website:** tech marquee in RTL pages ([de89ff7](https://github.com/mjn81/cove-chat/commit/de89ff7b2edb8d269ae7551e8f8ee168a5b1ee6a))
* **website:** treat empty SITE_URL/SITE_BASE as unset ([c583029](https://github.com/mjn81/cove-chat/commit/c583029181a071f199bee560f6203476a8a75795))
* **website:** unique feature card textures; hover color now actually per card ([27cbb3f](https://github.com/mjn81/cove-chat/commit/27cbb3ff1882d4d5dabb395c8f46062065f598d3))
