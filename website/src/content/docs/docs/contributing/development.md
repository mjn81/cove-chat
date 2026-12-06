---
title: Development setup
description: Set up a local Cove development environment and find your way around the repository.
---

## Repository tour

| Path | What it is |
|---|---|
| `backend/` | Go server: REST, WebSocket hub, WebRTC SFU, BadgerDB |
| `client-web/` | React 19, Vite, TypeScript, Tailwind, Shadcn, React Query, Zustand |
| `client-android/` | Native Android client |
| `client-desktop/` | Wails desktop shell |
| `website/` | This site |
| `Makefile` | Single entry point for builds, tests and linting. Run `make help` |

## Run locally

```bash
make front/install
make dev          # backend and web client together
```

Or separately: `make dev-back` and `make dev-front`. The web client runs on `http://localhost:5173`, which matches the default `server.frontend_origin`.

`make dev-back` builds the server to a fixed path (`backend/bin/cove-server-dev`, with `.exe` on Windows) and runs that file. `go run` would use a new temporary path on every start, and Windows Defender Firewall would ask for network access each time. With a fixed path it asks once and remembers your answer. `make dev-back` also sets `COVE_BIND_HOST=127.0.0.1`, so the dev server listens on loopback only (HTTP, WebRTC and the embedded TURN server) and Windows shows no prompt at all.

`make test` does the same for the test binaries: each one is copied to `backend/bin/test/<package>.test` (with `.exe` on Windows) before it runs, through `scripts/go-test-exec.sh`. Every test socket binds `127.0.0.1`.

## Conventions

- Use `make` targets rather than raw `go` or `pnpm` commands whenever one exists.
- The web client uses **pnpm only**. Do not commit `package-lock.json` or `yarn.lock`.
- Search for existing hooks, utilities and helpers before writing new ones.
- No mock data. If the UI needs an endpoint that does not exist, build the backend route first.

See [Testing and standards](../testing-and-standards/) before opening a pull request.
