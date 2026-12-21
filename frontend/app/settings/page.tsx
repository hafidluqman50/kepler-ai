'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useEffect, useState, useSyncExternalStore } from 'react';
import { ChevronLeft, KeyRound, Loader2, Plus, RefreshCw, Zap } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { BottomNav } from '@/components/layout/BottomNav';
import { PromptsPanel } from '@/components/settings/PromptsPanel';
import { WebSearchPanel } from '@/components/settings/WebSearchPanel';
import { api, ApiError } from '@/http/client';
import type { LLMProbe, LLMProfile, LLMProfileInput } from '@/http/types';

import { cva } from 'class-variance-authority';

const noteStyle = cva('rounded-md px-4 py-3 text-sm', {
    variants: { tone: { ok: 'bg-tag-green text-accent-green', error: 'bg-tag-pink text-accent-pink', info: 'bg-surface-control text-ink-soft' } },
});

const tabStyle = cva('h-9 rounded-full px-4 text-sm font-medium', { variants: { active: { true: 'bg-primary text-on-primary', false: 'text-ink-muted' } } });
const profileRowStyle = cva('flex h-16 items-center gap-3 rounded-full pr-2 pl-4', {
    variants: { active: { true: 'bg-primary text-on-primary', false: 'hover:bg-surface-control' } },
});
const profileMetaStyle = cva('truncate font-mono text-xs', { variants: { active: { true: 'text-on-primary/70', false: 'text-ink-muted' } } });
const presetChipStyle = cva('h-8 rounded-full px-3 text-xs', {
    variants: { active: { true: 'bg-ink-bright text-on-primary', false: 'bg-surface-control text-ink-soft hover:bg-surface' } },
});
const modelChipStyle = cva('h-8 rounded-full px-3 font-mono text-xs', {
    variants: { active: { true: 'bg-ink-bright text-on-primary', false: 'bg-surface-control text-ink-soft hover:bg-surface' } },
});

type Draft = {
    id?: number;
    name: string;
    base_url: string;
    model: string;
    is_active: boolean;
    has_api_key: boolean;
    api_key_hint: string;
    keyMode: 'keep' | 'set' | 'clear';
    newKey: string;
};

const blank: Draft = {
    name: 'New proxy',
    base_url: '',
    model: '',
    is_active: false,
    has_api_key: false,
    api_key_hint: '',
    keyMode: 'set',
    newKey: '',
};

const presets = [
    { label: 'OpenRouter', url: 'https://openrouter.ai/api/v1' },
    { label: 'DeepSeek', url: 'https://api.deepseek.com/v1' },
    { label: 'OpenAI', url: 'https://api.openai.com/v1' },
    { label: 'Local Ollama', url: 'http://localhost:11434/v1' },
];

const fromProfile = (profile: LLMProfile): Draft => {
    return { ...profile, keyMode: 'keep', newKey: '' };
};

const host = (address: string) => {
    try {
        return new URL(address).host;
    } catch {
        return address;
    }
};

type Note = { tone: 'ok' | 'error' | 'info'; text: string } | null;

type Tab = 'proxy' | 'prompts' | 'tools';

const tabFromURL = (): Tab => {
    const value = typeof window !== 'undefined' ? new URLSearchParams(window.location.search).get('tab') : null;
    return value === 'prompts' || value === 'tools' ? value : 'proxy';
};
const noSubscribe = () => () => {};

