// Shapes returned by keplerai-backend (src/model). Keep in sync with the Go structs.

export type User = { id: number; username: string; email: string; is_adult: boolean; created_at: string };
export type Session = { token: string; user: User };

export type Greeting = { id?: number; position?: number; content: string };
export type ScriptKind = "lorebook" | "advanced";

export type ScriptEntry = {
  id?: number;
  title: string;
  keys: string[];
  content: string;
  always_active: boolean;
  enabled: boolean;
  /** higher goes first in the prompt, -100..100 */
  priority: number;
};

/** A reusable lorebook or advanced (JavaScript) script; characters use several, in order. */
export type Script = {
  id: number;
  owner_id: number;
  owner_name?: string;
  name: string;
  kind: ScriptKind;
  theme: string;
  description: string;
  image_url: string | null;
  message_depth: number;
  /** advanced only; empty when the viewer may not read it */
  code?: string;
  is_public: boolean;
  entries?: ScriptEntry[];
  entry_count: number;
  used_by: number;
  updated_at: string;
};

export type ScriptInput = Pick<Script, "name" | "kind" | "theme" | "description" | "image_url" | "message_depth" | "is_public"> & {
  code: string;
  entries: ScriptEntry[];
};

export type ScriptMessage = { role: "user" | "char"; text: string };
export type ScriptRunInput = {
  code: string; message_depth: number; char_name: string; user_name: string;
  personality: string; scenario: string; messages: ScriptMessage[];
};
export type ScriptRunOutput = {
  personality: string; scenario: string; world_info: string[] | null; logs: string[] | null;
  error?: string; duration_ms: number;
};

export type TagCount = { tag: string; count: number };

export type Character = {
  /** UUID */
  id: string;
  creator_id: number;
  /** Creator's username; set by list endpoints. */
  creator_name?: string;
  name: string;
  chat_name: string;
  content_rating: "limited" | "limitless";
  tagline: string;
  description_md: string;
  personality: string;
  scenario: string;
  example_dialogue: string;
  avatar_url: string | null;
  cover_url: string | null;
  tags: string[];
  is_public: boolean;
  definition_visible: boolean;
  greetings?: Greeting[];
  scripts?: Script[];
  updated_at: string;
};

export type CharacterInput = Omit<Character, "id" | "creator_id" | "updated_at" | "greetings" | "scripts"> & {
  greetings: Greeting[];
  script_ids: number[];
};

export type Persona = { id: number; name: string; description: string; avatar_url: string | null; is_default: boolean };

export type ReplyLength = "short" | "medium" | "long";

export type Chat = {
  /** UUID */
  id: string;
  character_id: string;
  persona_id: number | null;
  title: string;
  temperature: number;
  max_tokens: number;
  context_size: number;
  top_p: number;
  top_k: number;
  repetition_penalty: number;
  frequency_penalty: number;
  author_note: string;
  author_note_depth: number;
  reply_length: ReplyLength;
  memory_summary: string;
  reasoning: ReasoningLevel;
  updated_at: string;
};

export type ReasoningLevel = "off" | "low" | "medium" | "high";

export type Swipe = { content: string; reasoning: string; truncated: boolean };

export type ChatMessage = {
  id: number;
  role: "user" | "assistant";
  content: string;
  /** The model's thinking for this reply; shown, never sent back. */
  reasoning?: string;
  /** Stopped at max_tokens. */
  truncated?: boolean;
  /** Every version of a reply; empty = one version. */
  swipes?: Swipe[];
  swipe_index?: number;
  created_at: string;
};

export type ChatCharacterRef = {
  id: string;
  name: string;
  chat_name: string;
  tagline: string;
  avatar_url: string | null;
  is_public: boolean;
};

export type ChatSummary = {
  id: string;
  character_id: string;
  persona_id: number | null;
  title: string;
  created_at: string;
  updated_at: string;
  character: ChatCharacterRef;
  persona: { id: number; name: string; avatar_url: string | null } | null;
  message_count: number;
  last_message: string;
  last_role: "user" | "assistant" | "";
};

export type CharacterChats = ChatCharacterRef & {
  chat_count: number;
  message_count: number;
  last_chat_at: string;
  latest_chat_id: string;
};
export type MemoryEntry = { id: number; content: string };
export type ChatDetail = { chat: Chat; messages: ChatMessage[]; memory: MemoryEntry[] };

/** A user's named system prompt; the active one is used in every chat. */
export type Prompt = {
  id: number;
  title: string;
  content: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
};

export type PromptInput = Pick<Prompt, "title" | "content" | "is_active">;

export type PromptPreview = {
  /** The system prompt in use: the active prompt's title or "Kepler default". */
  prompt_title: string;
  messages: { role: string; content: string }[];
  sections: { name: string; tokens: number }[];
  total_tokens: number;
  dropped_messages: number;
  active_lore: string[] | null;
  scripts: { name: string; kind: ScriptKind; active?: string[]; error?: string; logs?: string[]; duration_ms?: number }[] | null;
};

export type LLMProfile = {
  id: number;
  name: string;
  base_url: string;
  model: string;
  is_active: boolean;
  has_api_key: boolean;
  api_key_hint: string;
  updated_at: string;
};

/** api_key: omit to keep the stored key, "" to remove it. */
export type LLMProfileInput = Pick<LLMProfile, "name" | "base_url" | "model" | "is_active"> & { api_key?: string };

/** profile_id without api_key tests with that profile's stored key. */
export type LLMProbe = { profile_id?: number; base_url: string; api_key?: string; model?: string };
