# Backend Service Structure

| | |
|---|---|
| **Version** | 2.2 |
| **Status** | Done 2026-12-22 |
| **Date Created** | 2026-12-22 |
| **Last Updated** | 2026-12-22 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-22 | Initial plan: what `external` means, an `agent` package, one service per chat workflow |
| 1.1 | 2026-12-22 | Self-review. Definition of Done: the dependency rules are a test, not only prose. Feature Description: ownership and message writes move to `ChatStorage`, otherwise chat, memory and message services import each other in a circle. Code Shape: the duplicate HTTP chat client is deleted, the connection test uses the same model path as a reply |
| 1.2 | 2026-12-22 | Owner asked to watch the file names. Definition of Done: naming rule added. Feature Description and Impacted Files: files are `<domain>_<role>.go` as in the `naming` skill, and the type matches the file |
| 1.3 | 2026-12-22 | Header: done. Definition of Done: one intended behaviour change, summary errors now show the provider's message. Feature Description: `chat_provider_error.go` added. Verification Plan: results; the browser flow is replaced by comparing every API answer, because the frontend did not change |
| 2.0 | 2026-12-22 | Owner's review: `safe_http_client.go` is not an external system, and the names in `service/` still mix styles. Definition of Done and Feature Description: a service folder holds services only, every file is `_service.go`, `index.go` or `instructions.go`, as in PulsarFi; the guarded HTTP client moves to `config/`, the error type to `app/core/`. Verification Plan: the same old/new comparison is repeated |
| 2.1 | 2026-12-22 | Owner asked to check the other layers. Problem Statement 6 to 8, Definition of Done and Feature Description: `http/request/` added, the chat handler split by endpoint group, one table per model file. `response/`, `middleware/`, `routes/` and `repository/` were checked and stay |
| 2.2 | 2026-12-22 | Verification Plan: results of the second round |

## Problem Statement

1. `external/` has no fixed meaning. It holds HTTP clients, but the
   OpenAI-compatible model is built in `service/llmprofile`, provider options
   and provider error types are handled in `service/chat/reply_graph.go`, and
   the chat HTTP handler imports `external` to read its errors.
2. There are two clients for the same provider: Eino's for replies, and a
   hand-written one that only the "Test connection" button uses. A connection
   test can pass on a path that replies never take.
3. Dependencies point backwards. `service/llmprofile` and `service/websearch`
   import `service/chat` for its types, although chat is the one using them.
4. `service/chat` is one struct, `ChatService`, with every workflow on it:
   lifecycle, settings, messages, replies, memory, messages after a silence.
   `chat_service.go` has 818 lines and also contains prompt loading.
5. `character`, `script` and `llmprofile` mix entry points and validation in
   one file. The owner's `service-repository-infra` skill asks for one service
   per workflow and files split by stage; the code did not follow it.
6. `http/` has no request layer: body types sit in handlers, and parsing an id
   is copied five times.
7. Some services take their input with JSON tags and handlers bind the body
   straight into it, so the service knows the transport.
8. `http/handlers/chat/handler.go` holds every chat endpoint (387 lines), and
   `model/chat.go` holds three tables.

## Definition of Done

- **`service/external/` means: one file per system outside Kepler.** Today:
  the LLM provider, Tavily, object storage. It knows URLs, wire formats, vendor
  SDKs and vendor errors. It knows nothing about users, chats, characters or
  the database, and imports no other service.
- Vendor SDK packages (`eino-ext/.../openai`, `go-openai`) are imported in
  `service/external` only.
- **`service/agent/`** is the character agent: prompt, lore, the reply graph,
  its web tools and the memory writer. No database, no HTTP.
- **`service/chat/`** has one service per workflow, each in its own file.
- `llmprofile` and `websearch` do not import `chat`. Handlers do not import
  `external`.
- **`service/` holds services only.** Every file there is `<name>_service.go`,
  `index.go` (wiring) or `instructions.go` (text for the model), as in
  PulsarFi. A workflow that needs more than one file adds its stage before the
  suffix (`chat_memory_compaction_service.go`). An exported `…Service` type
  lives in the file with its name.
