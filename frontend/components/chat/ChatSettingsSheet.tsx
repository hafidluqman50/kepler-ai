'use client';

import { useEffect, useState } from 'react';
import { ChevronDown, Loader2, X } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Slider } from '@/components/ui/slider';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { PromptsPanel } from '@/components/settings/PromptsPanel';
import { ProxyPanel } from '@/components/settings/ProxyPanel';
import { api } from '@/http/client';
import type { Chat, LLMProfile, MemoryInput, MemoryState, Prompt, PromptPreview, ReasoningLevel } from '@/http/types';

import { cva } from 'class-variance-authority';

const stopStyle = cva('h-9 rounded-full font-mono text-xs', {
    variants: { active: { true: 'bg-primary text-on-primary', false: 'bg-surface-control text-ink-soft hover:text-ink' } },
});

const sourceStyle = cva('mt-2.5 w-11 shrink-0 rounded-md px-1.5 py-0.5 text-center font-mono text-[10px]', {
    variants: { auto: { true: 'bg-tag-green text-accent-green', false: 'bg-surface-control text-ink-muted' } },
});

const loreRowStyle = cva('flex items-center gap-3 rounded-[14px] bg-surface-plan px-3 py-2 text-sm', {
    variants: { dropped: { true: 'opacity-50', false: '' } },
});

const reasoningOptionStyle = cva('h-9 rounded-full text-sm', {
    variants: { active: { true: 'bg-primary text-on-primary', false: 'text-ink-muted hover:text-ink' } },
});

const reasoningLevels: { value: ReasoningLevel; label: string }[] = [
    { value: 'off', label: 'Off' },
    { value: 'low', label: 'Low' },
    { value: 'medium', label: 'Medium' },
    { value: 'high', label: 'High' },
];

const silenceOptions: { value: number; label: string }[] = [
    { value: 0, label: 'Off' },
    { value: 6, label: '6 hours' },
    { value: 24, label: '1 day' },
    { value: 72, label: '3 days' },
];

type SettingsTab = 'gen' | 'mem' | 'prompt' | 'proxy' | 'prompts';

interface ChatSettingsSheetProps {
    onClose: () => void;
    chat: Chat;
    memory: MemoryState | null;
    onPatch: (patch: Partial<Chat>) => Promise<void>;
    onSaveMemory: (input: MemoryInput) => Promise<void>;
    onSummarize: () => Promise<MemoryState>;
    summaryError: string | null;
    initialTab?: SettingsTab;
}

const sliders: { key: keyof Chat; label: string; min: number; max: number; step: number; hint: string; fmt?: (value: number) => string }[] = [
    {
        key: 'temperature',
        label: 'Temperature',
        min: 0,
        max: 2,
        step: 0.05,
        hint: 'Lower is more focused, higher is more creative.',
        fmt: (value) => value.toFixed(2),
    },
    {
        key: 'max_tokens',
        label: 'Max reply tokens',
        min: 0,
        max: 4000,
        step: 50,
        hint: '0 lets the model decide the length.',
        fmt: (value) => (value === 0 ? 'Auto' : value.toLocaleString('en-US')),
    },
];
const contextStops = [8000, 16000, 32000, 64000, 128000, 256000, 512000, 1000000];
const LARGE_CONTEXT = 128000;
const compactTokens = new Intl.NumberFormat('en-US', { notation: 'compact', maximumFractionDigits: 1 });

type ChapterDraft = { id: number; content: string; range?: string };
type FactDraft = { content: string; source: 'user' | 'auto' };

const chaptersOf = (memory: MemoryState | null): ChapterDraft[] =>
    (memory?.entries ?? []).filter((entry) => entry.kind === 'chapter').map(({ id, content, range }) => ({ id, content, range }));
const factsOf = (memory: MemoryState | null): FactDraft[] =>
    (memory?.entries ?? []).filter((entry) => entry.kind === 'fact').map(({ content, source }) => ({ content, source }));

