# Chat Images and Web Tools

| | |
|---|---|
| **Version** | 1.10 |
| **Status** | Done |
| **Date Created** | 2026-12-21 |
| **Last Updated** | 2026-12-22 |

| Version | Date | Change |
|---|---|---|
| 1.10 | 2026-12-22 | UNVERIFIED 2 resolved in production: in the owner's chat `d338f248…` the character described an uploaded photo correctly (dress, neckline, veil, tiara) through the owner's proxy |
| 1.9 | 2026-12-22 | Section "Drag, drop and paste (1.8)": results recorded; a paste that also carries text (copied from a document) pastes the text only |
| 1.8 | 2026-12-22 | Owner's request: photos can be dropped anywhere in the chat window, and pasted into the composer, without the paperclip. New section "Drag, drop and paste (1.8)" at the end holds its definition of done, impacted files, code shape, flow and verification |
| 1.7 | 2026-12-21 | Header: status Done. Code Shape (UNVERIFIED 1) resolved in production: through Command Code's `/chat/completions`, the owner's chat `a2e7f1c1…` ran two `web_search` calls (both done, cards saved on message 27) and every reply with medium thinking finished untruncated. UNVERIFIED 2 (image URLs) still waits for the owner's first photo |
| 1.6 | 2026-12-21 | Verification Plan: migration 008 applied to the Neon test branch, then to `main` with the owner's approval (22 messages kept, columns defaulted); code pushed and deployed |
| 1.5 | 2026-12-21 | Code Shape and Impacted Files corrected to match the implementation. `Build` keeps its own `PromptMessage {Role, Content, Images}` instead of `[]*schema.Message`, so the prompt preview JSON stays the same and `Build` stays free of Eino; `chat.SchemaMessages` converts it before the graph. `Toolbox.Run` returns a `ToolOutcome` only (a failed call is a failed card, never an error), and `ChatService.Reply` takes `SendInput` and `ReplyEvents`. The image check is the pure `chat.OwnImages(media, userID, urls)` behind a consumer interface `chat.MediaSource` (implemented by `external.ObjectStorage`). Development only: `TAVILY_BASE_URL` (honoured when `APP_ENV=development`) points the Tavily client at a local stand-in for end-to-end runs. UI/UX: saved tool cards sit above the reply text (positions inside the text are not stored); the Web pill links to Settings → Tools while no key is saved. Verification Plan: `TestOwnImages_*`, `TestChatMessage_SwipeKeepsItsToolCards`, `TestTavilyClient_ExtractReportsFailedPage` and the live `web_search_service_live_test.go` added; live Command Code test still pending (UNVERIFIED 1, 2) |
| 1.4 | 2026-12-21 | Header: status Draft → Approved (owner approved v1.3, implementation starts) |
| 1.3 | 2026-12-21 | Owner's confirmation: one LLM is the agent, no multi-agent. Definition of Done (Reply loop) states it: the character is the only agent, there is no supervisor, router or sub-agent like PulsarFi's Quasar, Nova and Comet; only PulsarFi's `compose.Graph` pattern is reused |
| 1.2 | 2026-12-21 | Owner's correction: a photo is uploaded if and only if the message is submitted. Definition of Done (Images), Feature Description (Images), UI/UX (composer) and Impacted Files (`ChatRoom.tsx`, `ImageAttachments.tsx`) changed: picked files stay in the browser as local previews (`URL.createObjectURL`), removing one or leaving the chat uploads nothing, and Send resizes and uploads them first, then sends the message with the returned URLs; a failed upload sends nothing and keeps the draft and the picked photos. Verification Plan: Playwright asserts no `/uploads` request before Send and none after removing a photo |
| 1.1 | 2026-12-21 | Review against AGENTS.md and the coding-style skills. Impacted Files: added `AGENTS.md` §7.1 (SSE events now `reasoning`, `delta`, `tool`, `done`, `error`) and a reuse check for `Images`. Code Shape: the compiled graph is per-process state, so `replyGraph` gets a tier note and a `sync.Once`; the live test is named as a file (`reply_graph_live_test.go`) instead of a test name. Verification Plan: the live test file named the same way |
| 1.0 | 2026-12-21 | Initial draft: image attachments in chat, Tavily `web_search` / `read_page` tools, a reply loop built as an Eino `compose.Graph`, and characters that ask back |

## Problem Statement