- What is not a service lives outside: `config/http_client.go` (the HTTP client
  that refuses private addresses, next to the database connection) and
  `app/core/app_error.go`.
- **`http/request/<area>/<name>_request.go`** owns what a body looks like:
  `New<Name>Request` binds it, `Input()` turns it into the service's input.
  `request/base_request.go` parses path ids. Services have no JSON tags on
  inputs; results keep theirs.
- Handlers with many endpoints are split by group, with the injected services in
  `dependencies.go`, as in PulsarFi.
- Error texts for a malformed body name the new request type
  (`StartRequest` instead of `startRequest`); status codes do not change.
- These rules are checked by a test that reads the imports.
- One intended change: when the provider fails during a memory summary, the
  API answers 502 with the provider's message instead of 500 "unexpected error".
  The SDK uses another error type on that path, and the old code missed it.
- No route, JSON field, prompt text, SQL or setting changes. All existing tests
  pass with only package names and constructors changed.

## Feature Description

```
config/
├── database.go, env.go
└── http_client.go               NewSafeHTTPClient, refuses private and metadata addresses
app/core/app_error.go            the one error type
http/
├── routes/router.go
├── middleware/                  auth, cors, logger
├── request/                     base_request.go and <area>/<name>_request.go
├── response/response.go
└── handlers/<area>/             chat: chats.go, messages.go, replies.go, memory.go, dependencies.go
model/                           one table per file
service/
├── index.go                     wires everything
├── external/                    systems outside Kepler
│   ├── llm_service.go           OpenAI-compatible provider
│   ├── tavily_service.go        web search and page text
│   └── storage_service.go       S3-compatible bucket
├── agent/                       the character agent
│   ├── instructions.go          every fixed text the model reads
│   ├── prompt_service.go        Build, the only place that lays out a prompt
│   ├── lore_service.go          which lore is active
│   ├── reply_service.go         the Eino graph
│   ├── stream_service.go        separates thinking from text in a stream
│   ├── tools_service.go         web_search and read_page
│   ├── memory_service.go        writes chapters and the story
│   └── token_service.go         estimates and usage of one call
├── chat/                        chat workflows
│   ├── index.go
│   ├── chat_service.go                    start, list, open
│   ├── chat_settings_service.go           per-chat settings
│   ├── chat_message_service.go            edit, choose version, delete
│   ├── chat_image_service.go              which images a message may carry
│   ├── chat_reply_service.go              reply, regenerate, continue, preview
│   ├── chat_prompt_service.go             loads what a prompt needs, runs scripts
│   ├── chat_provider_service.go           chat settings and errors, to and from the provider
│   ├── chat_nudge_service.go              the character texts first
│   ├── chat_memory_service.go             view and save memory, what chapters cover
│   ├── chat_memory_compaction_service.go  summarize and merge
│   ├── chat_usage_service.go              tokens a chat has spent
│   └── chat_storage_service.go            ownership check, message writes with their touch
├── llmprofile/                  llm_profile_service.go, llm_profile_connection_service.go, llm_profile_validation_service.go
├── character/                   character_service.go, character_search_service.go, character_validation_service.go
├── script/                      script_service.go, script_validation_service.go
└── auth, persona, prompt, upload, websearch: one <name>_service.go each
```

Allowed directions: handler → chat, llmprofile, … → agent → external.
Never the other way.

## Impacted Files

- [NEW] every file listed above that does not exist today. Reuse check: all of
  it is existing code moved by responsibility; the only new code is
  `chat/index.go` (constructor) and the import test.
- [MODIFY] `service/index.go`, `app/bootstrap.go`, `http/handlers/chat`,
  `http/handlers/cron`, `http/handlers/llmprofile`.
- [DELETE] `external/llm_client.go`, `external/tavily_client.go`,
  `external/object_storage.go`, `chat/memory_compactor.go`, `chat/nudge.go`,
  `chat/message_delete.go`, `external/safe_http.go`, and the files moved to `agent/`.
