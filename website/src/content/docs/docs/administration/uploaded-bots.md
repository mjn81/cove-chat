---
title: Uploaded bots
description: Bring your own bot to your server as a .covebot file, how to review and approve what it asks for, who may install code, and how to update, switch off and remove it.
---

An uploaded bot is a bot you bring yourself, as a `.covebot` file, instead of picking one from the [marketplace](/docs/administration/bot-marketplace/). A package can hold ready-made rules, code that runs in a sandbox on your server, or both. The bot shows up as a normal bot account with the BOT badge.

If you want to write a bot, see [Bot packages](/docs/api/bot-packages/).

## Who can do what

| | Owner | Admin | Moderator |
| --- | --- | --- | --- |
| See the bot lists and logs | yes | yes | yes, read-only |
| Upload a file to look at it | yes | yes | no |
| Install, update and change settings of a bot made of **rules** | yes | yes | no |
| Install, update and change settings of a bot that has **code** | yes | yes | no |
| Switch a bot off | yes | yes | yes |
| Switch a bot on, remove it | yes | yes | no |

Code runs on your server, so it is limited to the owner and admins. They are asked for their password again when installing or updating a bot with code, switching it on, or changing its settings. A moderator who tries to install sees: "Only server admins can install bots. Ask an admin or the server owner."

## Turn it on

Open **Settings > Server admin > Settings** and find the **Uploaded bots** options. They are off until you switch them on.

| Setting | What it does |
| --- | --- |
| Uploaded bots enabled | The master switch. Turning it off stops every uploaded bot without deleting anything. |
| Allow uploaded bots with code | Off means only rule packages are accepted. Owner only. |
| Require signed packages | Refuses a package that is not signed by the key below. Owner only. |
| Package signing key | The ed25519 public key (base64) you trust. Owner only. |
| Largest package, Most uploaded bots | Size and count limits. |
| Time per event (the time the bot's own code runs), memory, events per minute, run time per minute, stored data | The default and the most a bot may ask for. A bot gets what it asks for, up to your maximum. |
| Web requests per minute, longest web request, largest web response, largest request body | What a bot may fetch from the web. A bot with little memory gets a smaller response than the maximum and reads the rest in parts. |
| Longest total time per event | The most one event may take, waiting for the web included. The time limit above does not count that waiting. |
| Crashes before a bot is switched off, counting window | The rule that switches off a bot that keeps failing (5 failures in 10 minutes by default). |

## Install a bot

1. Open **Settings > Server admin > Uploaded bots** and press **Upload bot**.
2. Drop a `.covebot` file in the window, or choose it. The server checks the whole file before anything is stored. If the file is broken or unsafe you get a plain message saying why.
3. Read the review. It lists what the bot can do: which messages it reads, what it may send, which websites it may contact and how much data it may keep. A bot that reads messages can read the text of every message in the chats you add it to, so the review says so. It also says whether the package is signed.
4. Fill in its settings, choose the group chats to add it to, and press **Install**. For a bot with code you confirm with your password.

Nothing runs until you approve. The server installs exactly the file you reviewed, with exactly the permissions you saw.

## Look after a bot

Open a bot in the list to see whether it is running, its version, how much it used (events handled, failures, run time, memory, stored data) and its log. From there you can:

- **Update**: upload a newer version of the same bot. If it asks for more than you approved before, you review the new items and approve them again. A version that asks for less needs no approval.
- **Switch off** and **Switch on**.
- Change its **settings**. Secret settings, such as tokens, are never shown again; leave them empty to keep the saved value.
- **Remove**: deletes the bot, what it stored, its settings and its log. Messages it already sent stay in the chats.

## When a bot misbehaves

Every bot runs in a sandbox with a time limit for each event, a memory limit and a budget per minute. The time limit counts only the time the bot's own code runs; waiting for a web answer (an AI service, for example) does not count, but the whole event is cut off after the longest total time (120 seconds by default). A bot that is too slow or runs out of memory is stopped for that event only. If it fails five times within ten minutes (you can change both numbers), the server switches it off, writes a line in its log and sends a notice to the server admins. Check the log, then switch it on again when it is fixed.

## What the sandbox allows

A bot cannot touch files, environment variables or the network on its own. It can only use what Cove offers it: send messages in chats it was added to, keep a small amount of its own data, set timers, and contact the exact websites you approved over HTTPS. Requests to private or local addresses are always refused, even for a website you approved.

Cove chats are encrypted on the server and the server holds the keys, as it does for every other bot. An uploaded bot sees messages the same way an API bot does.

## The audit log

Installing, updating, changing settings of, switching and removing an uploaded bot are written to the [audit log](/docs/administration/audit-and-retention/).

Android does not manage uploaded bots yet; use the web app.
