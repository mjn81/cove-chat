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
- `chat-start.svg` replaces `channel-welcome.svg` (the pier and lantern) for the start of a channel; the string is rebuilt by
  `tools/fix-chat-start.mjs` so it joins the bottoms of the two cups.
