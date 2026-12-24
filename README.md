<div align="center">

# <img src="./frontend/public/logo.svg" width="320" alt="Kepler" />

### Character chat and roleplay, mobile first, on any OpenAI-compatible model

[![Go](https://img.shields.io/badge/Go-1.27%20·%20Gin-00ADD8?logo=go)](https://go.dev/)
[![Next.js](https://img.shields.io/badge/Next.js-16-black?logo=nextdotjs)](https://nextjs.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-17%20·%20Neon-4169E1?logo=postgresql&logoColor=white)](https://neon.tech/)
[![Tailwind](https://img.shields.io/badge/Tailwind-4%20·%20shadcn%2Fui-38BDF8?logo=tailwindcss)](https://tailwindcss.com/)
[![Vercel](https://img.shields.io/badge/Deploy-Vercel-000?logo=vercel)](https://vercel.com/)

**Kepler is a Janitor-AI-style character platform: community characters with markdown pages, reusable lorebooks and sandboxed JavaScript scripts, user personas, per-chat memory, and streamed replies from the LLM each user brings.**

[Frontend](./frontend) · [Backend](./backend) · [Work plans](./docs/plans) · [Agent rules](./AGENTS.md)

<br/>

<img src="https://img.shields.io/badge/Characters-Markdown%20%2B%20Tavern%20PNG-f7f4ef?style=for-the-badge&labelColor=101012" alt="Characters"/>
<img src="https://img.shields.io/badge/World-Lorebook%20%2B%20JS%20Scripts-d9a441?style=for-the-badge&labelColor=101012" alt="Scripts"/>
<img src="https://img.shields.io/badge/LLM-Bring%20your%20own-e64468?style=for-the-badge&labelColor=101012" alt="Bring your own LLM"/>
<img src="https://img.shields.io/badge/Keys-AES--256--GCM-02d95c?style=for-the-badge&labelColor=101012" alt="Encrypted keys"/>

</div>

---

## Overview

**A Note on Development:** This project was built with strict architectural oversight. While AI tools were leveraged to accelerate development, every line of code was explicitly directed, reviewed, and deeply understood. There is no 'vibecoding' here. AI acts solely as a velocity multiplier for a deliberately engineered system.

Kepler is a character chat app. Creators publish characters; anyone can chat with them on their phone, with their own persona, and with the model they choose. Kepler ships no model of its own: each user connects an OpenAI-compatible endpoint (OpenRouter, DeepSeek, a proxy, or a local server in development), and the backend streams the reply.

The product surface:

- **Explore** — browse public characters by tag and rating (Terbatas / Tanpa batas, the latter only for signed-in adults).
- **Character page** — markdown description with images, multiple greetings, definition (when the creator shows it), and the scripts it uses.
- **Character editor** — Janitor-style General / Definition tabs, Tavern PNG import, token counts per section, greetings pager, example dialogue.
- **Scripts** — reusable **lorebooks** (world knowledge triggered by whole-word keywords, chained to related entries, placed in world info or close to the latest messages) and **advanced** scripts (JavaScript that reshapes the prompt from what was said), attachable to many characters.
- **Chat** — streamed replies, regenerate, edit any message in place (Save & regenerate on the latest one), delete one message or rewind the chat from it, per-chat generation settings, author's note, a prompt preview that shows exactly what the model receives, and a context bar with the provider's token usage (input, cached, output, reasoning; chat totals count every swipe).
- **Memory** — auto summary: when a chat fills 75 % of its context length, the oldest messages become chapters until it is back to about half (the latest 20 always stay in full); chapters merge into a story so far, and summaries add facts. Every layer is editable and sent to the model. Context length goes up to 1M tokens for models that support it.
- **Images in chat** — attach up to 4 photos; they upload only when the message is sent, and vision models (DeepSeek V4.1 Flash, Gemini) read them.
- **Web tools** — with a Tavily key in Settings → Tools and **Web** on in a chat, the character can search the web and read pages mid-reply, with source cards in the chat.
- **Personas** — who *you* are in a chat (`{{user}}`), one default.
- **Settings → LLM** — per-user connection profiles: base URL, model list, connection test, custom prompt; one active.

Characters under 18 are never allowed, and the default prompt keeps the model in role without asking it to bypass its provider's rules.

## Architecture

```mermaid
flowchart TB
  User[User · mobile browser] --> Web[Next.js Frontend<br/>Vercel · sin1]
  Web -->|REST + SSE| API[Go API<br/>Gin + GORM · Vercel · sin1]
  API --> DB[(PostgreSQL<br/>Neon · Singapore)]

  API --> Prompt[Prompt builder<br/>pure function]
  API --> Sandbox[Script sandbox<br/>goja · 150 ms · no I/O]
  Sandbox --> Prompt
  API --> Box[Secret box<br/>AES-256-GCM API keys]
  API --> Safe[Safe HTTP client<br/>blocks private networks]
  Safe --> LLM[User's LLM endpoint<br/>OpenAI-compatible]
```

## Flow

```mermaid
sequenceDiagram
  participant U as User
  participant W as Frontend
  participant A as Go API
  participant S as Script sandbox
  participant L as User's LLM

  U->>W: send message
  W->>A: POST /chats/:id/messages
  A->>A: load character, persona, memory layers, history after the last summary
  A->>A: lorebook scripts: whole-word keys in last N messages, 2 recursion rounds, lore budget
  A->>S: advanced scripts, in order
  S-->>A: personality / scenario / world info
  A->>A: Build(): system + history + author's note, trimmed to context
  A->>L: chat/completions (stream) with the active profile's key
  L-->>A: deltas
  A-->>W: SSE delta … done
  W-->>U: reply appears as it is written
```

## How a reply is built

`backend/src/service/agent/prompt_service.go` (`Build`) is one pure function, covered by tests:

1. one **system** message: global prompt (or the profile's custom prompt), personality, scenario, persona ("About {{user}}"), active world info, memory (story so far, chapters, facts), example dialogue;
2. the **history**: the chosen greeting as the first assistant message, then the turns;
3. the **author's note** and reply-length hint, `author_note_depth` messages from the end;
4. past `context_size - max_tokens`, the oldest history goes first; the system message never does.

`{{char}}` and `{{user}}` are replaced everywhere. `GET /api/v1/chats/:id/prompt-preview` returns the exact messages, token estimates per section, and what every script did.

## Scripts

| Kind | What it does | Limits |
|---|---|---|
| Lorebook | Entries enter the prompt when a key appears as a whole word in the last *message depth* (1–10) messages, when an active entry mentions their key (2 rounds), or always; higher priority first. Placed in World info or *In the chat* 0–10 messages from the end, with a canon line. Lore takes at most a quarter of the context; lower-priority entries are left out first and shown in Prompt preview | 200 entries, 8,000 chars each |
| Advanced | JavaScript reads `context.chat.last_message(s)`, may change `context.character.personality` / `.scenario`, push `context.world_info` | 20 KB code, 150 ms, no network/files/timers, capped allocations, 4 at a time |

A failing script is skipped and reported in the preview; the reply still goes out. Someone else's private script shows only its name.

## Images

Avatars, covers, persona and script images go to **Neon Object Storage**
(S3-compatible, bucket `kepler-media`, `public_read`). The browser downsizes
and re-encodes to WebP first; `POST /api/v1/uploads` checks the bytes are a
real PNG/JPEG/WebP/GIF of at most 4 MB and 4096 px, names the object
`u/<user>/<kind>/<random>.<ext>` and signs the PUT with SigV4. Importing a
Tavern PNG uploads the card image as the avatar. Without `STORAGE_*` the
endpoint answers 503 and the editor falls back to pasted URLs.

## Stack

| Layer | Technology |
|---|---|
| Frontend | Next.js 16 (App Router, cacheComponents), React, Tailwind 4, shadcn/ui (radix), three.js, react-markdown |
| Backend | Go 1.27, Gin, GORM, PostgreSQL, JWT (HS256), bcrypt, goja |
| Database | Neon Postgres 17 and Object Storage, `aws-ap-southeast-1` |
| Hosting | Vercel (`kepler-web`, `kepler-api`), region `sin1` |
| Design | getdesign.md "Suno Analysis": dark listening-room canvas, ivory pills, Instrument Serif display, aura colour |

## Repository

```text
frontend/        Next.js app: landing, explore, character pages and editor, chat, scripts, personas, settings
  app/                      routes
  components/               UI (components/ui = restyled shadcn)
  http/                     API client and types
  lib/                      helpers (Tavern PNG parser, script themes, tokens)
backend/         Go API
  src/app/                  bootstrap and server
  src/config/               env and database
  src/http/                 handlers, middleware, routes
  src/model/                GORM models
  src/repository/           queries (only place that touches *gorm.DB)
  src/scripting/            the JavaScript sandbox
  src/config/               database, env, the HTTP client that refuses private addresses
  src/secret/               AES-256-GCM box for API keys
  src/http/                 routes, middleware, request (body types), handlers, response
  src/service/              services only: agent (the character), external (one file per outside system), one folder per domain
  migrations/               numbered SQL, applied in order
  test/                     all Go tests
docs/plans/      work plans and changelogs
```

## Quick Start

```bash
createdb keplerai
for f in backend/migrations/*.sql; do psql keplerai -f "$f"; done
```

```bash
cd backend
cp .env.example .env          # DATABASE_URL, JWT_SECRET, ENCRYPTION_KEY
go mod tidy
go run .                      # :8080
go test ./test/...
```

```bash
cd frontend
cp .env.example .env.local    # NEXT_PUBLIC_API_URL=http://localhost:8080
npm install
npm run dev                   # :3000
```

Sign up, then **Profil → Pengaturan** (`/settings`) to add an LLM profile. With `APP_ENV=development` the base URL may point at localhost (Ollama, LM Studio); otherwise only public https endpoints are accepted.

## Deploy

Two Vercel projects from this repo, both in `sin1`, with Postgres on Neon.
Production: **https://kepler-ai-app.vercel.app** (web) and
**https://kepler-ai-api.vercel.app** (API, health at `/healthz`).

| Vercel project | Root Directory | Environment variables |
|---|---|---|
| `kepler-api` | `backend` | `DATABASE_URL`, `JWT_SECRET`, `ENCRYPTION_KEY`, `CRON_SECRET`, `CORS_ALLOWED_ORIGINS`, `APP_ENV=production`, `STORAGE_ENDPOINT`, `STORAGE_REGION`, `STORAGE_BUCKET`, `STORAGE_ACCESS_KEY_ID`, `STORAGE_SECRET_ACCESS_KEY` |
| `kepler-web` | `frontend` | `NEXT_PUBLIC_API_URL` |

- The API listens on `PORT` (Vercel sets it); `LISTEN_ADDR` is for local runs.
- `backend/vercel.json` builds with `GOFLAGS=-mod=mod`; commit `go.sum` after `go mod tidy` anyway.
- Run new migrations against Neon, in order, before deploying code that needs them.
- Never change `ENCRYPTION_KEY` once users have saved keys: they become unreadable.

## API

| Method | Path | Auth |
|---|---|---|
| POST | `/api/v1/auth/register`, `/auth/login` | – |
| GET | `/api/v1/me` | user |
| GET | `/api/v1/public/characters?q=&tags=a,b&limit=&offset=` (q: name, chat name, bio, tag or `@creator`; every tag must match), `/public/characters/:id`, `/public/tags?limit=`, `/public/scripts[/:id]` | optional |
| GET/POST/PUT/DELETE | `/api/v1/characters[/mine \| /:id]` | user |
| GET/POST/PUT/DELETE | `/api/v1/scripts[/mine \| /:id]`, POST `/scripts/run` | user |
| GET/POST/PUT/DELETE | `/api/v1/personas[/:id]` | user |
| POST | `/api/v1/uploads` (multipart `file`, `kind`) | user |
| GET/POST/PUT/DELETE | `/api/v1/prompts[/:id]`, PUT `/prompts/active` `{id\|null}` (named system prompts, one active per user) | user |
| GET/POST/PUT/DELETE | `/api/v1/llm-profiles[/:id]`, POST `/:id/activate`, `/test`, `/models`, GET `/:id/balance` (Command Code, DeepSeek, OpenRouter) | user |
| GET/POST | `/api/v1/chats?character_id=&q=&limit=&offset=` (summaries), GET `/chats/:id` | user |
| GET | `/api/v1/chats/characters?q=&sort=latest\|most\|name` (characters you chat with) | user |
| PATCH / PUT / GET | `/chats/:id/settings`, `/chats/:id/memory`, `/chats/:id/prompt-preview` | user |
| POST | `/chats/:id/memory/compact` (`{force}`): summarize the oldest uncovered messages into a chapter | user |
| POST | `/chats/:id/scene`: write the scene status (place, time, mood, people present) of the newest reply, and off-screen notes when they are on | user |
| DELETE | `/chats/:id/off-screen`: clear the off-screen notes, so they are written again from the story | user |
| PATCH | `/chats/:id/messages/:mid` (`{content}`): edit a message; a reply's edit changes its selected version | user |
| DELETE | `/chats/:id/messages/:mid` (`?following=true`): delete a message, or it and everything after it; returns the chat | user |
| POST | `/chats/:id/messages`, `/chats/:id/regenerate`, `/chats/:id/continue` (SSE: `reasoning`, `delta`, `tool`, `done`, `error`); send takes `{content, images}` | user |
| GET/PUT/DELETE | `/api/v1/settings/web-search` `{api_key}`, POST `/settings/web-search/test` (Tavily key, never returned) | user |
| PUT | `/chats/:id/messages/:mid/swipe` `{index}` | user |

Character and chat ids are UUIDs; a malformed one is a 400. Messages,
personas, scripts and LLM profiles keep integer ids.

### Replies

- **Thinking mode** per chat (`reasoning`: off, low, medium, high). On, the
  request carries `reasoning_effort` (or `reasoning.effort` on OpenRouter).
  Thinking from `reasoning_content`, `reasoning` or a leading `<think>` block
  streams as `reasoning` events, is saved on the message and is never sent
  back to the model.
- **Swipes**: regenerate adds a version to the newest reply instead of
  replacing it (up to 20); `‹ n/m ›` picks one, and the prompt uses the one
  picked.
- **Continue**: a reply that stopped at `max_tokens` (`finish_reason:
  length`) is marked truncated; continue asks the model to carry on and
  appends the text.
- **Images**: photos ride on the user message as `image_url` parts; only
  the 3 newest image messages are sent again, older ones become `[image]`.
- **Web tools**: the reply loop is an Eino `compose.Graph` (model → tools →
  model, at most 3 tool rounds, no tools on the last). `web_search` and
  `read_page` call Tavily; results enter the prompt wrapped as web data, and
  each call is a saved card (`tools` on the message and on each swipe).

All JSON responses are `{ status_code, message, data }`.

## Docs

Work plans, decisions and changelogs live in [`docs/plans/`](./docs/plans): scaffold, character editor, LLM settings, scripts, and deploy. Rules for agents and contributors are in [`AGENTS.md`](./AGENTS.md).
