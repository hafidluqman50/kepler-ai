# Backend Service Structure

| | |
|---|---|
| **Version** | 1.3 |
| **Status** | Done 2026-12-22 |
| **Date Created** | 2026-12-22 |
| **Last Updated** | 2026-12-22 |

| Version | Date | Change |
|---|---|---|
| 1.0 | 2026-12-22 | Initial plan: what `external` means, an `agent` package, one service per chat workflow |
| 1.1 | 2026-12-22 | Self-review. Definition of Done: the dependency rules are a test, not only prose. Feature Description: ownership and message writes move to `ChatStorage`, otherwise chat, memory and message services import each other in a circle. Code Shape: the duplicate HTTP chat client is deleted, the connection test uses the same model path as a reply |
| 1.2 | 2026-12-22 | Owner asked to watch the file names. Definition of Done: naming rule added. Feature Description and Impacted Files: files are `<domain>_<role>.go` as in the `naming` skill, and the type matches the file |
| 1.3 | 2026-12-22 | Header: done. Definition of Done: one intended behaviour change, summary errors now show the provider's message. Feature Description: `chat_provider_error.go` added. Verification Plan: results; the browser flow is replaced by comparing every API answer, because the frontend did not change |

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
- **File names are `<domain>_<role>.go`**, lower snake case. `_service.go` holds
  exactly one exported `…Service` type with the same name as the file. Other
  files name their stage (`_validation`, `_storage`, `_loader`). `index.go`
  only wires. Files in `agent/` and `external/` are named after what they are
  (`prompt_builder.go`, `tavily_service.go`), as in PulsarFi.
- These rules are checked by a test that reads the imports.
- One intended change: when the provider fails during a memory summary, the
  API answers 502 with the provider's message instead of 500 "unexpected error".
  The SDK uses another error type on that path, and the old code missed it.
- No route, JSON field, prompt text, SQL or setting changes. All existing tests
  pass with only package names and constructors changed.

## Feature Description

```
service/
├── index.go                     wires everything, the only place that knows all of it
├── external/                    systems outside Kepler
│   ├── llm_service.go           OpenAI-compatible provider: model, options, model list, errors
│   ├── tavily_service.go        web search and page text
│   ├── storage_service.go       S3-compatible bucket
│   └── safe_http_client.go      the client for user-supplied URLs
├── agent/                       the character agent
│   ├── prompt_builder.go        Build, the only place that lays out a prompt
│   ├── lore_activation.go
│   ├── reply_graph.go           the Eino graph
│   ├── think_splitter.go
│   ├── token_usage.go
│   ├── web_tools.go             web_search and read_page as agent tools
│   └── memory_writer.go         chapter and story prompts, parsing
├── chat/                        chat workflows
│   ├── index.go                 builds the services below from one Dependencies
│   ├── chat_service.go          ChatService: start, list, open
│   ├── chat_settings_service.go ChatSettingsService: per-chat settings
│   ├── chat_message_service.go  ChatMessageService: edit, choose version, delete
│   ├── chat_reply_service.go    ChatReplyService: reply, regenerate, continue, preview
│   ├── chat_nudge_service.go    ChatNudgeService: the character texts first
│   ├── chat_memory_service.go   ChatMemoryService: view, save, compact
│   ├── chat_prompt_loader.go    ChatPromptLoader: loads what the prompt needs, runs scripts
│   ├── chat_storage.go          ChatStorage: ownership check, message writes with their touch
│   ├── chat_memory_coverage.go  which messages chapters cover
│   ├── chat_reply_params.go     chat settings to provider parameters
│   ├── chat_greeting.go         greetings as versions of the first message
│   ├── chat_provider_error.go   provider errors as API errors
│   └── chat_message_images.go   which image URLs a message may carry
├── llmprofile/                  llm_profile_service.go, llm_profile_connection_service.go, llm_profile_validation.go
├── websearch/                   web_search_service.go: the user's key only
├── character/                   character_service.go, character_validation.go, character_search.go
├── script/                      script_service.go, script_validation.go
└── auth, persona, prompt, upload, apperr   unchanged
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

type ChatStorage struct { Chats; Transactions } // Owned, AddMessage, UpdateMessage.
type ChatPromptLoader struct { … }                 // Load(ctx, chat) (agent.PromptInput, error).
```

### Call flow (after)

```
handler → ChatReplyService.Reply → ChatPromptLoader.Load → agent.Build
        → LLMProfileService.Active → external.LLMService.ReplyModel
        → agent.RunReply → ChatStorage.AddMessage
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
  a `_service.go` file does not hold the matching type.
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
