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
}

type Config struct {
    Repos *repository.Registry
    JwtConfig auth.Config
    SecretBox *secret.Box
    AllowPrivateLLM bool
    Storage *external.ObjectStorage
}

func NewRegistry(config Config) *Registry {
    registry := config.Repos
    transactions := &repository.Transactions{DB: registry.DB}
    upload := &uploadsvc.UploadService{}
    if config.Storage != nil {
        upload.Store = config.Storage
    }

    prompts := &promptsvc.PromptService{Prompts: registry.Prompt, Transactions: transactions}
    llm := &llmprofilesvc.LLMProfileService{Profiles: registry.LLM, Transactions: transactions, Box: config.SecretBox, AllowPrivate: config.AllowPrivateLLM}
    return &Registry{
        Repos: registry,
        Auth: &authsvc.AuthService{Users: registry.User, Personas: registry.Persona, Transactions: transactions, JwtConfig: config.JwtConfig},
        Character: &charactersvc.CharacterService{Characters: registry.Character, Scripts: registry.Script, Transactions: transactions},
        Persona: &personasvc.PersonaService{Personas: registry.Persona, Transactions: transactions},
        Chat: &chat.ChatService{
            Chats: registry.Chat, Characters: registry.Character, Personas: registry.Persona, Scripts: registry.Script,
            LLM: llm, Prompts: prompts, Transactions: transactions,
        },
        Prompt: prompts,
        LLM: llm,
        Script: &scriptsvc.ScriptService{Scripts: registry.Script, Transactions: transactions},
        Upload: upload,
    }
}
