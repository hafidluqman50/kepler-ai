export type User = { id: number; username: string; email: string; is_adult: boolean; created_at: string };
export type Session = { token: string; user: User };

export type Greeting = { id?: number; position?: number; content: string };
export type ScriptKind = 'lorebook' | 'advanced';

export type ScriptEntry = {
    id?: number;
    title: string;
    keys: string[];
    content: string;
    always_active: boolean;
    enabled: boolean;
    priority: number;
};

export type LorePlacement = 'world' | 'chat';

export type LoreReport = {
    title: string;
    reason: string;
    placement: LorePlacement;
    insert_depth?: number;
    tokens: number;
    dropped?: boolean;
};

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
    lore_placement: LorePlacement;
    insert_depth: number;
    code?: string;
    is_public: boolean;
    entries?: ScriptEntry[];
    entry_count: number;
    used_by: number;
    updated_at: string;
};

export type ScriptInput = Pick<
    Script,
    'name' | 'kind' | 'theme' | 'description' | 'image_url' | 'message_depth' | 'lore_placement' | 'insert_depth' | 'is_public'
> & {
    code: string;
    entries: ScriptEntry[];
};

export type ScriptMessage = { role: 'user' | 'char'; text: string };
export type ScriptRunInput = {
    code: string;
    message_depth: number;
    char_name: string;
    user_name: string;
    personality: string;
    scenario: string;
    messages: ScriptMessage[];
};
export type ScriptRunOutput = {
    personality: string;
    scenario: string;
    world_info: string[] | null;
    logs: string[] | null;
    error?: string;
    duration_ms: number;
};

export type TagCount = { tag: string; count: number };

export type Character = {
    id: string;
    creator_id: number;
    creator_name?: string;
    name: string;
    chat_name: string;
    content_rating: 'limited' | 'limitless';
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

export type CharacterInput = Omit<Character, 'id' | 'creator_id' | 'updated_at' | 'greetings' | 'scripts'> & {
    greetings: Greeting[];
    script_ids: number[];
};

export type Persona = { id: number; name: string; description: string; avatar_url: string | null; is_default: boolean };

export type ReplyLength = 'short' | 'medium' | 'long';

export type Chat = {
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
    web_tools: boolean;
    auto_memory: boolean;
    scene_status: boolean;
    off_screen: boolean;
    nudge_after_hours: number;
    updated_at: string;
};

export type ReasoningLevel = 'off' | 'low' | 'medium' | 'high';

export type ToolSource = { title: string; url: string };

export type ToolActivity = {
    id: string;
    name: 'web_search' | 'read_page' | string;
    query?: string;
    url?: string;
    status: 'running' | 'done' | 'failed';
    sources?: ToolSource[];
    error?: string;
};

export type TokenUsage = {
    input: number;
    cached: number;
    output: number;
    reasoning: number;
    context: number;
    calls?: number;
    estimated?: boolean;
};

export type Swipe = { content: string; reasoning: string; truncated: boolean; tools?: ToolActivity[]; usage?: TokenUsage; scene?: Scene | null };

export type OffScreenPerson = { name: string; place: string; reaction?: string; doing: string; next?: string; recent: string; news: string; goal: string };

export type Scene = {
    place: string;
    time: string;
    mood: string;
    people: { name: string; state: string; feeling: string }[];
    suggestions?: string[];
    off_screen?: OffScreenPerson[];
    story?: string;
};

export type WebSearchStatus = { has_key: boolean; key_hint: string };

export type ChatMessage = {
    id: number;
    role: 'user' | 'assistant';
    content: string;
    reasoning?: string;
    truncated?: boolean;
    swipes?: Swipe[];
    swipe_index?: number;
    images?: string[];
    tools?: ToolActivity[];
    usage?: TokenUsage;
    scene?: Scene | null;
    silence_hours?: number;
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
    last_role: 'user' | 'assistant' | '';
    unread: boolean;
};

export type CharacterChats = ChatCharacterRef & {
    chat_count: number;
    message_count: number;
    last_chat_at: string;
    latest_chat_id: string;
    unread: boolean;
};
export type MemoryEntry = {
    id: number;
    kind: 'fact' | 'chapter';
    source: 'user' | 'auto';
    content: string;
    range?: string;
    from_id?: number;
    to_id?: number;
};

export type MemoryState = {
    story: string;
    entries: MemoryEntry[];
    covered_messages: number;
    covered_until: number;
    auto_memory: boolean;
    memory_due: boolean;
};

export type MemoryInput = {
    story: string;
    chapters: { id: number; content: string }[];
    facts: { content: string; source: 'user' | 'auto' }[];
};

export type ChatTotals = { input: number; cached: number; output: number; reasoning: number; summary_calls: number; estimated?: boolean };

export type ChatDetail = { chat: Chat; messages: ChatMessage[]; memory: MemoryState; totals: ChatTotals };

export type Prompt = {
    id: number;
    title: string;
    content: string;
    is_active: boolean;
    created_at: string;
    updated_at: string;
};

export type PromptInput = Pick<Prompt, 'title' | 'content' | 'is_active'>;

export type PromptPreview = {
    prompt_title: string;
    messages: { role: string; content: string }[];
    sections: { name: string; tokens: number }[];
    total_tokens: number;
    dropped_messages: number;
    covered_messages: number;
    active_lore: string[] | null;
    lore: LoreReport[] | null;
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

export type LLMProfileInput = Pick<LLMProfile, 'name' | 'base_url' | 'model' | 'is_active'> & { api_key?: string };

export type LLMBalance = {
    supported: boolean;
    plan: string;
    currency: string;
    remaining: number | null;
    spent: number | null;
    renews_at: string | null;
    windows: { name: string; used: number; limit: number; resets_at: string | null }[] | null;
};

export type LLMProbe = { profile_id?: number; base_url: string; api_key?: string; model?: string };

export type StoppedTurn = {
    kind: 'send' | 'regenerate' | 'continue';
    message_id: number;
    base: string;
    text: string;
    reasoning: string;
};