const advanced: typeof sliders = [
    { key: 'top_p', label: 'Top P', min: 0, max: 1, step: 0.01, hint: '', fmt: (value) => value.toFixed(2) },
    { key: 'top_k', label: 'Top K', min: 0, max: 100, step: 1, hint: '' },
    { key: 'repetition_penalty', label: 'Rep. penalty', min: 1, max: 2, step: 0.05, hint: '', fmt: (value) => value.toFixed(2) },
    { key: 'frequency_penalty', label: 'Freq. penalty', min: 0, max: 2, step: 0.05, hint: '', fmt: (value) => value.toFixed(2) },
];

const ChatSettingsSheet = ({ onClose, chat, memory, onPatch, onSaveMemory, onSummarize, summaryError, initialTab = 'gen' }: ChatSettingsSheetProps) => {
    const [local, setLocal] = useState(chat);
    const [story, setStory] = useState(memory?.story ?? chat.memory_summary);
    const [chapters, setChapters] = useState<ChapterDraft[]>(chaptersOf(memory));
    const [facts, setFacts] = useState<FactDraft[]>(factsOf(memory));
    const [covered, setCovered] = useState(memory?.covered_messages ?? 0);
    const [summarizing, setSummarizing] = useState(false);
    const [memoryNote, setMemoryNote] = useState(summaryError && `Auto summary failed: ${summaryError}. It tries again after 10 more messages.`);
    const [preview, setPreview] = useState<PromptPreview | null>(null);
    const [saving, setSaving] = useState(false);
    const [proxies, setProxies] = useState<LLMProfile[] | null>(null);
    const [prompts, setPrompts] = useState<Prompt[] | null>(null);
    const [accountError, setAccountError] = useState<string | null>(null);
    const [tab, setTab] = useState<SettingsTab>(initialTab);

    function loadAccounts() {
        api.llmProfiles()
            .then(setProxies)
            .catch(() => setProxies([]));
        api.prompts()
            .then(setPrompts)
            .catch(() => setPrompts([]));
    }

    useEffect(loadAccounts, []);

    function pickTab(nextTab: SettingsTab) {
        setTab(nextTab);
        requestAnimationFrame(() => document.getElementById(`settings-tab-${nextTab}`)?.scrollIntoView({ block: 'nearest', inline: 'nearest' }));
        if (nextTab === 'gen') loadAccounts();
        if (nextTab === 'prompt')
            api.promptPreview(chat.id)
                .then(setPreview)
                .catch(() => setPreview(null));
    }

    async function pickProxy(id: number) {
        setAccountError(null);
        try {
            await api.activateLLMProfile(id);
            setProxies(await api.llmProfiles());
        } catch (error) {
            setAccountError((error as Error).message);
        }
    }

    async function pickPrompt(id: number | null) {
        setAccountError(null);
        try {
            await api.setActivePrompt(id);
            setPrompts(await api.prompts());
            setPreview(null);
        } catch (error) {
            setAccountError((error as Error).message);
        }
    }

    useEffect(() => {
        const onKey = (event: KeyboardEvent) => event.key === 'Escape' && onClose();
        document.addEventListener('keydown', onKey);
        return () => document.removeEventListener('keydown', onKey);
    }, [onClose]);

    async function save() {
        setSaving(true);
        const {
            temperature,
            max_tokens,
            context_size,
            top_p,
            top_k,
            repetition_penalty,
            frequency_penalty,
            author_note,
            reasoning,
            auto_memory,
            nudge_after_hours,
        } = local;
        await onPatch({
            temperature,
            max_tokens,
            context_size,
            top_p,
            top_k,
            repetition_penalty,
            frequency_penalty,
            author_note,
            reasoning,
            auto_memory,
            nudge_after_hours,
        });
        await onSaveMemory({
            story,
            chapters: chapters.map(({ id, content }) => ({ id, content })),
            facts: facts.filter((fact) => fact.content.trim()),
        });
        setSaving(false);
        onClose();
    }

    async function summarizeNow() {
        setSummarizing(true);
        setMemoryNote(null);
        try {
            const state = await onSummarize();
            setStory(state.story);
            setChapters(chaptersOf(state));
            setFacts(factsOf(state));
            setCovered(state.covered_messages);
            setMemoryNote('Summarized. Unsaved edits on this tab were replaced.');
        } catch (failure) {
            setMemoryNote(failure instanceof Error ? failure.message : 'Summary failed.');
        } finally {
            setSummarizing(false);
        }
    }

    const row = (setting: (typeof sliders)[number], compact = false) => {
        const value = Number(local[setting.key]);
        return (
            <div key={setting.key} className={compact ? 'grid grid-cols-[104px_1fr_56px] items-center gap-3' : 'flex flex-col gap-1.5'}>
                <div className={compact ? 'contents' : 'flex items-center justify-between'}>
                    <Label id={`l-${setting.key}`} className={compact ? 'text-ink-soft' : ''}>
                        {setting.label}
                    </Label>
                    {!compact && (
                        <span className="rounded-md bg-surface-control px-2 py-0.5 font-mono text-xs text-ink-soft">
                            {setting.fmt ? setting.fmt(value) : value}
                        </span>
                    )}
                </div>
                <Slider
                    aria-labelledby={`l-${setting.key}`}
                    min={setting.min}
                    max={setting.max}
                    step={setting.step}
                    value={[value]}
                    onValueChange={([number]) => setLocal({ ...local, [setting.key]: number })}
                />
                {compact ? (
                    <span className="text-right font-mono text-xs text-ink-soft">{setting.fmt ? setting.fmt(value) : value}</span>
                ) : (
                    <span className="text-xs text-ink-muted">{setting.hint}</span>
                )}
            </div>
        );
    };

    return (
        <div className="fixed inset-0 z-40">
            <button aria-label="Close settings" onClick={onClose} className="absolute inset-0 bg-black/60" />
            <section
                role="dialog"
                aria-modal="true"
                aria-label="Chat settings"
                className="absolute inset-x-0 bottom-0 mx-auto flex max-h-[88dvh] max-w-2xl flex-col rounded-t-[24px] border-t border-hairline-strong bg-surface-plan"
            >
                <div className="flex items-center gap-2 px-5 pt-4">
                    <h2 className="flex-1 text-lg font-medium">Chat settings</h2>
                    <Button variant="ghost" size="icon-sm" aria-label="Close" onClick={onClose}>
                        <X />
                    </Button>
                </div>
                <Tabs value={tab} className="min-h-0 flex-1 px-5 pt-3" onValueChange={(value) => pickTab(value as SettingsTab)}>
                    <div className="no-scrollbar -mx-5 shrink-0 overflow-x-auto px-5">
                        <TabsList>
                            <TabsTrigger id="settings-tab-gen" value="gen">
                                Generation
                            </TabsTrigger>
                            <TabsTrigger id="settings-tab-mem" value="mem">
                                Memory
                            </TabsTrigger>
                            <TabsTrigger id="settings-tab-prompt" value="prompt">
                                Prompt preview
                            </TabsTrigger>
                            <TabsTrigger id="settings-tab-proxy" value="proxy">
                                Proxy
                            </TabsTrigger>
                            <TabsTrigger id="settings-tab-prompts" value="prompts">
                                Prompts
                            </TabsTrigger>
                        </TabsList>
                    </div>
                    <div className="no-scrollbar -mx-5 min-h-0 overflow-y-auto px-5 pb-4">
                        <TabsContent value="gen" className="flex flex-col gap-6">
                            <div className="flex flex-col gap-3 rounded-[20px] bg-surface-plan p-4">
                                <AccountPicker
                                    id="proxy"
                                    label="Proxy"
                                    onManage={() => pickTab('proxy')}
                                    value={proxies?.find((profile) => profile.is_active)?.id ?? ''}
                                    options={(proxies ?? []).map((profile) => ({ value: profile.id, label: `${profile.name} · ${profile.model}` }))}
                                    empty={proxies === null ? 'Loading…' : 'No proxy yet'}
                                    onChange={(value) => value !== '' && pickProxy(Number(value))}
                                />
                                <AccountPicker
                                    id="prompt"
                                    label="Prompt"
                                    onManage={() => pickTab('prompts')}
                                    value={prompts?.find((prompt) => prompt.is_active)?.id ?? ''}
                                    options={[
                                        { value: '', label: 'Kepler default' },
                                        ...(prompts ?? []).map((prompt) => ({ value: prompt.id, label: prompt.title })),
                                    ]}
                                    onChange={(value) => pickPrompt(value === '' ? null : Number(value))}
                                />
                                <span className="text-xs text-ink-muted">Proxy and prompt apply to all your chats and change right away.</span>
                                {accountError && (
                                    <span role="alert" className="text-xs text-accent-pink">
                                        {accountError}
                                    </span>
                                )}
                            </div>
                            <div className="flex flex-col gap-2">
                                <span id="l-reasoning" className="text-sm font-medium">
                                    Thinking mode
                                </span>
                                <div role="radiogroup" aria-labelledby="l-reasoning" className="grid grid-cols-4 gap-1 rounded-full bg-surface-control p-1">
                                    {reasoningLevels.map((option) => (
                                        <button
                                            key={option.value}
                                            type="button"
                                            role="radio"
                                            aria-checked={local.reasoning === option.value}
                                            onClick={() => setLocal({ ...local, reasoning: option.value })}
                                            className={reasoningOptionStyle({ active: local.reasoning === option.value })}
                                        >
                                            {option.label}
                                        </button>
                                    ))}
                                </div>
                                <p className="text-xs text-ink-muted">
                                    Reasoning models (DeepSeek R1, o-series, Claude, Gemini, Qwen3) think before they answer, and their thinking shows above the
                                    reply. Models that don’t support it may reject the request; turn it off if you see an error.
                                </p>
                            </div>
                            {sliders.map((setting) => row(setting))}
                            <div className="flex flex-col gap-2">
                                <div className="flex items-center justify-between">
                                    <span id="l-context" className="text-sm font-medium">
                                        Context length
                                    </span>
                                    <span className="rounded-md bg-surface-control px-2 py-0.5 font-mono text-xs text-ink-soft">
                                        {local.context_size.toLocaleString('en-US')}
                                    </span>
                                </div>
                                <div role="radiogroup" aria-labelledby="l-context" className="grid grid-cols-4 gap-1.5">
                                    {contextStops.map((stop) => (
                                        <button
                                            key={stop}
                                            type="button"
                                            role="radio"
                                            aria-checked={local.context_size === stop}
                                            onClick={() => setLocal({ ...local, context_size: stop })}
                                            className={stopStyle({ active: local.context_size === stop })}
                                        >
                                            {compactTokens.format(stop)}
                                        </button>
                                    ))}
                                </div>
                                <span className="text-xs text-ink-muted">
                                    How much the AI reads per reply. With Auto summary on, older messages become chapters before they would be dropped.
                                </span>
                                {local.context_size > LARGE_CONTEXT && (
                                    <span className="text-xs text-accent-pink">
                                        Every reply resends up to this many tokens. Check that your model supports it; long prompts cost more and their middle
                                        is followed less closely.
                                    </span>
                                )}
                            </div>
                            <div className="flex flex-col gap-2">
                                <span id="l-nudge" className="text-sm font-medium">
                                    Text me first
                                </span>
                                <div role="radiogroup" aria-labelledby="l-nudge" className="grid grid-cols-4 gap-1 rounded-full bg-surface-control p-1">
                                    {silenceOptions.map((option) => (
                                        <button
                                            key={option.value}
                                            type="button"
                                            role="radio"
                                            aria-checked={local.nudge_after_hours === option.value}
                                            onClick={() => setLocal({ ...local, nudge_after_hours: option.value })}
                                            className={reasoningOptionStyle({ active: local.nudge_after_hours === option.value })}
                                        >
                                            {option.label}
                                        </button>
                                    ))}
                                </div>
                                <span className="text-xs text-ink-muted">
                                    If you go quiet this long, the character writes once from where the scene stopped, then waits for you. It usually arrives
                                    within half an hour after that, day or night. It uses your proxy.
                                </span>
                            </div>
                            <div className="flex flex-col gap-2">
                                <Label htmlFor="an">Author’s note</Label>
                                <Textarea
                                    id="an"
                                    rows={3}
                                    value={local.author_note}
                                    onChange={(event) => setLocal({ ...local, author_note: event.target.value })}
                                    placeholder="Inserted near the end of the prompt, e.g. keep replies warm."
                                />
                            </div>
                            <details className="rounded-[20px] bg-surface-control p-4">
                                <summary className="cursor-pointer text-sm font-medium">Advanced</summary>
                                <div className="mt-4 flex flex-col gap-3">{advanced.map((setting) => row(setting, true))}</div>
                            </details>
                        </TabsContent>
                        <TabsContent value="mem" className="flex flex-col gap-5">
                            <div className="flex items-center gap-4 rounded-[20px] bg-surface-control p-4">
                                <div className="flex flex-1 flex-col gap-0.5">
                                    <Label htmlFor="auto-memory">Auto summary</Label>
                                    <span className="text-xs text-ink-muted">
                                        When the chat fills 75% of its Context length, the oldest messages become chapters. The latest 20 always stay in full.
                                    </span>
                                </div>
                                <Switch
                                    id="auto-memory"
                                    checked={local.auto_memory}
                                    onCheckedChange={(checked) => setLocal({ ...local, auto_memory: checked })}
                                />
                            </div>
                            <div className="flex items-center justify-between gap-3">
                                <span className="text-xs text-ink-muted">
                                    {covered > 0 ? `${covered} messages are summarized.` : 'Nothing is summarized yet.'}
                                </span>
                                <Button variant="outline" size="sm" onClick={summarizeNow} disabled={summarizing}>
                                    {summarizing && <Loader2 className="animate-spin" />} Summarize now
                                </Button>
                            </div>
                            {memoryNote && <p className="text-xs text-ink-soft">{memoryNote}</p>}

                            <div className="flex flex-col gap-2">
                                <Label htmlFor="story">Story so far</Label>
                                <Textarea id="story" rows={4} value={story} onChange={(event) => setStory(event.target.value)} />
                                <span className="text-xs text-ink-muted">
                                    Older chapters are merged here. Always sent to the AI; edit it if something is wrong.
                                </span>
                            </div>

                            <div className="flex flex-col gap-2">
                                <span className="text-sm font-medium">Chapters ({chapters.length})</span>
                                {chapters.length === 0 && <span className="text-xs text-ink-muted">Chapters appear after the first summary.</span>}
                                {chapters.map((chapter, index) => (
                                    <div key={chapter.id} className="flex flex-col gap-1.5 rounded-[16px] bg-surface-control p-3">
                                        <div className="flex items-center justify-between">
                                            <span className="font-mono text-xs text-ink-muted">{chapter.range ?? 'Earlier messages'}</span>
                                            <Button
                                                variant="ghost"
                                                size="icon-sm"
                                                aria-label={`Remove ${chapter.range ?? 'chapter'}`}
                                                onClick={() => setChapters(chapters.filter((_, otherIndex) => otherIndex !== index))}
                                            >
                                                <X />
                                            </Button>
                                        </div>
                                        <Textarea
                                            rows={3}
                                            aria-label={chapter.range ?? 'Chapter'}
                                            value={chapter.content}
                                            onChange={(event) =>
                                                setChapters(
                                                    chapters.map((item, otherIndex) =>
                                                        otherIndex === index ? { ...item, content: event.target.value } : item,
                                                    ),
                                                )
                                            }
                                            className="min-h-0"
                                        />
                                    </div>
                                ))}
                            </div>

                            <div className="flex flex-col gap-2">
                                <span className="text-sm font-medium">Facts</span>
                                {facts.map((fact, index) => (
                                    <div key={index} className="flex items-start gap-2">
                                        <span className={sourceStyle({ auto: fact.source === 'auto' })}>{fact.source}</span>
                                        <Textarea
                                            rows={2}
                                            aria-label={`Fact ${index + 1}`}
                                            value={fact.content}
                                            onChange={(event) =>
                                                setFacts(
                                                    facts.map((item, otherIndex) =>
                                                        otherIndex === index ? { content: event.target.value, source: 'user' } : item,
                                                    ),
                                                )
                                            }
                                            className="min-h-0"
                                        />
                                        <Button
                                            variant="ghost"
                                            size="icon-sm"
                                            aria-label={`Remove fact ${index + 1}`}
                                            onClick={() => setFacts(facts.filter((_, otherIndex) => otherIndex !== index))}
                                        >
                                            <X />
                                        </Button>
                                    </div>
                                ))}
                                <Button variant="outline" onClick={() => setFacts([...facts, { content: '', source: 'user' }])}>
                                    Add fact
                                </Button>
                            </div>
                        </TabsContent>
                        <TabsContent value="prompt" className="flex flex-col gap-3">
                            {!preview ? (
                                <PromptPreviewSkeleton />
                            ) : (
                                <>
                                    <p className="text-sm">
                                        <span className="text-ink-muted">Prompt: </span>
                                        <span className="font-medium">{preview.prompt_title}</span>
                                    </p>
                                    <p className="font-mono text-xs text-ink-soft">
                                        ~{preview.total_tokens.toLocaleString('en-US')} tokens · {preview.dropped_messages} old messages dropped
                                    </p>
                                    <div className="flex flex-wrap gap-1.5">
                                        {preview.sections.map((section) => (
                                            <span key={section.name} className="rounded-full bg-surface-control px-2.5 py-1 font-mono text-xs text-ink-soft">
                                                {section.name} · {section.tokens}
                                            </span>
                                        ))}
                                    </div>
                                    {(preview.lore ?? []).length > 0 && (
                                        <ul className="flex flex-col gap-1.5" aria-label="Lore">
                                            {preview.lore!.map((entry, index) => (
                                                <li key={index} className={loreRowStyle({ dropped: Boolean(entry.dropped) })}>
                                                    <span className="min-w-0 flex-1 truncate font-medium">{entry.title}</span>
                                                    <span className="max-w-[40%] truncate font-mono text-xs text-ink-muted">{entry.reason}</span>
                                                    <span className="shrink-0 font-mono text-xs text-ink-muted">
                                                        {entry.dropped
                                                            ? 'left out'
                                                            : `${entry.placement === 'chat' ? `chat · ${entry.insert_depth ?? 0}` : 'world'} · ${entry.tokens}`}
                                                    </span>
                                                </li>
                                            ))}
                                        </ul>
                                    )}
                                    {(preview.lore ?? []).some((entry) => entry.dropped) && (
                                        <p className="text-xs text-ink-muted">Left out entries did not fit the lore budget, a quarter of the context.</p>
                                    )}
                                    {(preview.scripts ?? []).length > 0 && (
                                        <ul className="flex flex-col gap-1.5" aria-label="Scripts that ran">
                                            {preview.scripts!.map((scriptReport, index) => (
                                                <li key={index} className="flex flex-col gap-1 rounded-xl bg-surface-control px-3 py-2 text-xs">
                                                    <span className="flex items-center gap-2">
                                                        <span
                                                            className={
                                                                scriptReport.error
                                                                    ? 'size-1.5 rounded-full bg-accent-pink'
                                                                    : 'size-1.5 rounded-full bg-accent-green'
                                                            }

                                                            aria-hidden
                                                        />
                                                        <span className="flex-1 font-medium text-ink">{scriptReport.name}</span>
                                                        <span className="font-mono text-ink-muted">
                                                            {scriptReport.kind === 'advanced'
                                                                ? `${scriptReport.duration_ms ?? 0} ms`
                                                                : `${scriptReport.active?.length ?? 0} active`}
                                                        </span>
                                                    </span>
                                                    {scriptReport.error && <span className="text-accent-pink">{scriptReport.error}</span>}
                                                    {scriptReport.active && scriptReport.active.length > 0 && (
                                                        <span className="text-ink-muted">{scriptReport.active.join(', ')}</span>
                                                    )}
                                                    {scriptReport.logs && scriptReport.logs.length > 0 && (
                                                        <pre className="overflow-x-auto font-mono text-ink-muted">{scriptReport.logs.join('\n')}</pre>
                                                    )}
                                                </li>
                                            ))}
                                        </ul>
                                    )}
                                    {preview.messages.map((message, index) => (
                                        <div key={index} className="rounded-xl bg-canvas p-3">
                                            <span className="font-mono text-xs text-ink-muted">{message.role}</span>
                                            <pre className="mt-1 font-mono text-xs leading-relaxed whitespace-pre-wrap text-ink-soft">{message.content}</pre>
                                        </div>
                                    ))}
                                </>
                            )}
                        </TabsContent>
                        <TabsContent value="proxy">
                            <ProxyPanel onOpenPrompts={() => pickTab('prompts')} onChange={() => setPreview(null)} />
                        </TabsContent>
                        <TabsContent value="prompts">
                            <PromptsPanel />
                        </TabsContent>
                    </div>
                </Tabs>
                {tab !== 'proxy' && tab !== 'prompts' && (
                    <div className="border-t border-hairline-soft p-4">
                        <Button size="md" className="w-full" onClick={save} disabled={saving}>
                            {saving ? 'Saving…' : 'Save'}
                        </Button>
                    </div>
                )}
            </section>
        </div>
    );
};