A character can only read text, and it can only answer from what the model
already knows. The owner wants three things:

1. **Read images.** Send a photo (for example a ring) and the character
   describes it in character. Both models the owner uses read images:
   `deepseek/deepseek-v4.1-flash` and `google/gemini-3.8-flash`, served
   through Command Code's OpenAI-compatible endpoint, which accepts text and
   image parts.
2. **Look things up while talking.** "Ava, we're meeting the board later, can
   you find our stock data?" The character narrates ("Hold on, let me check…"),
   searches the web, reads pages, and answers from what it found, with the
   sources visible in the chat.
3. **Talk back and forth.** The character asks clarifying questions ("Which
   ticker? For what period?") instead of guessing, then acts on the answer.

Command Code forwards built-in tools such as `web_search` to the upstream
provider, which accepts or refuses them; DeepSeek has no hosted search, so a
built-in tool cannot work for both models. Function tools are executed by the
client. The search therefore runs in Kepler through Tavily, called as a
function tool that every tool-calling model can use.

The owner asked for the reply loop to follow PulsarFi's agentic backend:
Eino with `compose.Graph` (`compose.NewGraph`, `AddLambdaNode`,
`NewGraphBranch`, `WithMaxRunSteps`), the LangGraph-style graph Eino offers in
Go.

## Definition of Done

- **Images:** the composer has an attach button. Up to 4 images per message,
  shown as local thumbnails before sending and inside the user's bubble after.
  **A photo is uploaded if and only if its message is submitted:** picking a
  photo, removing it, or leaving the chat sends nothing to the server. Send
  uploads the photos through the existing `/uploads` endpoint with a new
  `chat` kind, then sends the message with their URLs. If any upload fails,
  nothing is sent and the draft and photos stay in the composer. The
  model receives them as `image_url` parts. Only the 3 most recent user
  messages that carry images send them; older ones send the text
  `[image]` so long chats stay cheap. A model that refuses images surfaces
  the provider's error in the chat, as other provider errors do today.
- **Web tools:** Settings has a **Tools** tab where the user saves a Tavily
  API key (encrypted with `src/secret`, never returned, only a hint) and tests
  it. A chat has a **Web** pill in the composer, next to **Think**; it is
  enabled only when a key is saved. When on, the model gets two tools:
  `web_search(query, topic, time_range)` and `read_page(url)`.
- **Reply loop as a graph:** one reply is a `compose.Graph` with a `model`
  node and a `tools` node joined by a branch. **One LLM is the agent:** the
  character's own model decides when to call a tool and writes the answer.
  There is no supervisor, router or sub-agent (unlike PulsarFi's Quasar, Nova
  and Comet); only PulsarFi's graph pattern is reused. At most 3 tool rounds per reply;
  the model node offers no tools on the last round, so the reply always ends
  in text. The loop streams token by token exactly as today.
- **Live tool cards:** while a tool runs the chat shows a card in the reply
  ("Ava is searching *BBCA stock price December 2026*", "Ava is reading
  idx.co.id"), then its sources (title, domain, link). Cards are saved with
  the message and with each swipe, so a reload or a swipe shows them again.
- **Grounded figures:** when tools are offered, the prompt tells the model to
  state real-world figures only from tool results, to say plainly when a
  search found nothing, to ask a clarifying question when a request is
  ambiguous, and to stay in character while doing so. Tool results enter the
  prompt wrapped as data from the web, never as instructions. Fictional facts
  inside the story are not affected.
- **Asking back:** no new UI. The prompt rule above, plus the existing chat,
  covers it.
- **No regressions:** thinking, swipes, continue (which offers no tools),
  truncation, author's note, lore, scripts, and the prompt preview behave as
  today. Every Go test passes; the stream tests move from `LLMClient` to the
  graph.
- **Clean-up found while planning:** `LLMProfile` receiver `lLMProfile` →
  `profile`; `upload_service.go` variable `headers` (holds the height) →
  `height`; parameters named `msgs` → `messages`.

## Feature Description

### Reply graph

`generate` keeps loading data, running scripts and calling `Build` (still the
only place that decides prompt order, AGENTS.md §4). It then hands the built
messages to a compiled graph instead of calling `LLMClient.Stream`:

```
START → model ──branch──▶ tools ──▶ model … ──▶ END
                 (no tool calls, or round limit reached)
```

- `model` streams from the profile's Eino `ToolCallingChatModel`, passes
  each chunk through the existing `<think>` splitter, and forwards text and
  reasoning to the SSE callback. It concatenates the chunks into one
  assistant message and appends it to the turn state.
- The branch goes to `tools` when that message has tool calls and the round
  limit is not reached; otherwise to `END`.
- `tools` runs each call (Tavily), emits `tool` SSE events (`running`, then
  `done` or `failed`), appends one `tool` message per call, and increments
  the round counter.
- Compiled once per process with `compose.WithMaxRunSteps(2*maxToolRounds + 2)`.

The final saved reply text is the concatenation of every round's text, so
the narration ("Hold on, let me check…") and the answer both stay in the
message. Tool messages are not saved into history; later turns see only the
reply text and its cards.

### Why lambdas, not `adk.ChatModelAgent`

PulsarFi's v2.18 moved back to `adk.ChatModelAgent`, but that agent owns its
own ReAct loop and model options. Kepler needs per-chat sampling settings
(temperature, top-k, repetition penalty, reasoning level), the `<think>` tag
splitter, `finish_reason: length` detection for the Continue button, and SSE
events for each tool call. Lambda nodes inside our own `compose.Graph` give
that control and still follow PulsarFi's `buildGraph` shape. The owner asked
for `compose.Graph` explicitly.

### Model client

`llmprofile.Active` returns an Eino `einoopenai.NewChatModel` built from the
profile (base URL, decrypted key, model) with
`HTTPClient: external.SafeHTTPClient(...)`, so user-supplied base URLs stay
behind the private-address block (AGENTS.md §6). Per-call settings go through
model options: `model.WithTemperature`, `WithMaxTokens`, `WithTopP`, and
`einoopenai.WithExtraFields` for `top_k`, `repetition_penalty`,
`reasoning_effort`, or OpenRouter's `reasoning: {effort}`, matching today's
request body. `LLMClient` stays for `Test` and `Models` only.

### Tavily

`web_search` calls `POST https://api.tavily.com/search` with
`search_depth: basic` (1 credit), `max_results: 5`, the model's `topic`
(`general`, `news`, `finance`) and optional `time_range`. `read_page` calls
Tavily Extract, so the Kepler server never opens a user- or model-chosen URL
itself. Results are cut to 6,000 characters per call before entering the
prompt. A failure (bad key, quota, timeout of 15 s) returns an error text to
the model, marks the card failed, logs with `chat_id`, and never fails the
reply.

### Images

Picked files stay in the browser as `Blob`s with `URL.createObjectURL`
previews (revoked on remove, on send and on unmount). On Send the composer
resizes each to 1,568 px (`prepareImage`), uploads them in order to
`/uploads` with kind `chat` (same 4 MB and dimension limits), and only then
calls the send endpoint with the returned URLs. The Send button shows a
spinner during the upload; a failed upload shows the error and keeps
everything so the user can retry. The send endpoints take `images: [url]`; each URL
must be a public URL of this storage under `u/<userID>/chat/`, so a user can
only attach their own uploads. The URL is sent to the model as is.

## Impacted Files

**Docs**
- [NEW] `docs/plans/chat-images-web-tools.md`: this plan.

**Backend**
- [NEW] `backend/migrations/008_chat_images_tools.sql`: `chat_messages.images JSONB DEFAULT '[]'`, `chat_messages.tools JSONB DEFAULT '[]'`, `chats.web_tools BOOLEAN DEFAULT false`, table `web_search_keys (user_id BIGINT PRIMARY KEY REFERENCES users ON DELETE CASCADE, key_enc BYTEA NOT NULL, key_hint TEXT NOT NULL, updated_at TIMESTAMPTZ)`.
  - Reuse check: `llm_profiles` holds many named LLM proxies per user with an active flag, and a search key is a single, different kind of credential; `users` is owned by `auth` and holds no settings; `prompts` holds prompt text. None fits without changing its meaning.
- [MODIFY] `backend/go.mod`: add `github.com/cloudwego/eino v0.9.15`, `github.com/cloudwego/eino-ext/components/model/openai v0.1.13` (PulsarFi's versions).
- [MODIFY] `backend/src/model/chat.go`: `ChatMessage.Images`, `ChatMessage.Tools`, `Swipe.Tools`, `Chat.WebTools`; new `ToolActivity`, `ToolSource`, `ToolActivities` (JSONB valuer and scanner, like `Swipes`).
- [NEW] `backend/src/model/web_search_key.go`: `WebSearchKey`.
  - Reuse check: `LLMProfile` stores a sealed key the same way; this model copies its shape and does not reuse the type, because it has no base URL, model or active flag.
- [NEW] `backend/src/repository/web_search_key_repository.go`: `Find`, `Save`, `Delete`. Sibling of `llm_profile_repository.go`.
- [MODIFY] `backend/src/repository/index.go`: register it.
- [NEW] `backend/src/service/external/tavily_client.go`: `TavilyClient.Search`, `TavilyClient.Extract`.
  - Reuse check: `llm_client.go` and `object_storage.go` are the only outside clients; neither speaks Tavily.
- [NEW] `backend/src/service/websearch/web_search_service.go`: key settings (save, remove, test, hint), the two tool definitions, and running one tool call.
  - Reuse check: `llmprofile` owns proxy settings and building the model; putting search there would give one service two credentials and two jobs (AGENTS.md §9.1).
- [NEW] `backend/src/http/handlers/websearch/handler.go`: `GET/PUT/DELETE /settings/web-search`, `POST /settings/web-search/test`.
- [MODIFY] `backend/src/http/routes/router.go`, `backend/src/service/index.go`: wire them.
- [NEW] `backend/src/service/chat/reply_graph.go`: the graph, its nodes, branch and turn state.
  - Reuse check: `chat_service.go` holds the turn lifecycle; the loop is a separate owner (graph shape and round limit), the same split PulsarFi uses for `orchestrator_service.go`.
- [NEW] `backend/src/service/chat/think_splitter.go`: moved unchanged from `llm_client.go`; the graph is its only user now.
- [MODIFY] `backend/src/service/chat/chat_service.go`: `LLMSource` returns an Eino model; new consumer interface `ToolSource`; `Reply`/`Regenerate` take images; `generate` runs the graph and saves text, reasoning, truncation and tool cards; `Delta` and `ToolEvent` callbacks.
- [MODIFY] `backend/src/service/chat/prompt_builder.go`: history messages carry images; `Build` returns `[]*schema.Message`; the "tools" section and its token count; image token estimate (1,024 per image); the `[image]` placeholder for older images.
- [MODIFY] `backend/src/service/llmprofile/llm_profile_service.go`: `Active` builds the Eino model; receiver and `msgs` clean-up.
- [MODIFY] `backend/src/service/external/llm_client.go`: delete `Stream`, `Delta`, `StreamResult`, `thinkSplitter`; keep `Complete` and `ListModels`.
- [MODIFY] `backend/src/service/upload/upload_service.go`: kind `chat`; `headers` → `height`.
- [MODIFY] `backend/src/http/handlers/chat/handler.go`: `images` in send and regenerate bodies, `web_tools` in settings, SSE `tool` event.
- [MODIFY] `backend/src/model/llm_profile.go`: receiver `profile`.
- [MODIFY] `backend/test/service/chat/prompt_builder_test.go`, [NEW] `backend/test/service/chat/reply_graph_test.go` (fake `ToolCallingChatModel`, fake tools), [NEW] `backend/test/service/external/tavily_client_test.go` (`httptest`), [NEW] `backend/test/service/websearch/web_search_service_test.go`, [MODIFY] `backend/test/service/external/llm_client_test.go` (stream tests move to `reply_graph_test.go`), [NEW] `backend/test/model/tool_activity_test.go`.

**Frontend**
- [MODIFY] `frontend/app/chats/[id]/ChatRoom.tsx`: attach button, picked photos held as local blobs until Send, upload-then-send on submit, Web pill, tool cards in the streaming and saved reply.
- [NEW] `frontend/components/chat/ToolActivity.tsx`: one card per tool call, collapsible sources, `ToolActivitySkeleton` while running.
  - Reuse check: `Thinking.tsx` is the closest (collapsible, live state), but it renders one text block; a tool card has a title, a status and a list of links. It follows `Thinking.tsx`'s layout and tokens.
- [NEW] `frontend/components/chat/ImageAttachments.tsx`: thumbnails in the composer (local object URLs, remove buttons) and in bubbles (uploaded URLs).
  - Reuse check: `components/media/ImageField.tsx` handles one avatar or cover with a URL fallback; the composer needs several small images in a row.
- [NEW] `frontend/components/settings/WebSearchPanel.tsx`: the Tavily key form.
  - Reuse check: `PromptsPanel.tsx` is a list editor; the proxy form in `settings/page.tsx` is the closest shape (key field with hint, Test button) and is followed.
- [MODIFY] `frontend/app/settings/page.tsx`: **Tools** tab.
- [MODIFY] `frontend/http/client.ts`, `frontend/http/types.ts`: `images`, `tools`, `web_tools`, the `tool` stream event, web-search settings calls.
- [MODIFY] `frontend/lib/image.ts`: `chat` kind at 1,568 px.

**Root**
- [MODIFY] `README.md`: images and web tools; the Tavily key.
- [MODIFY] `AGENTS.md` §7.1: chat replies stream `reasoning`, `delta`, `tool`, `done` and `error` events.

## Code Shape

### Before / After

`chat.LLMSource` (`chat_service.go`)

```go
// Before
type LLMSource interface {
    Active(ctx context.Context, userID int64) (*external.LLMClient, error)
}

// After
type LLMSource interface {
    Active(ctx context.Context, userID int64) (ReplyModel, error)
}

type ReplyModel struct {
    Model einomodel.ToolCallingChatModel
    OpenRouter bool
}
```

`ChatService.Reply` and `generate` (`chat_service.go`)

```go
// Before
func (service *ChatService) Reply(ctx context.Context, userID int64, chatID string, content string, onDelta func(external.Delta) error) (model.ChatMessage, error)

func (service *ChatService) generate(ctx context.Context, chat model.Chat, onDelta func(external.Delta) error, mode genMode) (model.ChatMessage, error) {
    llm, err := service.LLM.Active(ctx, chat.UserID)
    // ...
    built := Build(input)
    result, err := llm.Stream(ctx, built.Messages, external.Params{...}, onDelta)
    // ...
}

// After
func (service *ChatService) Reply(ctx context.Context, userID int64, chatID string, message SendInput, events ReplyEvents) (model.ChatMessage, error)

func (service *ChatService) generate(ctx context.Context, chat model.Chat, events ReplyEvents, mode genMode) (model.ChatMessage, error) {
    replyModel, err := service.LLM.Active(ctx, chat.UserID)
    // ...
    tools, err := service.toolsFor(ctx, chat, mode)
    input.ToolsOffered = len(tools.Definitions) > 0
    built := Build(input)
    result, err := runReply(ctx, ReplyRun{Model: replyModel, Messages: built.Messages, Options: modelOptions(chat, replyModel), Tools: tools, Events: events})
    // ... save result.Text, result.Reasoning, result.Truncated, result.Activities
}
```

`Build` (`prompt_builder.go`)

```go
// Before
type HistoryMessage struct {
    Role string
    Content string
}

type BuiltPrompt struct {
    // ...
    Messages []external.Message `json:"messages"`
}

// After
type HistoryMessage struct {
    Role string
    Content string
    Images []string
}

type BuiltPrompt struct {
    // ...
    Messages []*schema.Message `json:"messages"`
}

type PromptInput struct {
    // ...
    ToolsOffered bool
}
```

`ChatMessage` and `Swipe` (`model/chat.go`)

```go
// After (added fields)
type ChatMessage struct {
    // ...
    Images Images `gorm:"column:images;type:jsonb" json:"images"`
    Tools ToolActivities `gorm:"column:tools;type:jsonb" json:"tools"`
}

type Swipe struct {
    // ...
    Tools ToolActivities `json:"tools,omitempty"`
}
```

`LLMProfileService.Active` (`llm_profile_service.go`)

```go
// Before
func (service *LLMProfileService) Active(ctx context.Context, userID int64) (*external.LLMClient, error)

// After
func (service *LLMProfileService) Active(ctx context.Context, userID int64) (chat.ReplyModel, error) {
    // ... find active profile, open key
    chatModel, err := einoopenai.NewChatModel(ctx, &einoopenai.ChatModelConfig{
        APIKey: key, Model: profile.Model, BaseURL: profile.BaseURL,
        HTTPClient: external.SafeHTTPClient(service.AllowPrivate),
    })
    return chat.ReplyModel{Model: chatModel, OpenRouter: isOpenRouter(profile.BaseURL)}, err
}
```

### New

```go
// model/chat.go
type ToolActivity struct { ID string; Name string; Query string; URL string; Status string; Sources []ToolSource; Error string }
type ToolSource struct { Title string; URL string }
type ToolActivities []ToolActivity // JSONB valuer and scanner, nil saved as [].
type Images []string // JSONB valuer and scanner, nil saved as []. Reuse check: `pq.StringArray` (used for `characters.tags`) would need a `TEXT[]` column; JSONB keeps it beside `swipes`, which already uses this valuer pattern.

// model/web_search_key.go
type WebSearchKey struct { UserID int64; KeyEnc []byte; KeyHint string; UpdatedAt time.Time } // one saved Tavily key per user.

// repository/web_search_key_repository.go
func (repository *WebSearchKeyRepository) Find(ctx context.Context, userID int64) (model.WebSearchKey, bool, error) // the user's key row, if any.
func (repository *WebSearchKeyRepository) Save(ctx context.Context, key *model.WebSearchKey) error // insert or replace.
func (repository *WebSearchKeyRepository) Delete(ctx context.Context, userID int64) error // remove the user's key.

// service/external/tavily_client.go
type TavilyClient struct { apiKey string; httpClient *http.Client }
func NewTavilyClient(apiKey string) *TavilyClient // 15 s timeout, fixed host api.tavily.com.
func (client *TavilyClient) Search(ctx context.Context, request TavilySearch) (TavilyResults, error) // POST /search.
func (client *TavilyClient) Extract(ctx context.Context, pageURL string) (TavilyPage, error) // POST /extract.

// service/websearch/web_search_service.go
type WebSearchService struct { Keys *repository.WebSearchKeyRepository; Box *secret.Box; NewClient func(apiKey string) *external.TavilyClient }
func (service *WebSearchService) Status(ctx context.Context, userID int64) (Status, error) // has key + hint.
func (service *WebSearchService) Save(ctx context.Context, userID int64, apiKey string) (Status, error) // seal and store.
func (service *WebSearchService) Remove(ctx context.Context, userID int64) error // delete the key.
func (service *WebSearchService) Test(ctx context.Context, userID int64, apiKey string) error // one basic search with the given or stored key.
func (service *WebSearchService) Tools(ctx context.Context, userID int64) (chat.Toolbox, error) // definitions + runner, empty without a key.

// service/chat/chat_service.go
type ToolSource interface { Tools(ctx context.Context, userID int64) (Toolbox, error) } // consumer-side, implemented by websearch.
type Toolbox struct { Definitions []*schema.ToolInfo; Run func(ctx context.Context, call schema.ToolCall) (ToolOutcome, error) }
type ToolOutcome struct { Content string; Activity model.ToolActivity } // text for the model, card for the user.
type SendInput struct { Content string; Images []string }
type ReplyEvents struct { OnDelta func(Delta) error; OnTool func(model.ToolActivity) error }
type Delta struct { Text string; Reasoning string }

// service/chat/reply_graph.go
const maxToolRounds = 3
type ReplyRun struct { Model ReplyModel; Messages []*schema.Message; Options []einomodel.Option; Tools Toolbox; Events ReplyEvents }
type ReplyResult struct { Text string; Reasoning string; Truncated bool; Activities model.ToolActivities }
type replyTurn struct { run ReplyRun; messages []*schema.Message; rounds int; text, reasoning strings.Builder; truncated bool; activities model.ToolActivities } // Tier: per-request.
var replyGraph struct { once sync.Once; runnable compose.Runnable[*replyTurn, *replyTurn]; err error } // Tier: per-process, compiled once on first reply.
func runReply(ctx context.Context, run ReplyRun) (ReplyResult, error) // compile-once graph, invoke with a fresh replyTurn.
func buildReplyGraph() (compose.Runnable[*replyTurn, *replyTurn], error) // START → model → branch(tools | END), tools → model.
func modelNode(ctx context.Context, turn *replyTurn) (*replyTurn, error) // stream one model call, forward deltas, append the assistant message.
func toolsNode(ctx context.Context, turn *replyTurn) (*replyTurn, error) // run each tool call, emit cards, append tool messages, rounds++.
func nextStep(ctx context.Context, turn *replyTurn) (string, error) // "tools" when calls remain and rounds < maxToolRounds, else compose.END.
func modelOptions(chat model.Chat, replyModel ReplyModel) []einomodel.Option // temperature, max tokens, top-p, extra fields.
```

### Call flow (after)

```
POST /chats/:id/messages {content, images}
└─ chat.Handler.Send → ChatService.Reply
   ├─ validate images (own uploads only) → addMessage(user, images)
   └─ generate
      ├─ LLM.Active → ReplyModel (Eino, SafeHTTPClient)
      ├─ promptInput → applyScripts → Build (pure; tools section when offered)
      ├─ toolsFor: chat.WebTools && mode != continue → WebSearchService.Tools
      └─ runReply (compose.Graph)
         START → modelNode ──nextStep──▶ toolsNode ──▶ modelNode … ──▶ END
                  │ OnDelta (text, reasoning)   │ OnTool (running → done | failed)
                  │                             └─ Toolbox.Run → TavilyClient.Search | Extract
      └─ save reply / swipe / continuation with Text, Reasoning, Truncated, Activities
SSE: reasoning, delta, tool, done, error
```

### Deleted

`external.LLMClient.Stream`, `external.Delta`, `external.StreamResult`,
`external.Params.Reasoning` handling inside `newRequest` for streaming,
`external.thinkSplitter` (moved to `chat`), `external.Message` as the
`BuiltPrompt` message type.

### UNVERIFIED

1. Command Code forwards `tools` and streams `tool_calls` on
   `/chat/completions` for `deepseek/deepseek-v4.1-flash` and
   `google/gemini-3.8-flash`. Its docs describe tools only for `/v1/responses`.
   Resolved by `backend/test/service/chat/reply_graph_live_test.go` (opt-in,
   needs `CMD_API_KEY`) and by a manual chat on production. If it fails, the plan
   adds a Responses-API path for Command Code before anything else ships.
2. Command Code and the upstream fetch an external `https` image URL from
   Neon Object Storage. Resolved by the same live test with an image; the
   fallback is a base64 data URL built from the stored object.
3. Eino `einoopenai` streaming concatenates tool-call argument chunks by
   `Index` through `schema.ConcatMessages`, and passes `reasoning_content`
   chunks (read in `libs/acl/openai@v0.1.17`: parsed, but not yet run).
   Resolved by `TestReplyGraph_ConcatsStreamedToolCalls` with a fake SSE
   server.
4. `einoopenai.WithExtraFields` merges `top_k`, `repetition_penalty`,
   `reasoning_effort` and `reasoning` into the request body per call.
   Resolved by `TestModelOptions_SendsSamplingFields` against `httptest`.
5. Tavily Extract's request and response shape (`/extract`, `urls`,
   `results[].raw_content`). Resolved by `TestTavilyClient_Extract` written from
   the docs, then one live call with the owner's key.
6. The cloud workspace cannot download `gopkg.in/yaml.v3` or `golang.org/x/*`
   (Eino's transitive dependencies) through its network allowlist. Verification
   builds there use a temporary `replace` to their GitHub mirrors in the
   verify copy only; the committed `go.mod` stays standard and Vercel builds it
   normally.

## UI/UX Changes (Lo-Fi)

Composer at 390 px, with one picked image (not uploaded yet) and Web on:

```
┌────────────────────────────────────┐
│ [▣ ring.jpg ×]                      │
│ Reply to Ava...                     │
│ [As Raka] [💡 Think] [🌐 Web]  [📎] (↑)│
└────────────────────────────────────┘
```

Reply with tools:

```
Ava
 💡 Thought process                       ▾
 *menoleh dari laptopnya* Bentar aku cek dulu…
 ┌──────────────────────────────────────┐
 │ 🔍 Searched "BBCA saham Desember 2026" │
 │    3 sources                        ▾ │
 │    · Harga Saham BBCA — idx.co.id     │
 │    · BBCA turun … — kontan.co.id      │
 └──────────────────────────────────────┘
 ┌──────────────────────────────────────┐
 │ 📄 Read idx.co.id              ✓      │
 └──────────────────────────────────────┘
 Nih, sebulan terakhir BBCA …
 ↻  ⧉   ‹ 1/1 ›
```

A running card shows a spinner and "Ava is searching…"; a failed one shows
"Search failed: <reason>" in the error tone.

Settings → **Tools** tab:

```
Web search
Give characters live web search through Tavily. Your key stays on the server.
API key  [tvly-••••••••a91c        ]
[Test]  [Remove]              [Save]
```

The Web pill without a key is disabled, and its hint links to Settings →
Tools.

## Flowchart

```mermaid
flowchart TD
    A[User sends text + images] --> B[Save user message]
    B --> C[Load profile model, prompt, lore, scripts]
    C --> D{Web on, key saved, not Continue?}
    D -- yes --> E[Offer web_search + read_page]
    D -- no --> F[No tools]
    E --> G[Build prompt]
    F --> G
    G --> H[model node: stream text and reasoning]
    H --> I{Tool calls and rounds < 3?}
    I -- yes --> J[tools node: Tavily, send tool cards]
    J --> H
    I -- no --> K[Save reply, cards, swipe]
    K --> L[SSE done]
```

## Verification Plan

- `go build ./... && go vet ./... && go test ./...` (verify copy with the
  temporary `replace`, see UNVERIFIED 6), `TEST_DATABASE_URL` set for live
  repository tests.
- New tests:
  - `TestReplyGraph_StopsWithoutToolCalls`, `TestReplyGraph_RunsToolsThenAnswers`, `TestReplyGraph_OffersNoToolsOnLastRound`, `TestReplyGraph_ToolFailureDoesNotFailReply`, `TestReplyGraph_ConcatsStreamedToolCalls`, `TestReplyGraph_SplitsThinkTags`, `TestReplyGraph_MarksTruncated`.
  - `TestBuild_AddsToolsSection`, `TestBuild_SendsOnlyRecentImages`, `TestBuild_CountsImageTokens`.
  - `TestTavilyClient_Search`, `TestTavilyClient_Extract`, `TestTavilyClient_ReportsQuotaError`.
  - `TestWebSearchService_NeverReturnsKey`, `TestWebSearchService_NoKeyMeansNoTools`.
  - `TestModelOptions_SendsSamplingFields`.
  - `TestChatService_RejectsForeignImageURL`.
  - `TestToolActivities_RoundTripThroughTheDatabase`.
- Live, opt-in (`reply_graph_live_test.go`, `tavily_client_live_test.go`): one Command Code call per model with a tool
  and with an image (UNVERIFIED 1 and 2), and one Tavily search and extract.
- Migration 008 on a Neon test branch first, then on `main` with the owner's
  approval.
- Frontend: `tsc`, `eslint`, `prettier --check`, `next build`; Playwright at
  390 px and 1280 px against the fake LLM extended with `tool_calls` and an
  image request check: attach and remove images with no `/uploads` request until Send, a failed upload that sends nothing and keeps the draft, Web pill on/off, a reply with
  two tool rounds, the cards after reload and after a swipe, Settings → Tools
  save/test/remove.
- Grep gates: no `LLMClient.Stream`, no `external.Delta`; no `<a href`; no
  `lLMProfile`.
- `code-review` skill checklist before reporting done.

## Drag, drop and paste (1.8)

**Definition of Done**

- Dragging files over the chat page shows an overlay, "Drop photos to attach".
  Dropping anywhere in the window attaches them as previews in the composer
  and focuses it, so Enter or Send sends them. Nothing is uploaded before Send.
- Pasting an image into the composer attaches it. Pasted text is unaffected.
- Same rules as the paperclip: PNG, JPG, WebP or GIF, up to 4. Anything else
  is skipped with a message; a dropped file never makes the browser leave the chat.
- Dragging text or a link does nothing. While photos are uploading, drops are ignored.
- Photos can be attached while a reply is streaming; Send waits as before.

**Impacted Files**

- [NEW] `frontend/components/chat/ImageDropZone.tsx`: window drag listeners and the overlay.
  - Reuse check: `ImageField` uploads one image at once for a form field; chat
    photos stay local until Send, so it cannot serve.
- [MODIFY] `frontend/app/chats/[id]/ChatRoom.tsx`: render it, paste handler, type check in `pick`.

**Code Shape**

```tsx
interface ImageDropZoneProps { disabled: boolean; onFiles: (files: FileList) => void }
const ImageDropZone = (props: ImageDropZoneProps) => …   // overlay only while files are dragged
```

**Call flow:** drop / paste / paperclip → `pick(files)` → previews → Send → upload → message.

**Verification:** Playwright with real `DataTransfer` files at 1440 and 390 px:
overlay, drop outside the column, five files, a PDF, dragged text, paste, no
`/uploads` request before Send, and the image in the sent message.

**Results (1.9):** every case above passed at 1440 and 390 px with synthetic
drag and paste events; two photos were uploaded only after Send and saved on
the message; no page errors. `tsc`, `eslint`, `prettier`, `next build` pass.
