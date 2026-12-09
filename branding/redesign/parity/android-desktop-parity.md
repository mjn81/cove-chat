# Android and desktop parity with the web client (Tidewater)

Reference: client-web at main (PRs #152-#184). Desktop's UI is client-web, so only native shell pieces are listed for it.

| Item | Web | Android status | Desktop status | Action taken |
|---|---|---|---|---|
| Harbour Blue palette, coral badges, logo | done | match | n/a (web view) | none |
| Standard / doodle icon style option | done | match (CoveStyledIcons, Appearance row) | n/a | none |
| AvatarInitial ink centring | done | match (InitialsAvatar centres by ink bounds) | n/a | none |
| Doodle: no chat open (paper plane + envelopes) | NoChatOpenDoodle | n/a: phone UI has no empty chat pane, the list is the home screen | n/a | none |
| Doodle: offline | OfflineDoodle (wide chat pane only) | n/a, same reason (Android shows a connection dot) | n/a | none |
| Doodle: DM start (walkie-talkies) | done | match | n/a | none |
| Doodle: group start (cups) | done | match | n/a | none |
| Doodle: no files / links | done | match | n/a | none |
| Doodle: no friends | done | match | n/a | none |
| Doodle: not found | NotFoundPage | n/a, no route-based 404 on Android | n/a | none |
| Doodle: empty pins | done | match | n/a | none |
| Doodle: empty conversations, no search results, encrypted devices, connect | done | match | n/a | none |
| Empty chat start block shown once history loaded, centred | done (#180) | mismatch: block hung at the bottom of an empty chat | n/a | fixed in ChatScreen (centred in the feed when empty and loaded) |
| Online-status picker selected state | primary/20 fill, primary ring, semibold (#177) | mismatch: card fill, faint ring, medium weight | n/a | fixed in AccountUi.StatusPicker |
| Fitted bubble tail | done | match (round 4) | n/a | none |
| Single / double ticks | done | match (round 4) | n/a | none |
| "Seen by" in message menu | done | match (#175) | n/a | none |
| Slow-mode exempt note | done | match (round 4) | n/a | none |
| Link-preview time placement | done | match (round 4) | n/a | none |
| Forward modal spacing | done | match (round 4) | n/a | none |
| Account header card | done | match (round 4) | n/a | none |
| Wallpaper packs, 3 new motifs per pack | done | match (patterns regenerated in #178) | n/a | none |
| Paper wallpaper quieter and warmer | done | match (#181) | n/a | none |
| Select / dropdown chevron inset, composer and rail alignment | done | match (#181) | n/a | none |
| Plural forms (fa/ar) | done | match | n/a | none |
| App icon png/ico | Tidewater | launcher icon is vector Tidewater | match: appicon.png and appicon.ico (16-256 px) render the boxed Harbour Blue mark; no .icns is stored, Wails builds it from appicon.png | none |
| Tray / taskbar icon | glyph | n/a | match: icon-light/icon-dark ico, 16-256 px | none |
| .exe icon | | n/a | build/windows/icon.ico is the glyph-only light icon by design (gen-desktop-icons.mjs) | left as designed |
| Window background before the web view paints | theme background | n/a | partial: fixed #0D131B, so light themes flashed dark | fixed: web reports its theme background (`SetWindowBackground`), the shell recolours the window and saves it for the next start |
| Notification popup background | | n/a | fixed #0D131B (popup follows dark default) | left, popup is shown after the page paints |
| Window title, about/splash, installer artwork | "Cove" | n/a | no splash, about dialog or installer artwork exists in the repo; wails.json points at build/appicon.* which are current | none |
| Account banner default | empty = theme primary (Harbour Blue), 16 presets | mismatch: indigo #5865F2 default and Discord-first presets | n/a | fixed in SettingsPages (empty default, web presets) |
| Layout direction | independent of the language (5507a902) | match: the setting applies immediately through LocalLayoutDirection; verified on device; DirectionTest covers the resolution | n/a | none |
