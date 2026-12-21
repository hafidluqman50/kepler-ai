package service

import (
    "github.com/hafidluqman50/keplerai-backend/src/auth"
    "github.com/hafidluqman50/keplerai-backend/src/repository"
    "github.com/hafidluqman50/keplerai-backend/src/secret"
    authsvc "github.com/hafidluqman50/keplerai-backend/src/service/auth"
    charactersvc "github.com/hafidluqman50/keplerai-backend/src/service/character"
    "github.com/hafidluqman50/keplerai-backend/src/service/chat"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    llmprofilesvc "github.com/hafidluqman50/keplerai-backend/src/service/llmprofile"
    personasvc "github.com/hafidluqman50/keplerai-backend/src/service/persona"
    promptsvc "github.com/hafidluqman50/keplerai-backend/src/service/prompt"
    scriptsvc "github.com/hafidluqman50/keplerai-backend/src/service/script"
    uploadsvc "github.com/hafidluqman50/keplerai-backend/src/service/upload"
    websearchsvc "github.com/hafidluqman50/keplerai-backend/src/service/websearch"
    "net/http"
    "time"
)

type Registry struct {
    Repos *repository.Registry
    Auth *authsvc.AuthService
    Character *charactersvc.CharacterService
    Persona *personasvc.PersonaService
    Prompt *promptsvc.PromptService
    Chat *chat.ChatService
    LLM *llmprofilesvc.LLMProfileService
    Script *scriptsvc.ScriptService
    Upload *uploadsvc.UploadService
    WebSearch *websearchsvc.WebSearchService
}

type Config struct {
    Repos *repository.Registry
    JwtConfig auth.Config
    SecretBox *secret.Box
    AllowPrivateLLM bool
    Storage *external.ObjectStorage
    TavilyBaseURL string
}

func NewRegistry(config Config) *Registry {
    registry := config.Repos
    transactions := &repository.Transactions{DB: registry.DB}
    upload := &uploadsvc.UploadService{}
    if config.Storage != nil {
        upload.Store = config.Storage
    }

    prompts := &promptsvc.PromptService{Prompts: registry.Prompt, Transactions: transactions}
    newTavilyClient := external.NewTavilyClient
    if config.TavilyBaseURL != "" {
        newTavilyClient = func(apiKey string) *external.TavilyClient {
            return external.NewTavilyClientWith(apiKey, config.TavilyBaseURL, &http.Client{Timeout: 15 * time.Second})
        }
    }

    webSearch := &websearchsvc.WebSearchService{Keys: registry.WebSearchKey, Box: config.SecretBox, NewClient: newTavilyClient}
    chatService := &chat.ChatService{
        Chats: registry.Chat, Characters: registry.Character, Personas: registry.Persona, Scripts: registry.Script,
        Prompts: prompts, Tools: webSearch, Transactions: transactions,
    }

    if config.Storage != nil {
        chatService.Media = config.Storage
    }

    llm := &llmprofilesvc.LLMProfileService{Profiles: registry.LLM, Transactions: transactions, Box: config.SecretBox, AllowPrivate: config.AllowPrivateLLM}
    chatService.LLM = llm
    return &Registry{
        Repos: registry,
        Auth: &authsvc.AuthService{Users: registry.User, Personas: registry.Persona, Transactions: transactions, JwtConfig: config.JwtConfig},
        Character: &charactersvc.CharacterService{Characters: registry.Character, Scripts: registry.Script, Transactions: transactions},
        Persona: &personasvc.PersonaService{Personas: registry.Persona, Transactions: transactions},
        Chat: chatService,
        Prompt: prompts,
        LLM: llm,
        Script: &scriptsvc.ScriptService{Scripts: registry.Script, Transactions: transactions},
        Upload: upload,
        WebSearch: webSearch,
    }
}
