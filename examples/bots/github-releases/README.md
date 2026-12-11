# GitHub releases

Posts new releases of GitHub repositories to a chat, and answers `/releases` with the latest release of each one. It shows
timers, the settings form (repositories and the channel for announcements), `http_fetch` with an allow-listed host
(`api.github.com`) and the key-value store.

```
node packages/cove-bot-sdk/build.mjs examples/bots/github-releases
```

Upload the result in **Server admin > Uploaded bots** as the server owner. See `docs/design/bot-packages.md` for the format.
