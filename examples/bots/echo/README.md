# Echo

The smallest Cove code bot. `/echo text` repeats the text, `/count` says how many times the bot has echoed. It shows the
event handler, replying, and keeping state in the key-value store.

Build the package and upload it in **Server admin > Uploaded bots** (a server owner is needed because it contains code):

```
node packages/cove-bot-sdk/build.mjs examples/bots/echo
```

Text with spaces has to be quoted in the web app: `/echo "hello there"`. See `docs/design/bot-packages.md` for the format.