interface AccountPickerProps {
    id: string;
    label: string;
    onManage: () => void;
    value: number | '';
    options: { value: number | ''; label: string }[];
    empty?: string;
    onChange: (nextValue: string) => void;
}

const AccountPicker = ({ id, label, onManage, value, options, empty, onChange }: AccountPickerProps) => {
    return (
        <div className="grid grid-cols-[64px_1fr_auto] items-center gap-3">
            <Label htmlFor={`pick-${id}`}>{label}</Label>
            <label className="relative min-w-0">
                <select
                    id={`pick-${id}`}
                    value={value}
                    onChange={(event) => onChange(event.target.value)}
                    disabled={options.length === 0}
                    className="h-10 w-full appearance-none truncate rounded-full border border-hairline-soft bg-surface-control pr-9 pl-4 text-sm text-ink"
                >
                    {options.length === 0 && <option value="">{empty}</option>}
                    {options.map((option) => (
                        <option key={String(option.value)} value={option.value}>
                            {option.label}
                        </option>
                    ))}
                </select>
                <ChevronDown aria-hidden className="pointer-events-none absolute top-1/2 right-3 size-4 -translate-y-1/2 text-ink-muted" />
            </label>
            <button type="button" onClick={onManage} className="text-xs text-ink-soft underline underline-offset-4">
                Manage
            </button>
        </div>
    );
};

const PromptPreviewSkeleton = () => {
    return <div className="h-40 animate-pulse rounded-[16px] bg-surface-control" aria-busy />;
};

export { ChatSettingsSheet };
export type { SettingsTab };