- [MOVE] tests follow their package to `backend/test/service/agent/`.
- [NEW] `backend/test/service/dependencies_test.go`.
- [MODIFY] `AGENTS.md` §4, §7.1 and §9.
- No migration.

## Code Shape

### Before / After

```go
// Before: one struct for every workflow
type ChatService struct { Chats; Characters; Personas; Scripts; LLM; Prompts; Tools; Media; Transactions }

// After
type Services struct {
    Chats *ChatService
    Settings *ChatSettingsService
    Messages *ChatMessageService
    Replies *ChatReplyService
    Memory *ChatMemoryService
    Nudges *ChatNudgeService
}
func NewServices(dependencies Dependencies) *Services
```

```go
// Before: llmprofile builds the vendor model and returns a chat type
func (service *LLMProfileService) Active(ctx, userID) (chat.ReplyModel, error)
// After: llmprofile finds the profile, external builds the model
func (service *LLMProfileService) Active(ctx, userID) (external.ReplyModel, error)
```

```go
// Before: websearch owns the key and the agent's tools
func (service *WebSearchService) Tools(ctx, userID) (chat.Toolbox, error)
// After
func (service *WebSearchService) Client(ctx, userID) (*external.TavilyService, bool, error)
func agent.WebToolbox(client WebClient) Toolbox
```

### New

```go
type LLMService struct { AllowPrivate bool } // external: the provider of a user's profile.
func (service *LLMService) ReplyModel(ctx, connection LLMConnection) (ReplyModel, error)
func (service *LLMService) ListModels(ctx, connection LLMConnection) ([]string, error)
func (replyModel ReplyModel) Options(params ReplyParams) []model.Option // vendor fields per provider.
func ProviderError(err error) error // vendor errors to UpstreamError.

type ChatStorageService struct { Chats; Transactions } // Owned, AddMessage, UpdateMessage.
type ChatPromptService struct { … }                 // Load(ctx, chat) (agent.PromptInput, error).
```

### Call flow (after)

```
handler → ChatReplyService.Reply → ChatPromptService.Load → agent.Build
        → LLMProfileService.Active → external.LLMService.ReplyModel
        → agent.RunReply → ChatStorageService.AddMessage
```

### Deleted

`external.LLMClient`, `external.Message`, `external.Params`,
`LLMClient.Complete`, `llmprofilesvc.ProviderError`, `chat.LLMSource` users in
other packages, `WebSearchService.Tools`.

## UI/UX Changes (Lo-Fi)

None.

## Flowchart

```mermaid
flowchart LR
    H[http handlers] --> C[service/chat]
    H --> P[service/llmprofile, websearch, …]
    C --> A[service/agent]
    A --> X[service/external]
    P --> X
    X --> O[(LLM provider, Tavily, bucket)]
    C --> R[repository]
    P --> R
```

## Verification Plan

- All Go tests, live ones included, against the local database.
- `dependencies_test.go`: fails when `external` imports a service, when a
  vendor SDK is imported outside `external`, when a service other than
  `service/index.go` imports `chat`, when a handler imports `external`, or when
  a file in `service/` breaks the naming rule.
- The request sent to the provider is byte-identical before and after for one
  fixed chat (local fake provider), for a reply and for a silence message.
- Old and new binaries run on the same database copy; every API answer below is
  compared.

Results, 2026-12-22: all Go tests pass, live ones included. Five provider
requests (reply, regenerate, continue, summary, silence message) are
byte-identical. Eleven API answers (settings, reply, regenerate, continue,
preview, summary, silence run, connection test, wrong key, model list, chat)
are identical apart from timestamps. `chat_service.go` went from 818 to 168
lines; the largest file in `service/chat/` is 430.

Second round, 2026-12-22 (service names, request layer, models): all Go tests
pass; the five provider requests are byte-identical again; 104 API calls over
every route group, malformed bodies included, give the same status and body,
except the Go type name inside six 400 messages.
