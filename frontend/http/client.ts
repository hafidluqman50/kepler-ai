import type {
    Character,
    TagCount,
    CharacterInput,
    Chat,
    ChatSummary,
    CharacterChats,
    ChatDetail,
    ChatMessage,
    ChatTotals,
    MemoryInput,
    MemoryState,
    LLMBalance,
    LLMProbe,
    Script,
    ScriptInput,
    ScriptKind,
    ScriptRunInput,
    ScriptRunOutput,
    LLMProfile,
    LLMProfileInput,
    Persona,
    PromptPreview,
    Prompt,
    PromptInput,
    Session,
    StoppedTurn,
    ToolActivity,
    User,
    WebSearchStatus,
} from './types';

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';
const TOKEN_KEY = 'kepler.token';

export class ApiError extends Error {
    constructor(
        public status: number,
        message: string,
    ) {
        super(message);
    }
}

const token = {
    get(): string | null {
        try {
            return typeof window === 'undefined' ? null : window.localStorage.getItem(TOKEN_KEY);
        } catch {
            return null;
        }
    },
    set(value: string | null) {
        try {
            if (value) window.localStorage.setItem(TOKEN_KEY, value);
            else window.localStorage.removeItem(TOKEN_KEY);
        } catch {}
        if (typeof window !== 'undefined') window.dispatchEvent(new Event(AUTH_EVENT));
    },
};

const AUTH_EVENT = 'kepler:auth';

const headers = (json = true): HeadersInit => {
    const requestHeaders: Record<string, string> = {};
    if (json) requestHeaders['Content-Type'] = 'application/json';
    const text = token.get();
    if (text) requestHeaders.Authorization = `Bearer ${text}`;
    return requestHeaders;
};

const request = async <T>(method: string, path: string, body?: unknown): Promise<T> => {
    const response = await fetch(`${API_URL}/api/v1${path}`, {
        method,
        headers: headers(body !== undefined),
        body: body === undefined ? undefined : JSON.stringify(body),
    });

    const payload = await response.json().catch(() => ({ message: response.statusText, data: null }));
    if (response.status === 401 && !path.startsWith('/auth/') && token.get()) token.set(null);
    if (!response.ok) throw new ApiError(response.status, payload.message ?? 'request failed');
    return payload.data as T;
};

export type UploadResult = { url: string; key: string; width: number; height: number; bytes: number };

const upload = async (file: Blob, kind: string): Promise<UploadResult> => {
    const form = new FormData();
    form.append('file', file, 'image');
    form.append('kind', kind);
    const response = await fetch(`${API_URL}/api/v1/uploads`, { method: 'POST', headers: headers(false), body: form });
    const payload = await response.json().catch(() => ({ message: response.statusText, data: null }));
    if (!response.ok) throw new ApiError(response.status, payload.message ?? 'upload failed');
    return payload.data as UploadResult;
};

const query = (params: Record<string, string | number | undefined>) => {
    const queryString = new URLSearchParams(
        Object.entries(params)
            .filter(([, value]) => value !== undefined && value !== '' && value !== 0)
            .map(([key, value]) => [key, String(value)]),
    ).toString();
    return queryString ? `?${queryString}` : '';
};

export type StreamHandlers = {
    onDelta: (text: string) => void;
    onReasoning?: (text: string) => void;
    onTool?: (activity: ToolActivity) => void;
    onWritten?: () => void;
    onDone?: (message: ChatMessage, memoryDue: boolean, totals: ChatTotals | null) => void;
    onError?: (message: string, code: string) => void;
};

