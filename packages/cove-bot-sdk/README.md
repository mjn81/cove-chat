# Cove bot SDK

Write a bot for a Cove server, pack it into a `.covebot` file and let the server owner upload it in the admin panel.
The full format and the host API are in [docs/design/bot-packages.md](../../docs/design/bot-packages.md) and on the
website (Docs, Bots, "Write an uploadable bot").

## Go (the supported way)

The SDK is a normal Go module using the standard Go toolchain (1.24 or newer). No TinyGo needed.

```go
package main

import covebot "github.com/cove-suite/cove-chat/packages/cove-bot-sdk/go"

func init() { covebot.OnEvent(handle) }

func main() {} // a bot is a library: the server calls handle() for every event

func handle(ev *covebot.Event) error {
	if ev.Type == "command" && ev.Command.Name == "hi" {
		_, err := covebot.Reply(ev, "Hello!")
		return err
	}
	return nil
}
```

Layout of a bot directory:

```
manifest.json   what the bot is and what it asks for (see the spec)
avatar.png      square PNG, 32 to 512 px
rules.json      optional: declarative rules, same schema as the marketplace
go.mod, *.go    the code
```

Build and check it:

```
node packages/cove-bot-sdk/build.mjs examples/bots/echo
```

This compiles with `GOOS=wasip1 GOARCH=wasm -buildmode=c-shared`, writes `echo.covebot` next to the directory and
re-reads it with the same checks a server runs. Add `-key private.key` to sign it (`covebot keygen private.key` makes a
key and prints the public key for the server's `bots.uploads.public_key`).

Test your logic on your own machine with `go test`: `covebot.SetTestHost` replaces the server, so a test can feed events
with `covebot.Dispatch` and look at what the bot sent. See `go/covebot_test.go`.

Things to know:

- A bot instance is stopped after a while without events and its memory is gone. Keep anything that must last in the
  key-value store (`KVSet`).
- Every event handler has a time limit (`limits.call_ms`) and the bot a memory limit. A handler that loops forever is
  stopped; a bot that keeps crashing is switched off and the admins are told.
- The bot only sees what its permissions allow: events it asked for, actions it asked for, hosts on its allow-list.

## JavaScript

Not shipped as a supported path yet. The server runs any WebAssembly reactor module that exports the functions listed
in the spec (`cove_alloc`, `cove_on_event`, optionally `cove_free` and `cove_init`, plus `memory`) and imports only the
`cove_v1` host module, so a JavaScript engine compiled to WebAssembly (QuickJS through Javy, for example) can be wrapped
to speak it. That wrapper is not part of this repository yet; if you build one, the host API reference in the spec is
all it needs.

## Other languages

Anything that compiles to WebAssembly (WASI preview 1, reactor style) works: Rust (`wasm32-wasip1`, a `cdylib`),
Zig, C. Implement the exports and imports from the spec; the Go SDK in `go/` is a short reference implementation.
