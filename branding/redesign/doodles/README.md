# Doodles

`*.svg` here are the cleaned illustrations (ink `currentColor`, accent `var(--doodle-accent)`, knock-out `var(--doodle-paper)`).
`bboxes.json` holds each crop box `[x, y, w, h]`; `tools/gen-doodles.mjs` turns them into the web components.

## Android port: required drops

Apply the same edits when porting to Android, otherwise orphaned ink shows.

- `no-files.svg`: drop path indexes 7, 8, 9 (the ball's two paper fills and its coral fill). Cut the ball's outline out of
  path 5 (the crab): subtract everything within 76 units of paths 7, 8, 9 except the claw (keep box 3100,1380 to 3420,1720),
  then subtract the rectangle 3330,1736 to 3470,1815. `gen-doodles.mjs` does this (`cuts`); copy the generated path data
  from `client-web/src/components/doodles/doodles.generated.tsx` (`NoFilesDoodle`) if easier.
- `empty-conversations.svg`: drop 1, 3. `connect.svg`: drop 13. `no-friends.svg`: drop 6. `empty-pins.svg`: drop its coral dot.
- `chat-start.svg`: nothing to drop, but paths 1 and 2 (the paper fills of the two cup bodies) must be the closed versions: the
  old string left a slit shaped like it in each fill, which shows as faint lines inside the cups on light surfaces.
  `tools/fill-chat-start-cups.mjs` closes them (grow then shrink by 70 units, mitred); copy path 1 and 2 data from
  `client-web/src/components/doodles/doodles.generated.tsx` (`ChatStartDoodle`) if easier.
- `chat-start.svg` replaces `channel-welcome.svg` (the pier and lantern) for the start of a channel; the string is rebuilt by
  `tools/fix-chat-start.mjs` so it joins the bottoms of the two cups.

## Android

`client-android/tools/gen_doodles.mjs` reads `doodles.generated.tsx` (so the drops and cuts above are already applied) and writes
`DoodleData.kt`; add a `Doodle` enum entry in `Doodles.kt` for any doodle the app shows. `dm-start.svg` needs no drops: it is the
start of a direct message (`Doodle.DmStart`), as `chat-start.svg` is for a channel.