const stream = async (path: string, body: unknown, handlers: StreamHandlers, signal?: AbortSignal) => {
    const response = await fetch(`${API_URL}/api/v1${path}`, {
        method: 'POST',
        headers: headers(true),
        body: JSON.stringify(body ?? {}),
        signal,
    });

    if (!response.ok || !response.body) {
        const payload = await response.json().catch(() => ({ message: response.statusText }));
        handlers.onError?.(payload.message ?? 'request failed', '');
        return;
    }

    const reader = response.body.getReader();
    const decoder = new TextDecoder();
    let buffer = '';
    for (;;) {
        const { value, done } = await reader.read();
        if (done) break;
        buffer += decoder.decode(value, { stream: true });
        let cut: number;
        while ((cut = buffer.indexOf('\n\n')) !== -1) {
            const frame = buffer.slice(0, cut);
            buffer = buffer.slice(cut + 2);
            let event = 'message';
            let payload = '';
            for (const line of frame.split('\n')) {
                if (line.startsWith('event:')) event = line.slice(6).trim();
                else if (line.startsWith('data:')) payload += line.slice(5).trim();
            }

            if (!payload) continue;
            const parsed = JSON.parse(payload);
            if (event === 'delta') handlers.onDelta(parsed.text);
            else if (event === 'reasoning') handlers.onReasoning?.(parsed.text);
            else if (event === 'tool') handlers.onTool?.(parsed);
            else if (event === 'written') handlers.onWritten?.();
            else if (event === 'done') handlers.onDone?.(parsed.message, Boolean(parsed.memory_due), parsed.totals ?? null);
            else if (event === 'error') handlers.onError?.(parsed.message, parsed.code ?? '');
        }
    }
};

