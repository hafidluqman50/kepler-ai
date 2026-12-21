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
	Repos     *repository.Registry
	Auth      *authsvc.AuthService
	Character *charactersvc.CharacterService
	Persona   *personasvc.PersonaService
	Prompt    *promptsvc.PromptService
	Chat      *chat.ChatService
	LLM       *llmprofilesvc.LLMProfileService
	Script    *scriptsvc.ScriptService
	Upload    *uploadsvc.UploadService
}

type Config struct {
	Repos     *repository.Registry
	JwtConfig auth.Config
	SecretBox *secret.Box
	// AllowPrivateLLM lets users point base URLs at localhost/LAN (development).
	AllowPrivateLLM bool
	// Storage is nil when STORAGE_* is not set; uploads then answer 503.
	Storage *external.ObjectStorage
}

func NewRegistry(cfg Config) *Registry {
	r := cfg.Repos
	upload := &uploadsvc.UploadService{}
	if cfg.Storage != nil { // keep the interface nil when storage is off
		upload.Store = cfg.Storage
	}
	prompts := &promptsvc.PromptService{Prompts: r.Prompt}
	llm := &llmprofilesvc.LLMProfileService{Profiles: r.LLM, Box: cfg.SecretBox, AllowPrivate: cfg.AllowPrivateLLM}
	return &Registry{
		Repos:     r,
		Auth:      &authsvc.AuthService{Users: r.User, Personas: r.Persona, JwtConfig: cfg.JwtConfig},
		Character: &charactersvc.CharacterService{Characters: r.Character, Scripts: r.Script},
		Persona:   &personasvc.PersonaService{Personas: r.Persona},
		Chat: &chat.ChatService{
			Chats: r.Chat, Characters: r.Character, Personas: r.Persona, Scripts: r.Script,
			LLM: llm, Prompts: prompts,
		},
		Prompt: prompts,
		LLM:    llm,
		Script: &scriptsvc.ScriptService{Scripts: r.Script},
		Upload: upload,
	}
}
