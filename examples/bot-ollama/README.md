# bot-ollama: a local AI bot for Cove

A small example bot that summarises a channel and translates text with a language model running on your own machine
through [Ollama](https://ollama.com). It talks only to your Cove server and the Ollama URL you configure: no message
leaves your network. It is a standalone Go module modelled on `examples/bot-go`.

## Commands

| Command | What it does |
| --- | --- |
| `/ozet [n]` | Reads the last `n` messages of the channel (default 50, at most 200) and posts a Turkish summary followed by "Aksiyon maddeleri" (action items). Long answers are split into several messages. |
| `/ceviri <dil> <metin>` | Translates the text into `tr`, `en`, `fa`, `ar` or `ru`. Use quotes for several words. |

The bot answers the command at once ("Son 50 ileti özetleniyor...") and posts the result when the model is done. One
model request runs at a time; a second one is told to try again shortly.

## Setup

1. Install Ollama and pull a model: `ollama pull qwen2.5:7b-instruct`.
2. Create a bot in the Cove admin area with the scopes `messages.read` (to read history for `/ozet`) and
   `messages.send` (to post the result). Add it to the channels where people should use it.
3. Run it:

```sh
export COVE_URL=https://chat.example.com
export COVE_BOT_TOKEN=...
go run .
```

| Variable | Meaning |
| --- | --- |
| `COVE_URL`, `COVE_BOT_TOKEN` | Your server and the bot token (required). |
| `OLLAMA_URL` | Default `http://127.0.0.1:11434`. |
| `OLLAMA_MODEL` | Default `qwen2.5:7b-instruct`. |
| `COVE_WEBHOOK_ADDR`, `COVE_WEBHOOK_SECRET` | Receive signed webhooks instead of using the gateway. |

A `.env.local` file next to the program is read too.

## Behaviour and limits

- A model request times out after 120 seconds. On any failure people see one short Turkish message; the details go to
  the bot's log, which never contains message text.
- The transcript sent to the model is chronological, one line per message with the time and author name. Messages
  without text (files, voice) are skipped. If it is longer than about 24,000 characters the oldest lines are dropped.
- Summaries and translations come from a small local model and can be wrong. Treat them as drafts.
- Everyone who can use the command can have the channel's recent history summarised by the bot, so add the bot only to
  channels where that is acceptable.

## Checks

```sh
go vet ./... && go test ./...
```

The tests use a fake Ollama and a fake Cove server on `127.0.0.1`.
