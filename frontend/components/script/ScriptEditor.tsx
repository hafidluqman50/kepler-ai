'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useRef, useState } from 'react';
import { ArrowLeft, BookOpen, Braces, Check, ChevronDown, Loader2, Play, Plus, Trash2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { api, ApiError } from '@/http/client';
import type { LorePlacement, Script, ScriptEntry, ScriptInput, ScriptKind, ScriptMessage, ScriptRunOutput } from '@/http/types';
import { ImageField } from '@/components/media/ImageField';
import { scriptStarter, scriptThemes, themeGradient, themeOf } from '@/lib/scripts';
import { estimateTokens } from '@/lib/utils';
import { cva } from 'class-variance-authority';

const placementOptionStyle = cva('h-10 rounded-full text-sm', {
    variants: { active: { true: 'bg-primary text-on-primary', false: 'text-ink-muted hover:text-ink' } },
});

const kindOptionStyle = cva('flex items-center gap-4 rounded-[20px] border p-4 text-left', {
    variants: { active: { true: 'border-ink bg-surface-control', false: 'border-hairline-soft hover:bg-surface-plan' } },
});
const radioDotStyle = cva('grid size-5 place-items-center rounded-full border', {
    variants: { active: { true: 'border-ink bg-ink', false: 'border-hairline-strong' } },
});
const themeSwatchStyle = cva('grid size-10 place-items-center rounded-full ring-offset-2 ring-offset-canvas', {
    variants: { selected: { true: 'ring-2 ring-ink', false: '' } },
});
const entryDotStyle = cva('size-2 shrink-0 rounded-full', { variants: { enabled: { true: 'bg-accent-green', false: 'bg-ink-muted' } } });
const entryTitleStyle = cva('flex-1 truncate font-medium', { variants: { empty: { true: 'text-ink-muted', false: '' } } });
const chevronStyle = cva('size-4 text-ink-muted transition-transform', { variants: { open: { true: 'rotate-180', false: '' } } });

type Entry = ScriptEntry & { keyText: string; open: boolean };

const toEntry = (entry: ScriptEntry, open = false): Entry => {
    return { ...entry, keys: entry.keys ?? [], keyText: (entry.keys ?? []).join(', '), open };
};

const blankEntry = (): Entry => toEntry({ title: '', keys: [], content: '', always_active: false, enabled: true, priority: 0 }, true);

const sampleChat = `char: *Mira wipes a cup.* Welcome to the Dusk Café.
user: It's pouring rain outside.`;

const parseSample = (text: string): ScriptMessage[] => {
    return text
        .split('\n')
        .map((label) => label.trim())
        .filter(Boolean)
        .map((label) => {
            const match = /^(user|char)\s*:\s*(.*)$/i.exec(label);
            return match ? { role: match[1].toLowerCase() as ScriptMessage['role'], text: match[2] } : { role: 'user', text: label };
        });
};

const ScriptEditor = ({ script }: { script?: Script }) => {
    const router = useRouter();
    const [name, setName] = useState(script?.name ?? '');
    const [kind, setKind] = useState<ScriptKind>(script?.kind ?? 'lorebook');
    const [theme, setTheme] = useState(script?.theme ?? 'purple');
    const [description, setDescription] = useState(script?.description ?? '');
    const [imageUrl, setImageUrl] = useState(script?.image_url ?? '');
    const [depth, setDepth] = useState(script?.message_depth ?? 3);
    const [isPublic, setIsPublic] = useState(script?.is_public ?? false);
    const [placement, setPlacement] = useState<LorePlacement>(script?.lore_placement ?? 'world');
    const [insertDepth, setInsertDepth] = useState(script?.insert_depth ?? 2);
    const [entries, setEntries] = useState<Entry[]>(() => (script?.entries ?? []).map((entry) => toEntry(entry)));
    const [code, setCode] = useState(script?.code || scriptStarter);
    const [busy, setBusy] = useState<'save' | 'delete' | null>(null);
    const [error, setError] = useState<string | null>(null);

    const canSave = name.trim().length > 0 && busy === null;
    const tokens = entries.reduce((left, event) => left + estimateTokens(event.content), 0);

    function updateEntry(index: number, patch: Partial<Entry>) {
        setEntries((list) => list.map((event, otherIndex) => (otherIndex === index ? { ...event, ...patch } : event)));
    }

    async function save() {
        setBusy('save');
        setError(null);
        const input: ScriptInput = {
            name,
            kind,
            theme,
            description,
            image_url: imageUrl.trim() || null,
            message_depth: depth,
            lore_placement: placement,
            insert_depth: insertDepth,
            is_public: isPublic,
            code: kind === 'advanced' ? code : '',
            entries:
                kind === 'lorebook'
                    ? entries.map((event) => ({
                          title: event.title,
                          content: event.content,
                          always_active: event.always_active,
                          enabled: event.enabled,
                          priority: event.priority,
                          keys: event.keyText
                              .split(',')
                              .map((key) => key.trim())
                              .filter(Boolean),
                      }))
                    : [],
        };

        try {
            await api.saveScript(input, script?.id);
            router.push('/scripts');
        } catch (failure) {
            if (failure instanceof ApiError && failure.status === 401) return router.push('/login');
            setError((failure as Error).message);
            setBusy(null);
        }
    }

    async function remove() {
        if (!script) return;
        setBusy('delete');
        try {
            await api.deleteScript(script.id);
            router.push('/scripts');
        } catch (failure) {
            setError((failure as Error).message);
            setBusy(null);
        }
    }

    return (
        <main className="mx-auto min-h-dvh max-w-6xl px-4 pt-5 pb-36 md:grid md:grid-cols-[220px_1fr] md:gap-12 md:px-6 md:pt-10">
            <aside className="mb-6 flex flex-col gap-6 md:mb-0">
                <h1 className="display hidden text-5xl md:block">{script ? 'Edit script' : 'New script'}</h1>
                <nav aria-label="Scripts" className="flex gap-1 md:flex-col">
                    <Button asChild variant="ghost" className="justify-start">
                        <Link href="/scripts">
                            <ArrowLeft /> Scripts
                        </Link>
                    </Button>
                    {kind === 'advanced' && (
                        <Button asChild variant="ghost" className="justify-start">
                            <Link href="#reference">
                                <BookOpen /> Reference
                            </Link>
                        </Button>
                    )}
                </nav>
            </aside>

            <div className="flex max-w-3xl flex-col gap-8">
                <header className="flex flex-col gap-2">
                    <h2 className="display text-4xl">{script ? script.name || 'Script' : 'Create a script'}</h2>
                    <p className="text-ink-soft">
                        Grow a character’s world with lorebook entries, or JavaScript for full control. One script can serve many characters.
                    </p>
                </header>

                <Field id="sn" label="Script name" required count={`${name.length}/100`}>
                    <Input id="sn" value={name} maxLength={100} onChange={(event) => setName(event.target.value)} placeholder="Name this script" />
                </Field>

                <div className="flex flex-col gap-2">
                    <span className="text-sm font-medium">Script type</span>
                    <div role="radiogroup" aria-label="Script type" className="grid gap-3 sm:grid-cols-2">
                        {(
                            [
                                ['lorebook', 'Lorebook', 'World entries that appear when their keywords come up', BookOpen],
                                ['advanced', 'Advanced', 'JavaScript for full control over the prompt', Braces],
                            ] as const
                        ).map(([value, label, hint, Icon]) => {
                            const on = kind === value;
                            return (
                                <button key={value} role="radio" aria-checked={on} onClick={() => setKind(value)} className={kindOptionStyle({ active: on })}>
                                    <span
                                        className="grid size-11 shrink-0 place-items-center rounded-[12px] text-white"
                                        style={{ background: on ? themeGradient(theme) : '#252529' }}
                                    >
                                        <Icon className="size-5" />
                                    </span>
                                    <span className="flex flex-1 flex-col gap-0.5">
                                        <span className="font-medium">{label}</span>
                                        <span className="text-sm text-ink-muted">{hint}</span>
                                    </span>
                                    <span className={radioDotStyle({ active: on })}>{on && <span className="size-2 rounded-full bg-canvas" />}</span>
                                </button>
                            );
                        })}
                    </div>
                    {script && script.kind !== kind && (
                        <p className="text-xs text-accent-pink">
                            Changing the type deletes this script’s {script.kind === 'lorebook' ? 'lorebook entries' : 'code'} when you save.
                        </p>
                    )}
                </div>

                <div className="flex flex-col gap-3">
                    <div className="flex items-center justify-between">
                        <span className="text-sm font-medium">Theme</span>
                        <span className="text-sm text-ink-muted">{themeOf(theme).label}</span>
                    </div>
                    <div role="radiogroup" aria-label="Theme" className="flex flex-wrap gap-2.5">
                        {scriptThemes.map((option) => (
                            <button
                                key={option.id}
                                role="radio"
                                aria-checked={theme === option.id}
                                aria-label={option.label}
                                onClick={() => setTheme(option.id)}
                                className={themeSwatchStyle({ selected: theme === option.id })}
                                style={{ background: themeGradient(option.id) }}
                            >
                                {theme === option.id && <Check className="size-4 text-white" />}
                            </button>
                        ))}
                    </div>
                </div>

                <Field id="sd" label="Description" optional count={`${description.length}/500`}>
                    <Textarea
                        id="sd"
                        rows={4}
                        maxLength={500}
                        value={description}
                        onChange={(event) => setDescription(event.target.value)}
                        placeholder="Describe what this script does…"
                    />
                </Field>

                <ImageField id="si" label="Image (optional)" kind="script" value={imageUrl} onChange={setImageUrl} />

                <div className="flex items-center gap-4">
                    <div className="flex flex-1 flex-col gap-1">
                        <Label htmlFor="depth">
                            Message depth <span className="text-accent-pink">*</span>
                        </Label>
                        <span className="text-sm text-ink-muted">
                            {kind === 'lorebook'
                                ? 'How many recent messages are checked for keywords, newest first. 1 to 10.'
                                : 'How many recent messages the script can read through context.chat.last_messages. 1 to 10.'}
                        </span>
                    </div>
                    <Input
                        id="depth"
                        type="number"
                        min={1}
                        max={10}
                        value={depth}
                        className="h-12 w-20 text-center text-lg"
                        onChange={(event) => setDepth(Math.min(10, Math.max(1, Number(event.target.value) || 1)))}
                    />
                </div>

                <div className="flex flex-col gap-3">
                    <div className="flex flex-col gap-1">
                        <span id="l-placement" className="text-sm font-medium">
                            Where the lore goes
                        </span>
                        <span className="text-sm text-ink-muted">
                            World info sits at the top of the prompt. In the chat puts it close to the latest messages, so the model keeps it in mind in long
                            chats.
                        </span>
                    </div>
                    <div role="radiogroup" aria-labelledby="l-placement" className="grid grid-cols-2 gap-1 rounded-full bg-surface-control p-1">
                        {(
                            [
                                ['world', 'World info'],
                                ['chat', 'In the chat'],
                            ] as const
                        ).map(([value, label]) => (
                            <button
                                key={value}
                                type="button"
                                role="radio"
                                aria-checked={placement === value}
                                onClick={() => setPlacement(value)}
                                className={placementOptionStyle({ active: placement === value })}
                            >
                                {label}
                            </button>
                        ))}
                    </div>
                    {placement === 'chat' && (
                        <div className="flex items-center gap-4">
                            <Label htmlFor="insert-depth" className="flex-1 font-normal text-ink-soft">
                                Messages from the end (0 is right before the reply)
                            </Label>
                            <Input
                                id="insert-depth"
                                type="number"
                                min={0}
                                max={10}
                                value={insertDepth}
                                className="h-12 w-20 text-center text-lg"
                                onChange={(event) => setInsertDepth(Math.min(10, Math.max(0, Number(event.target.value) || 0)))}
                            />
                        </div>
                    )}
                </div>

                <div className="flex items-center gap-4 rounded-[20px] bg-surface-plan p-4">
                    <div className="flex flex-1 flex-col gap-0.5">
                        <Label htmlFor="spub">Public</Label>
                        <span className="text-xs text-ink-muted">Other creators can see its contents and attach it to their characters.</span>
                    </div>
                    <Switch id="spub" checked={isPublic} onCheckedChange={setIsPublic} />
                </div>

                {kind === 'lorebook' ? (
                    <section className="flex flex-col gap-3">
                        <div className="flex items-end justify-between">
                            <div className="flex flex-col gap-1">
                                <h3 className="text-lg font-medium">Entries ({entries.length})</h3>
                                <p className="text-sm text-ink-muted">
                                    Lore is world knowledge the model reads when the story mentions it. Keywords match whole words, and an active entry can
                                    bring in entries whose keywords it mentions. Higher priority goes first.
                                </p>
                                <p className="text-sm text-ink-muted">
                                    Put the core rules, such as how the power system works, in a few short always-active entries, and details such as each
                                    technique, clan or place behind keywords. Writing rules belong in your prompt.
                                </p>
                            </div>
                            <span className="shrink-0 font-mono text-xs text-ink-muted">{tokens} tokens</span>
                        </div>
                        {entries.map((event, index) => (
                            <div key={index} className="overflow-hidden rounded-[20px] bg-surface-plan">
                                <button
                                    className="flex w-full items-center gap-3 p-4 text-left"
                                    aria-expanded={event.open}
                                    onClick={() => updateEntry(index, { open: !event.open })}
                                >
                                    <span className={entryDotStyle({ enabled: event.enabled })} aria-hidden />
                                    <span className={entryTitleStyle({ empty: !event.title })}>{event.title || `Entry ${index + 1}`}</span>
                                    {event.always_active && <Badge variant="ivory">Always on</Badge>}
                                    {event.priority !== 0 && <span className="font-mono text-xs text-ink-muted">P{event.priority}</span>}
                                    <ChevronDown className={chevronStyle({ open: event.open })} />
                                </button>
                                {event.open && (
                                    <div className="flex flex-col gap-3 border-t border-hairline-soft p-4">
                                        <Input
                                            aria-label="Entry title"
                                            value={event.title}
                                            maxLength={120}
                                            onChange={(inputEvent) => updateEntry(index, { title: inputEvent.target.value })}
                                            placeholder="Entry title, e.g. Dusk Mountain"
                                        />
                                        <Input
                                            aria-label="Keywords"
                                            value={event.keyText}
                                            onChange={(inputEvent) => updateEntry(index, { keyText: inputEvent.target.value })}
                                            placeholder="keywords, separated by commas"
                                            className="font-mono text-sm"
                                            disabled={event.always_active}
                                        />
                                        <Textarea
                                            aria-label="Entry content"
                                            rows={4}
                                            value={event.content}
                                            maxLength={8000}
                                            onChange={(inputEvent) => updateEntry(index, { content: inputEvent.target.value })}
                                            placeholder="What the AI should know when this topic comes up."
                                        />
                                        <div className="flex flex-wrap items-center gap-x-5 gap-y-3 text-sm">
                                            <label className="flex items-center gap-2">
                                                <Switch
                                                    checked={event.always_active}
                                                    onCheckedChange={(value) => updateEntry(index, { always_active: value })}
                                                />{' '}
                                                Always on
                                            </label>
                                            <label className="flex items-center gap-2">
                                                <Switch checked={event.enabled} onCheckedChange={(value) => updateEntry(index, { enabled: value })} /> Enabled
                                            </label>
                                            <label className="flex items-center gap-2">
                                                Priority
                                                <Input
                                                    type="number"
                                                    min={-100}
                                                    max={100}
                                                    value={event.priority}
                                                    className="h-9 w-20"
                                                    onChange={(inputEvent) =>
                                                        updateEntry(index, { priority: Math.max(-100, Math.min(100, Number(inputEvent.target.value) || 0)) })
                                                    }
                                                />
                                            </label>
                                            <span className="flex-1" />
                                            <span className="font-mono text-xs text-ink-muted">{estimateTokens(event.content)} tokens</span>
                                            <Button
                                                variant="ghost"
                                                size="icon-sm"
                                                aria-label="Delete entry"
                                                onClick={() => setEntries((label) => label.filter((_, otherIndex) => otherIndex !== index))}
                                            >
                                                <Trash2 />
                                            </Button>
                                        </div>
                                    </div>
                                )}
                            </div>
                        ))}
                        <Button
                            variant="outline"
                            size="md"
                            onClick={() => setEntries((label) => [...label.map((item) => ({ ...item, open: false })), blankEntry()])}
                        >
                            <Plus /> Add entry
                        </Button>
                    </section>
                ) : (
                    <AdvancedSection code={code} setCode={setCode} depth={depth} />
                )}

                {error && (
                    <p role="alert" className="rounded-md bg-tag-pink px-4 py-3 text-sm text-accent-pink">
                        {error}
                    </p>
                )}
            </div>

            <footer className="fixed inset-x-0 bottom-0 z-20 border-t border-hairline-soft bg-canvas/90 backdrop-blur-md">
                <div className="mx-auto flex max-w-6xl justify-end gap-2 p-4 pb-[max(1rem,env(safe-area-inset-bottom))] md:px-6">
                    {script && (
                        <Button variant="secondary" size="md" onClick={remove} disabled={busy !== null}>
                            {busy === 'delete' ? 'Deleting…' : 'Delete'}
                        </Button>
                    )}
                    <Button size="md" onClick={save} disabled={!canSave} className="flex-1 md:flex-none">
                        {busy === 'save' && <Loader2 className="animate-spin" />} {script ? 'Save changes' : 'Create script'}
                    </Button>
                </div>
            </footer>
        </main>
    );
};

const AdvancedSection = ({ code, setCode, depth }: { code: string; setCode: (value: string) => void; depth: number }) => {
    const textareaRef = useRef<HTMLTextAreaElement>(null);
    const [sample, setSample] = useState(sampleChat);
    const [personality, setPersonality] = useState('Warm, a little mischievous.');
    const [scenario, setScenario] = useState('A coffee shop that only appears when it rains.');
    const [running, setRunning] = useState(false);
    const [output, setOut] = useState<ScriptRunOutput | null>(null);
    const [runError, setRunError] = useState<string | null>(null);

    function onKeyDown(event: React.KeyboardEvent<HTMLTextAreaElement>) {
        if (event.key !== 'Tab') return;
        event.preventDefault();
        const element = event.currentTarget;
        const { selectionStart: s, selectionEnd: end } = element;
        setCode(code.slice(0, s) + '  ' + code.slice(end));
        requestAnimationFrame(() => element.setSelectionRange(s + 2, s + 2));
    }

    async function run() {
        setRunning(true);
        setRunError(null);
        try {
            setOut(
                await api.runScript({ code, message_depth: depth, char_name: 'Mira', user_name: 'Raka', personality, scenario, messages: parseSample(sample) }),
            );
        } catch (error) {
            setRunError((error as Error).message);
            setOut(null);
        } finally {
            setRunning(false);
        }
    }

    const lines = code.split('\n').length;
    return (
        <section className="flex flex-col gap-6">
            <div className="flex flex-col gap-2">
                <div className="flex items-center justify-between">
                    <Label htmlFor="code">Code</Label>
                    <span className="font-mono text-xs text-ink-muted">{new Blob([code]).size.toLocaleString('en-US')} / 20,000 bytes</span>
                </div>
                <div className="flex overflow-hidden rounded-[20px] border border-hairline-soft bg-surface-plan">
                    <pre aria-hidden className="select-none border-r border-hairline-soft px-3 py-4 text-right font-mono text-xs leading-6 text-ink-muted">
                        {Array.from({ length: lines }, (_, index) => index + 1).join('\n')}
                    </pre>
                    <textarea
                        id="code"
                        ref={textareaRef}
                        value={code}
                        onChange={(event) => setCode(event.target.value)}
                        onKeyDown={onKeyDown}
                        spellCheck={false}
                        autoCapitalize="off"
                        autoComplete="off"
                        rows={Math.max(14, lines + 1)}
                        wrap="off"
                        className="block w-full resize-none overflow-x-auto bg-transparent p-4 font-mono text-[13px] leading-6 outline-none"
                    />
                </div>
                <span className="text-xs text-ink-muted">
                    Runs on the server before every reply, in a sandbox with no network or files and a 150 ms time limit. If the script fails, the reply still
                    goes out without its changes.
                </span>
            </div>

            <div className="flex flex-col gap-4 rounded-[24px] bg-surface-plan p-5">
                <div className="flex items-center justify-between">
                    <h3 className="font-medium">Try it</h3>
                    <Button size="sm" onClick={run} disabled={running}>
                        {running ? <Loader2 className="animate-spin" /> : <Play />} Run
                    </Button>
                </div>
                <div className="flex flex-col gap-2">
                    <Label htmlFor="sample">Sample chat</Label>
                    <Textarea id="sample" rows={3} value={sample} onChange={(event) => setSample(event.target.value)} className="font-mono text-sm" />
                    <span className="text-xs text-ink-muted">
                        One message per line, starting with <code className="font-mono">user:</code> or <code className="font-mono">char:</code>. Only the last{' '}
                        {depth} messages reach the script.
                    </span>
                </div>
                <div className="grid gap-3 sm:grid-cols-2">
                    <div className="flex flex-col gap-2">
                        <Label htmlFor="sp">Personality</Label>
                        <Input id="sp" value={personality} onChange={(event) => setPersonality(event.target.value)} />
                    </div>
                    <div className="flex flex-col gap-2">
                        <Label htmlFor="ss">Scenario</Label>
                        <Input id="ss" value={scenario} onChange={(event) => setScenario(event.target.value)} />
                    </div>
                </div>
                {runError && (
                    <p role="alert" className="rounded-md bg-tag-pink px-4 py-3 text-sm text-accent-pink">
                        {runError}
                    </p>
                )}
                {output && (
                    <div role="status" className="flex flex-col gap-3 border-t border-hairline-soft pt-4 text-sm">
                        {output.error ? (
                            <p className="rounded-md bg-tag-pink px-4 py-3 text-accent-pink">{output.error}</p>
                        ) : (
                            <p className="text-accent-green">Berhasil · {output.duration_ms} ms</p>
                        )}
                        {!output.error && <Result label="Personality" value={output.personality} changed={output.personality !== personality} />}
                        {!output.error && <Result label="Scenario" value={output.scenario} changed={output.scenario !== scenario} />}
                        {(output.world_info ?? []).length > 0 && (
                            <div className="flex flex-col gap-1">
                                <span className="text-ink-muted">World info added</span>
                                {output.world_info!.map((width, index) => (
                                    <p key={index} className="rounded-md bg-surface-control px-3 py-2">
                                        {width}
                                    </p>
                                ))}
                            </div>
                        )}
                        {(output.logs ?? []).length > 0 && (
                            <div className="flex flex-col gap-1">
                                <span className="text-ink-muted">console.log</span>
                                <pre className="overflow-x-auto rounded-md bg-surface-control px-3 py-2 font-mono text-xs">{output.logs!.join('\n')}</pre>
                            </div>
                        )}
                    </div>
                )}
            </div>

            <details id="reference" className="rounded-[24px] bg-surface-plan p-5" open>
                <summary className="cursor-pointer font-medium">API reference</summary>
                <dl className="mt-4 grid gap-3 text-sm">
                    {[
                        ['context.chat.last_message', "Text of the newest message (usually the user's)."],
                        ['context.chat.last_messages', 'The latest messages up to message depth, oldest first: { role: "user" | "char", text }.'],
                        ['context.chat.message_count', 'Number of messages in this chat.'],
                        ['context.character.name', "The character's name ({{char}})."],
                        ['context.character.personality', 'Personality. Changes apply to this reply only.'],
                        ['context.character.scenario', 'Scenario. Changes apply to this reply only.'],
                        ['context.user.name', "The user's persona name ({{user}})."],
                        ['context.world_info.push(text)', 'Adds world info (up to 20 items, 4,000 characters each).'],
                        ['console.log(...)', 'Notes shown in Try it and the prompt preview.'],
                    ].map(([key, value]) => (
                        <div key={key} className="grid gap-1 sm:grid-cols-[260px_1fr]">
                            <dt className="font-mono text-xs text-ink">{key}</dt>
                            <dd className="text-ink-muted">{value}</dd>
                        </div>
                    ))}
                </dl>
                <p className="mt-4 text-xs text-ink-muted">
                    Scripts run in the order they are attached to the character; each one sees the changes made by the ones before it. No fetch, require,
                    setTimeout or file access.
                </p>
            </details>
        </section>
    );
};

const Result = ({ label, value, changed }: { label: string; value: string; changed: boolean }) => {
    return (
        <div className="flex flex-col gap-1">
            <span className="flex items-center gap-2 text-ink-muted">
                {label} {changed ? <Badge variant="green">changed</Badge> : <span className="text-xs">unchanged</span>}
            </span>
            {changed && <p className="whitespace-pre-line rounded-md bg-surface-control px-3 py-2">{value}</p>}
        </div>
    );
};

interface FieldProps {
    id: string;
    label: string;
    required?: boolean;
    optional?: boolean;
    count?: string;
    hint?: string;
    children: React.ReactNode;
}

const Field = ({ id, label, required, optional, count, hint, children }: FieldProps) => {
    return (
        <div className="flex flex-col gap-2">
            <div className="flex items-center justify-between">
                <Label htmlFor={id}>
                    {label}
                    {required && <span className="text-accent-pink"> *</span>}
                    {optional && <span className="font-normal text-ink-muted"> (optional)</span>}
                </Label>
                {count && <span className="font-mono text-xs text-ink-muted">{count}</span>}
            </div>
            {children}
            {hint && <span className="text-xs text-ink-muted">{hint}</span>}
        </div>
    );
};

export { ScriptEditor };