const api = {
    register: (input: { username: string; email: string; password: string; is_adult: boolean }) => request<Session>('POST', '/auth/register', input),
    login: (email: string, password: string) => request<Session>('POST', '/auth/login', { email, password }),
    me: () => request<User>('GET', '/me'),

    characters: (filter: { q?: string; tags?: string[]; limit?: number; offset?: number } = {}) =>
        request<Character[]>('GET', `/public/characters${query({ q: filter.q, tags: filter.tags?.join(','), limit: filter.limit, offset: filter.offset })}`),
    publicTags: (limit = 40) => request<TagCount[]>('GET', `/public/tags?limit=${limit}`),
    character: (id: string) => request<Character>('GET', `/public/characters/${id}`),
    myCharacters: () => request<Character[]>('GET', '/characters/mine'),
    createCharacter: (input: CharacterInput) => request<Character>('POST', '/characters', input),
    updateCharacter: (id: string, input: CharacterInput) => request<Character>('PUT', `/characters/${id}`, input),

    personas: () => request<Persona[]>('GET', '/personas'),
    savePersona: (input: Omit<Persona, 'id'>, id?: number) =>
        id ? request<Persona>('PUT', `/personas/${id}`, input) : request<Persona>('POST', '/personas', input),
    deletePersona: (id: number) => request<null>('DELETE', `/personas/${id}`),

    scripts: (params: { q?: string; kind?: ScriptKind } = {}) => {
        const queryString = new URLSearchParams(Object.entries(params).filter(([, value]) => value) as [string, string][]).toString();
        return request<Script[]>('GET', `/public/scripts${queryString ? `?${queryString}` : ''}`);
    },
    script: (id: number) => request<Script>('GET', `/public/scripts/${id}`),
    myScripts: () => request<Script[]>('GET', '/scripts/mine'),
    saveScript: (input: ScriptInput, id?: number) => (id ? request<Script>('PUT', `/scripts/${id}`, input) : request<Script>('POST', '/scripts', input)),
    deleteScript: (id: number) => request<null>('DELETE', `/scripts/${id}`),
    runScript: (input: ScriptRunInput) => request<ScriptRunOutput>('POST', '/scripts/run', input),

    uploadImage: upload,

    prompts: () => request<Prompt[]>('GET', '/prompts'),
    createPrompt: (input: PromptInput) => request<Prompt>('POST', '/prompts', input),
    updatePrompt: (id: number, input: PromptInput) => request<Prompt>('PUT', `/prompts/${id}`, input),
    deletePrompt: (id: number) => request<null>('DELETE', `/prompts/${id}`),
    setActivePrompt: (id: number | null) => request<null>('PUT', '/prompts/active', { id }),
    llmProfiles: () => request<LLMProfile[]>('GET', '/llm-profiles'),
    saveLLMProfile: (input: LLMProfileInput, id?: number) =>
        id ? request<LLMProfile>('PUT', `/llm-profiles/${id}`, input) : request<LLMProfile>('POST', '/llm-profiles', input),
    deleteLLMProfile: (id: number) => request<null>('DELETE', `/llm-profiles/${id}`),
    activateLLMProfile: (id: number) => request<LLMProfile>('POST', `/llm-profiles/${id}/activate`),
    llmBalance: (id: number) => request<LLMBalance>('GET', `/llm-profiles/${id}/balance`),
    testLLM: (probe: LLMProbe) => request<{ reply: string; latency_ms: number }>('POST', '/llm-profiles/test', probe),
    llmModels: (probe: LLMProbe) => request<string[]>('POST', '/llm-profiles/models', probe),

    chats: (filter: { character_id?: string; q?: string; limit?: number; offset?: number } = {}) => request<ChatSummary[]>('GET', `/chats${query(filter)}`),
    chattedCharacters: (filter: { q?: string; sort?: 'latest' | 'most' | 'name' } = {}) =>
        request<CharacterChats[]>('GET', `/chats/characters${query(filter)}`),
    deleteMessage: (chatId: string, messageId: number, following: boolean) =>
        request<ChatDetail>('DELETE', `/chats/${chatId}/messages/${messageId}${following ? '?following=true' : ''}`),
    selectSwipe: (chatId: string, messageId: number, index: number) => request<ChatMessage>('PUT', `/chats/${chatId}/messages/${messageId}/swipe`, { index }),
    continueReply: (id: string, handlers: StreamHandlers, signal?: AbortSignal) => stream(`/chats/${id}/continue`, {}, handlers, signal),
    startChat: (characterId: string, greetingIndex = 0, personaId?: number) =>
        request<Chat>('POST', '/chats', { character_id: characterId, greeting_index: greetingIndex, persona_id: personaId }),
    deleteChat: (id: string) => request<null>('DELETE', `/chats/${id}`),
    stopReply: (id: string, turn: StoppedTurn) => request<ChatDetail>('POST', `/chats/${id}/stop`, turn),
    forkChat: (id: string, messageId: number) => request<Chat>('POST', `/chats/${id}/fork`, { message_id: messageId }),
    chat: (id: string) => request<ChatDetail>('GET', `/chats/${id}`),
    updateChatSettings: (id: string, patch: Partial<Chat>) => request<Chat>('PATCH', `/chats/${id}/settings`, patch),
    saveMemory: (id: string, input: MemoryInput) => request<MemoryState>('PUT', `/chats/${id}/memory`, input),
    compactMemory: (id: string, force = false) => request<MemoryState>('POST', `/chats/${id}/memory/compact`, { force }),
    refreshScene: (id: string) => request<ChatMessage>('POST', `/chats/${id}/scene`),
    clearOffScreen: (id: string) => request<ChatMessage>('DELETE', `/chats/${id}/off-screen`),
    promptPreview: (id: string) => request<PromptPreview>('GET', `/chats/${id}/prompt-preview`),
    sendMessage: (id: string, content: string, images: string[], handlers: StreamHandlers, signal?: AbortSignal) =>
        stream(`/chats/${id}/messages`, { content, images }, handlers, signal),

    webSearch: () => request<WebSearchStatus>('GET', '/settings/web-search'),
    saveWebSearchKey: (apiKey: string) => request<WebSearchStatus>('PUT', '/settings/web-search', { api_key: apiKey }),
    removeWebSearchKey: () => request<null>('DELETE', '/settings/web-search'),
    testWebSearch: (apiKey?: string) => request<null>('POST', '/settings/web-search/test', { api_key: apiKey ?? '' }),
    editMessage: (chatId: string, messageId: number, content: string) => request<ChatMessage>('PATCH', `/chats/${chatId}/messages/${messageId}`, { content }),
    regenerate: (id: string, handlers: StreamHandlers, signal?: AbortSignal) => stream(`/chats/${id}/regenerate`, {}, handlers, signal),
};

export { token, AUTH_EVENT, api };