export default function SettingsPage() {
    const router = useRouter();
    const [list, setList] = useState<LLMProfile[]>([]);
    const [draft, setDraft] = useState<Draft | null>(null);
    const [models, setModels] = useState<string[]>([]);
    const [busy, setBusy] = useState<'save' | 'test' | 'models' | null>(null);
    const [note, setNote] = useState<Note>(null);
    const urlTab = useSyncExternalStore(noSubscribe, tabFromURL, () => 'proxy' as Tab);
    const [picked, setPicked] = useState<Tab | null>(null);
    const tab = picked ?? urlTab;
    function pickTab(nextTab: Tab) {
        setPicked(nextTab);
        history.replaceState(null, '', nextTab === 'proxy' ? '/settings' : `/settings?tab=${nextTab}`);
    }

    function load(selectId?: number) {
        api.llmProfiles()
            .then((profiles) => {
                setList(profiles);
                const pick = profiles.find((profile) => profile.id === selectId) ?? profiles.find((profile) => profile.is_active) ?? profiles[0];
                setDraft(pick ? fromProfile(pick) : { ...blank });
            })
            .catch((error) => {
                if (error instanceof ApiError && error.status === 401) router.push('/login');
                else setNote({ tone: 'error', text: error.message });
            });
    }

    useEffect(load, []); // eslint-disable-line react-hooks/exhaustive-deps

    function set<K extends keyof Draft>(key: K, value: Draft[K]) {
        setDraft((current) => (current ? { ...current, [key]: value } : current));
    }

    function select(current: Draft) {
        setDraft(current);
        setModels([]);
        setNote(null);
    }

    function probe(current: Draft): LLMProbe {
        const result: LLMProbe = { base_url: current.base_url, model: current.model };
        if (current.keyMode === 'set') result.api_key = current.newKey;
        else if (current.keyMode === 'clear') result.api_key = '';
        else if (current.id) result.profile_id = current.id;
        return result;
    }

    async function fetchModels() {
        if (!draft) return;
        setBusy('models');
        setNote(null);
        try {
            const ids = await api.llmModels(probe(draft));
            setModels(ids);
            setNote(
                ids.length
                    ? { tone: 'info', text: `${ids.length} ${ids.length === 1 ? 'model' : 'models'} available` }
                    : { tone: 'info', text: 'The provider did not return a model list. Type the model name yourself.' },
            );
        } catch (error) {
            setNote({ tone: 'error', text: (error as Error).message });
        } finally {
            setBusy(null);
        }
    }

    async function test() {
        if (!draft) return;
        setBusy('test');
        setNote(null);
        try {
            const response = await api.testLLM(probe(draft));
            setNote({ tone: 'ok', text: `Connected · ${response.latency_ms} ms${response.reply ? ` · reply: “${response.reply}”` : ''}` });
        } catch (error) {
            setNote({ tone: 'error', text: (error as Error).message });
        } finally {
            setBusy(null);
        }
    }

    async function save() {
        if (!draft) return;
        setBusy('save');
        setNote(null);
        const input: LLMProfileInput = {
            name: draft.name,
            base_url: draft.base_url,
            model: draft.model,
            is_active: draft.is_active,
        };

        if (draft.keyMode === 'set' && draft.newKey.trim()) input.api_key = draft.newKey;
        if (draft.keyMode === 'clear') input.api_key = '';
        try {
            const saved = await api.saveLLMProfile(input, draft.id);
            load(saved.id);
            setNote({ tone: 'ok', text: 'Saved' });
        } catch (error) {
            setNote({ tone: 'error', text: (error as Error).message });
        } finally {
            setBusy(null);
        }
    }

    async function remove() {
        if (!draft?.id) return load();
        await api.deleteLLMProfile(draft.id).catch(() => undefined);
        load();
    }

    async function activate(id: number) {
        await api.activateLLMProfile(id).catch((error) => setNote({ tone: 'error', text: error.message }));
        load(id);
    }

    return (
        <main className="mx-auto flex max-w-2xl flex-col gap-6 px-4 pt-5 pb-48">
            <header className="flex items-center gap-2">
                <Button asChild variant="ghost" size="icon" aria-label="Back to profile">
                    <Link href="/personas">
                        <ChevronLeft />
                    </Link>
                </Button>
                <h1 className="display flex-1 text-5xl">Settings</h1>
                {tab === 'proxy' && (
                    <Button variant="outline" size="sm" onClick={() => select({ ...blank })}>
                        <Plus /> New
                    </Button>
                )}
            </header>

            <div role="tablist" aria-label="Settings sections" className="flex gap-1 self-start rounded-full bg-surface-control p-1">
                {(
                    [
                        ['proxy', 'Proxy'],
                        ['prompts', 'Prompts'],
                        ['tools', 'Tools'],
                    ] as const
                ).map(([value, label]) => (
                    <button key={value} role="tab" aria-selected={tab === value} onClick={() => pickTab(value)} className={tabStyle({ active: tab === value })}>
                        {label}
                    </button>
                ))}
            </div>

            {tab === 'prompts' ? (
                <PromptsPanel />
            ) : tab === 'tools' ? (
                <WebSearchPanel />
            ) : (
                <>
                    <section className="flex flex-col gap-2">
                        <h2 className="text-lg font-medium">Proxy</h2>
                        <p className="text-ink-soft">
                            Kepler does not provide a model. Connect your own OpenAI-compatible endpoint: OpenRouter, DeepSeek, a proxy such as Command Code, or
                            a local server. The active proxy is used for every chat.
                        </p>
                    </section>

                    {list.length > 0 && (
                        <div role="radiogroup" aria-label="Proxies" className="flex flex-col gap-1">
                            {list.map((profile) => {
                                const on = draft?.id === profile.id;
                                return (
                                    <div key={profile.id} className={profileRowStyle({ active: on })}>
                                        <button
                                            role="radio"
                                            aria-checked={on}
                                            onClick={() => select(fromProfile(profile))}
                                            className="flex min-w-0 flex-1 flex-col text-left"
                                        >
                                            <span className="font-medium">{profile.name}</span>
                                            <span className={profileMetaStyle({ active: on })}>
                                                {profile.model} · {host(profile.base_url)}
                                            </span>
                                        </button>
                                        {profile.is_active ? (
                                            <Badge variant="green">Active</Badge>
                                        ) : (
                                            <Button variant={on ? 'secondary' : 'ghost'} size="sm" onClick={() => activate(profile.id)}>
                                                Activate
                                            </Button>
                                        )}
                                    </div>
                                );
                            })}
                        </div>
                    )}

                    {draft && (
                        <section className="flex flex-col gap-5 rounded-[24px] bg-surface-plan p-5">
                            <h2 className="text-sm font-medium text-ink-muted">{draft.id ? 'Edit proxy' : 'New proxy'}</h2>

                            <div className="flex flex-col gap-2">
                                <Label htmlFor="ln">Proxy name</Label>
                                <Input id="ln" value={draft.name} maxLength={60} onChange={(event) => set('name', event.target.value)} />
                            </div>

                            <div className="flex flex-col gap-2">
                                <Label htmlFor="lu">Base URL</Label>
                                <Input
                                    id="lu"
                                    inputMode="url"
                                    autoComplete="off"
                                    spellCheck={false}
                                    placeholder="https://openrouter.ai/api/v1"
                                    value={draft.base_url}
                                    onChange={(event) => set('base_url', event.target.value)}
                                    className="font-mono text-sm"
                                />
                                <div className="flex flex-wrap gap-2">
                                    {presets.map((preset) => (
                                        <button
                                            key={preset.label}
                                            type="button"
                                            onClick={() => set('base_url', preset.url)}
                                            className={presetChipStyle({ active: draft.base_url === preset.url })}
                                        >
                                            {preset.label}
                                        </button>
                                    ))}
                                </div>
                                <span className="text-xs text-ink-muted">
                                    The part before <code className="font-mono">/chat/completions</code>. A full URL is trimmed automatically. Local addresses
                                    only work when the server runs in development mode.
                                </span>
                            </div>

                            <div className="flex flex-col gap-2">
                                <Label htmlFor="lk">API key</Label>
                                {draft.has_api_key && draft.keyMode === 'keep' ? (
                                    <div className="flex h-12 items-center gap-3 rounded-[12px] bg-surface-control px-4">
                                        <KeyRound className="size-4 text-ink-muted" aria-hidden />
                                        <span className="flex-1 font-mono text-sm">{draft.api_key_hint}</span>
                                        <Button variant="ghost" size="sm" onClick={() => set('keyMode', 'set')}>
                                            Replace
                                        </Button>
                                        <Button variant="ghost" size="sm" onClick={() => setDraft({ ...draft, keyMode: 'clear', newKey: '' })}>
                                            Remove
                                        </Button>
                                    </div>
                                ) : (
                                    <>
                                        <Input
                                            id="lk"
                                            type="password"
                                            autoComplete="off"
                                            spellCheck={false}
                                            className="font-mono text-sm"
                                            placeholder={draft.keyMode === 'clear' ? 'The key is removed when you save' : 'sk-…'}
                                            value={draft.newKey}
                                            onChange={(event) => setDraft({ ...draft, keyMode: 'set', newKey: event.target.value })}
                                        />
                                        {draft.has_api_key && (
                                            <button
                                                type="button"
                                                className="self-start text-xs text-ink-soft underline underline-offset-4"
                                                onClick={() => setDraft({ ...draft, keyMode: 'keep', newKey: '' })}
                                            >
                                                Cancel, keep {draft.api_key_hint}
                                            </button>
                                        )}
                                    </>
                                )}
                                <span className="text-xs text-ink-muted">
                                    Stored encrypted on the server and never shown again. Leave empty for endpoints without a key.
                                </span>
                            </div>

                            <div className="flex flex-col gap-2">
                                <div className="flex items-center justify-between">
                                    <Label htmlFor="lm">Model</Label>
                                    <Button variant="ghost" size="sm" onClick={fetchModels} disabled={busy !== null || !draft.base_url}>
                                        {busy === 'models' ? <Loader2 className="animate-spin" /> : <RefreshCw />} Fetch models
                                    </Button>
                                </div>
                                <Input
                                    id="lm"
                                    list="llm-models"
                                    autoComplete="off"
                                    spellCheck={false}
                                    placeholder="deepseek-chat"
                                    value={draft.model}
                                    onChange={(event) => set('model', event.target.value)}
                                    className="font-mono text-sm"
                                />
                                <datalist id="llm-models">
                                    {models.map((model) => (
                                        <option key={model} value={model} />
                                    ))}
                                </datalist>
                                {models.length > 0 && (
                                    <div className="no-scrollbar flex max-h-40 flex-wrap gap-2 overflow-y-auto">
                                        {models.slice(0, 60).map((model) => (
                                            <button
                                                key={model}
                                                type="button"
                                                onClick={() => set('model', model)}
                                                className={modelChipStyle({ active: draft.model === model })}
                                            >
                                                {model}
                                            </button>
                                        ))}
                                    </div>
                                )}
                            </div>

                            <p className="text-xs text-ink-muted">
                                The system prompt is no longer part of a proxy. Pick or write one in the{' '}
                                <button type="button" className="underline underline-offset-4" onClick={() => pickTab('prompts')}>
                                    Prompts
                                </button>{' '}
                                tab.
                            </p>

                            <div className="flex items-center gap-4">
                                <div className="flex flex-1 flex-col">
                                    <Label htmlFor="la">Make this the active proxy</Label>
                                    <span className="text-xs text-ink-muted">Your first proxy is active automatically.</span>
                                </div>
                                <Switch
                                    id="la"
                                    checked={draft.is_active}
                                    disabled={list.find((profile) => profile.id === draft.id)?.is_active}
                                    onCheckedChange={(value) => set('is_active', value)}
                                />
                            </div>

                            <Button variant="outline" size="md" onClick={test} disabled={busy !== null || !draft.base_url || !draft.model}>
                                {busy === 'test' ? <Loader2 className="animate-spin" /> : <Zap />} Test connection
                            </Button>
                            {note && <NoteLine note={note} />}
                        </section>
                    )}

                    {note && !draft && <NoteLine note={note} />}

                    <div className="fixed inset-x-0 bottom-16 z-20 border-t border-hairline-soft bg-canvas/90 p-4 backdrop-blur-md md:bottom-0">
                        <div className="mx-auto flex max-w-2xl gap-2">
                            <Button variant="secondary" size="md" onClick={remove} disabled={busy !== null}>
                                Remove
                            </Button>
                            <Button size="md" className="flex-1" onClick={save} disabled={busy !== null || !draft}>
                                {busy === 'save' && <Loader2 className="animate-spin" />} Save
                            </Button>
                        </div>
                    </div>
                </>
            )}
            <BottomNav />
        </main>
    );
}

const NoteLine = ({ note }: { note: NonNullable<Note> }) => {
    return (
        <p role="status" className={noteStyle({ tone: note.tone })}>
            {note.text}
        </p>
    );
};
