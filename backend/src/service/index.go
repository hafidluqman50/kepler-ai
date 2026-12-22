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
    Chat *chat.Services
    LLM *llmprofilesvc.LLMProfileService
    LLMConnection *llmprofilesvc.LLMProfileConnectionService
    Script *scriptsvc.ScriptService
    Upload *uploadsvc.UploadService
    WebSearch *websearchsvc.WebSearchService
}

type Config struct {
    Repos *repository.Registry
    JwtConfig auth.Config
    SecretBox *secret.Box
    AllowPrivateLLM bool
    Storage *external.StorageService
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
    newTavilyService := external.NewTavilyService
    if config.TavilyBaseURL != "" {
        newTavilyService = func(apiKey string) *external.TavilyService {
            return external.NewTavilyServiceWith(apiKey, config.TavilyBaseURL, &http.Client{Timeout: 15 * time.Second})
        }
    }

    webSearch := &websearchsvc.WebSearchService{Keys: registry.WebSearchKey, Box: config.SecretBox, NewClient: newTavilyService}
    provider := &external.LLMService{AllowPrivate: config.AllowPrivateLLM}
    llm := &llmprofilesvc.LLMProfileService{Profiles: registry.LLM, Transactions: transactions, Box: config.SecretBox, LLM: provider}
    dependencies := chat.Dependencies{Repos: registry, Transactions: transactions, LLM: llm, Web: webSearch, Prompts: prompts}
    if config.Storage != nil {
        dependencies.Media = config.Storage
    }

    return &Registry{
        Repos: registry,
        Auth: &authsvc.AuthService{Users: registry.User, Personas: registry.Persona, Transactions: transactions, JwtConfig: config.JwtConfig},
        Character: &charactersvc.CharacterService{Characters: registry.Character, Scripts: registry.Script, Transactions: transactions},
        Persona: &personasvc.PersonaService{Personas: registry.Persona, Transactions: transactions},
        Chat: chat.NewServices(dependencies),
        Prompt: prompts,
        LLM: llm,
        LLMConnection: &llmprofilesvc.LLMProfileConnectionService{Profiles: registry.LLM, Box: config.SecretBox, LLM: provider},
        Script: &scriptsvc.ScriptService{Scripts: registry.Script, Transactions: transactions},
        Upload: upload,
        WebSearch: webSearch,
    }
}
