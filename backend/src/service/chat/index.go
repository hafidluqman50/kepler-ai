package chat

import (
    "github.com/hafidluqman50/keplerai-backend/src/repository"
)

type Dependencies struct {
    Repos *repository.Registry
    Transactions *repository.Transactions
    LLM LLMSource
    Web WebSource
    Prompts PromptSource
    Media MediaSource
}

type Services struct {
    Chats *ChatService
    Settings *ChatSettingsService
    Messages *ChatMessageService
    Replies *ChatReplyService
    Memory *ChatMemoryService
    Nudges *ChatNudgeService
    Turns *ChatTurnService
    Forks *ChatForkService
    Scenes *ChatSceneService
}

func NewServices(dependencies Dependencies) *Services {
    repos, transactions := dependencies.Repos, dependencies.Transactions
    storage := &ChatStorageService{Chats: repos.Chat, Transactions: transactions}
    prompt := &ChatPromptService{Chats: repos.Chat, Characters: repos.Character, Personas: repos.Persona, Scripts: repos.Script, Prompts: dependencies.Prompts}
    memory := &ChatMemoryService{Chats: repos.Chat, Characters: repos.Character, Personas: repos.Persona, Storage: storage, Prompt: prompt, LLM: dependencies.LLM, Transactions: transactions}
    images := &ChatImageService{Chats: repos.Chat, Media: dependencies.Media}
    chats := &ChatService{Chats: repos.Chat, Characters: repos.Character, Personas: repos.Persona, Storage: storage, Memory: memory, Images: images, Transactions: transactions}
    turns := &ChatTurnService{Detail: chats, Chats: repos.Chat, Storage: storage, Transactions: transactions}
    scenes := &ChatSceneService{Chats: repos.Chat, Characters: repos.Character, Storage: storage, Memory: memory, LLM: dependencies.LLM, Transactions: transactions}
    return &Services{
        Chats: chats,
        Settings: &ChatSettingsService{Chats: repos.Chat, Personas: repos.Persona, Storage: storage},
        Messages: &ChatMessageService{Chats: chats, Messages: repos.Chat, Storage: storage, Images: images, Transactions: transactions},
        Replies: &ChatReplyService{Chats: repos.Chat, Storage: storage, Turns: turns, Prompt: prompt, LLM: dependencies.LLM, Web: dependencies.Web, Media: dependencies.Media, Scenes: scenes},
        Memory: memory,
        Nudges: &ChatNudgeService{Chats: repos.Chat, Storage: storage, Prompt: prompt, LLM: dependencies.LLM, Transactions: transactions},
        Turns: turns,
        Forks: &ChatForkService{Storage: storage, Transactions: transactions},
        Scenes: scenes,
    }
}
