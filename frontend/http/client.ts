// Thin client for keplerai-backend. Every response is { status_code, message, data }.

import type {
  Character,
  TagCount,
  CharacterInput,
  Chat,
  ChatSummary,
  CharacterChats,
  ChatDetail,
  ChatMessage,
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
  User,
} from "./types";

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
const TOKEN_KEY = "kepler.token";

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
  }
}

export const token = {
  get(): string | null {
    try {
      return typeof window === "undefined" ? null : window.localStorage.getItem(TOKEN_KEY);
    } catch {
      return null;
    }
  },
  set(value: string | null) {
    try {
      if (value) window.localStorage.setItem(TOKEN_KEY, value);
      else window.localStorage.removeItem(TOKEN_KEY);
    } catch {
      /* storage can be unavailable (private mode); the session then lasts for this tab only */
    }
    // Tell useSession (lib/session.ts) in this tab; other tabs get the storage event.
    if (typeof window !== "undefined") window.dispatchEvent(new Event(AUTH_EVENT));
  },
};

/** Fired on window whenever the token changes in this tab. */
export const AUTH_EVENT = "kepler:auth";

function headers(json = true): HeadersInit {
  const h: Record<string, string> = {};
  if (json) h["Content-Type"] = "application/json";
  const t = token.get();
  if (t) h.Authorization = `Bearer ${t}`;
  return h;
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(`${API_URL}/api/v1${path}`, {
    method,
    headers: headers(body !== undefined),
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const payload = await res.json().catch(() => ({ message: res.statusText, data: null }));
  // An expired or revoked token: drop it so every page sees the user as signed out.
  // (A wrong password on /auth/login is also 401, but there is no token to drop then.)
  if (res.status === 401 && !path.startsWith("/auth/") && token.get()) token.set(null);
  if (!res.ok) throw new ApiError(res.status, payload.message ?? "request failed");
  return payload.data as T;
}

export type UploadResult = { url: string; key: string; width: number; height: number; bytes: number };

/** Multipart upload of one image; the server validates and names it. */
async function upload(file: Blob, kind: string): Promise<UploadResult> {
  const form = new FormData();
  form.append("file", file, "image");
  form.append("kind", kind);
  const res = await fetch(`${API_URL}/api/v1/uploads`, { method: "POST", headers: headers(false), body: form });
  const payload = await res.json().catch(() => ({ message: res.statusText, data: null }));
  if (!res.ok) throw new ApiError(res.status, payload.message ?? "upload failed");
  return payload.data as UploadResult;
}

/** "?a=1&b=x" from the set (non-empty, non-zero) values, or "". */
function query(params: Record<string, string | number | undefined>) {
  const qs = new URLSearchParams(
    Object.entries(params).filter(([, v]) => v !== undefined && v !== "" && v !== 0).map(([k, v]) => [k, String(v)]),
  ).toString();
  return qs ? `?${qs}` : "";
}

export type StreamHandlers = {
  onDelta: (text: string) => void;
  /** The model's thinking, streamed before (or alongside) the answer. */
  onReasoning?: (text: string) => void;
  onDone?: (message: ChatMessage) => void;
  /** code: "llm_not_configured" (no active profile) | "llm_provider" (the provider refused) | "" */
  onError?: (message: string, code: string) => void;
};

/** POSTs and reads the backend's Server-Sent Events (delta / done / error). */
async function stream(path: string, body: unknown, h: StreamHandlers, signal?: AbortSignal) {
  const res = await fetch(`${API_URL}/api/v1${path}`, {
    method: "POST",
    headers: headers(true),
    body: JSON.stringify(body ?? {}),
    signal,
  });
  if (!res.ok || !res.body) {
    const payload = await res.json().catch(() => ({ message: res.statusText }));
    h.onError?.(payload.message ?? "request failed", "");
    return;
  }
  const reader = res.body.getReader();
  const decoder = new TextDecoder();
  let buffer = "";
  for (;;) {
    const { value, done } = await reader.read();
    if (done) break;
    buffer += decoder.decode(value, { stream: true });
    let cut: number;
    while ((cut = buffer.indexOf("\n\n")) !== -1) {
      const frame = buffer.slice(0, cut);
      buffer = buffer.slice(cut + 2);
      let event = "message";
      let data = "";
      for (const line of frame.split("\n")) {
        if (line.startsWith("event:")) event = line.slice(6).trim();
        else if (line.startsWith("data:")) data += line.slice(5).trim();
      }
      if (!data) continue;
      const parsed = JSON.parse(data);
      if (event === "delta") h.onDelta(parsed.text);
      else if (event === "reasoning") h.onReasoning?.(parsed.text);
      else if (event === "done") h.onDone?.(parsed.message);
      else if (event === "error") h.onError?.(parsed.message, parsed.code ?? "");
    }
  }
}

export const api = {
  register: (input: { username: string; email: string; password: string; is_adult: boolean }) =>
    request<Session>("POST", "/auth/register", input),
  login: (email: string, password: string) => request<Session>("POST", "/auth/login", { email, password }),
  me: () => request<User>("GET", "/me"),

  /** Server search: q matches name, chat name, bio, tags or the creator ("@name" = creator only); every tag must match. */
  characters: (f: { q?: string; tags?: string[]; limit?: number; offset?: number } = {}) =>
    request<Character[]>("GET", `/public/characters${query({ q: f.q, tags: f.tags?.join(","), limit: f.limit, offset: f.offset })}`),
  publicTags: (limit = 40) => request<TagCount[]>("GET", `/public/tags?limit=${limit}`),
  character: (id: string) => request<Character>("GET", `/public/characters/${id}`),
  myCharacters: () => request<Character[]>("GET", "/characters/mine"),
  createCharacter: (input: CharacterInput) => request<Character>("POST", "/characters", input),
  updateCharacter: (id: string, input: CharacterInput) => request<Character>("PUT", `/characters/${id}`, input),

  personas: () => request<Persona[]>("GET", "/personas"),
  savePersona: (input: Omit<Persona, "id">, id?: number) =>
    id ? request<Persona>("PUT", `/personas/${id}`, input) : request<Persona>("POST", "/personas", input),
  deletePersona: (id: number) => request<null>("DELETE", `/personas/${id}`),

  scripts: (params: { q?: string; kind?: ScriptKind } = {}) => {
    const qs = new URLSearchParams(Object.entries(params).filter(([, v]) => v) as [string, string][]).toString();
    return request<Script[]>("GET", `/public/scripts${qs ? `?${qs}` : ""}`);
  },
  script: (id: number) => request<Script>("GET", `/public/scripts/${id}`),
  myScripts: () => request<Script[]>("GET", "/scripts/mine"),
  saveScript: (input: ScriptInput, id?: number) =>
    id ? request<Script>("PUT", `/scripts/${id}`, input) : request<Script>("POST", "/scripts", input),
  deleteScript: (id: number) => request<null>("DELETE", `/scripts/${id}`),
  runScript: (input: ScriptRunInput) => request<ScriptRunOutput>("POST", "/scripts/run", input),

  uploadImage: upload,

  prompts: () => request<Prompt[]>("GET", "/prompts"),
  createPrompt: (p: PromptInput) => request<Prompt>("POST", "/prompts", p),
  updatePrompt: (id: number, p: PromptInput) => request<Prompt>("PUT", `/prompts/${id}`, p),
  deletePrompt: (id: number) => request<null>("DELETE", `/prompts/${id}`),
  /** null goes back to Kepler's default prompt. */
  setActivePrompt: (id: number | null) => request<null>("PUT", "/prompts/active", { id }),
  llmProfiles: () => request<LLMProfile[]>("GET", "/llm-profiles"),
  saveLLMProfile: (input: LLMProfileInput, id?: number) =>
    id ? request<LLMProfile>("PUT", `/llm-profiles/${id}`, input) : request<LLMProfile>("POST", "/llm-profiles", input),
  deleteLLMProfile: (id: number) => request<null>("DELETE", `/llm-profiles/${id}`),
  activateLLMProfile: (id: number) => request<LLMProfile>("POST", `/llm-profiles/${id}/activate`),
  testLLM: (probe: LLMProbe) => request<{ reply: string; latency_ms: number }>("POST", "/llm-profiles/test", probe),
  llmModels: (probe: LLMProbe) => request<string[]>("POST", "/llm-profiles/models", probe),

  chats: (f: { character_id?: string; q?: string; limit?: number; offset?: number } = {}) =>
    request<ChatSummary[]>("GET", `/chats${query(f)}`),
  chattedCharacters: (f: { q?: string; sort?: "latest" | "most" | "name" } = {}) =>
    request<CharacterChats[]>("GET", `/chats/characters${query(f)}`),
  selectSwipe: (chatId: string, messageId: number, index: number) =>
    request<ChatMessage>("PUT", `/chats/${chatId}/messages/${messageId}/swipe`, { index }),
  continueReply: (id: string, h: StreamHandlers, signal?: AbortSignal) => stream(`/chats/${id}/continue`, {}, h, signal),
  startChat: (characterId: string, greetingIndex = 0, personaId?: number) =>
    request<Chat>("POST", "/chats", { character_id: characterId, greeting_index: greetingIndex, persona_id: personaId }),
  chat: (id: string) => request<ChatDetail>("GET", `/chats/${id}`),
  updateChatSettings: (id: string, patch: Partial<Chat>) => request<Chat>("PATCH", `/chats/${id}/settings`, patch),
  saveMemory: (id: string, summary: string, facts: string[]) => request<null>("PUT", `/chats/${id}/memory`, { summary, facts }),
  promptPreview: (id: string) => request<PromptPreview>("GET", `/chats/${id}/prompt-preview`),
  sendMessage: (id: string, content: string, h: StreamHandlers, signal?: AbortSignal) =>
    stream(`/chats/${id}/messages`, { content }, h, signal),
  regenerate: (id: string, h: StreamHandlers, signal?: AbortSignal) => stream(`/chats/${id}/regenerate`, {}, h, signal),
};
