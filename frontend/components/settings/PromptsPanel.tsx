'use client';

import { useEffect, useState } from 'react';
import { Check, Loader2, Plus } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { api } from '@/http/client';
import type { Prompt } from '@/http/types';
import { estimateTokens } from '@/lib/utils';
import { cva } from 'class-variance-authority';

const noteStyle = cva('rounded-md px-4 py-3 text-sm', { variants: { ok: { true: 'bg-tag-green text-accent-green', false: 'bg-tag-pink text-accent-pink' } } });
const rowStyle = cva('flex min-h-16 items-center gap-3 rounded-[20px] pr-2 pl-4', {
    variants: { selected: { true: 'bg-surface-control', false: 'hover:bg-surface-plan' } },
});

type Draft = { id?: number; title: string; content: string };

const blank: Draft = { title: '', content: '' };

const PromptsPanel = () => {
    const [list, setList] = useState<Prompt[] | null>(null);
    const [draft, setDraft] = useState<Draft | null>(null);
    const [busy, setBusy] = useState<'save' | 'delete' | 'use' | null>(null);
    const [note, setNote] = useState<{ ok: boolean; text: string } | null>(null);

    async function load(selectId?: number) {
        try {
            const prompts = await api.prompts();
            setList(prompts);
            const pick = prompts.find((prompt) => prompt.id === selectId);
            if (pick) setDraft({ id: pick.id, title: pick.title, content: pick.content });
        } catch (error) {
            setNote({ ok: false, text: (error as Error).message });
            setList([]);
        }
    }

    useEffect(() => {
        api.prompts()
            .then(setList)
            .catch((error: Error) => {
                setNote({ ok: false, text: error.message });
                setList([]);
            });
    }, []);

    const active = list?.find((prompt) => prompt.is_active) ?? null;

    async function use(id: number | null) {
        setBusy('use');
        setNote(null);
        try {
            await api.setActivePrompt(id);
            await load(draft?.id);
        } catch (error) {
            setNote({ ok: false, text: (error as Error).message });
        } finally {
            setBusy(null);
        }
    }

    async function save() {
        if (!draft) return;
        setBusy('save');
        setNote(null);
        try {
            const input = {
                title: draft.title,
                content: draft.content,
                is_active: draft.id ? !!list?.find((prompt) => prompt.id === draft.id)?.is_active : list?.length === 0,
            };

            const saved = draft.id ? await api.updatePrompt(draft.id, input) : await api.createPrompt(input);
            setNote({ ok: true, text: 'Saved' });
            await load(saved.id);
        } catch (error) {
            setNote({ ok: false, text: (error as Error).message });
        } finally {
            setBusy(null);
        }
    }

    async function remove() {
        if (!draft?.id) return setDraft(null);
        if (!confirm(`Delete “${draft.title}”?`)) return;
        setBusy('delete');
        try {
            await api.deletePrompt(draft.id);
            setDraft(null);
            await load();
        } catch (error) {
            setNote({ ok: false, text: (error as Error).message });
        } finally {
            setBusy(null);
        }
    }

    return (
        <div className="flex flex-col gap-6">
            <section className="flex flex-col gap-2">
                <div className="flex items-center gap-2">
                    <h2 className="flex-1 text-lg font-medium">Prompts</h2>
                    <Button
                        variant="outline"
                        size="sm"
                        onClick={() => {
                            setDraft({ ...blank });
                            setNote(null);
                        }}
                    >
                        <Plus /> New prompt
                    </Button>
                </div>
                <p className="text-ink-soft">
                    The system prompt sits at the top of every request. Keep several and pick one by its title; the active prompt is used in all your chats,
                    with any proxy.
                </p>
            </section>

            <div role="radiogroup" aria-label="Active prompt" className="flex flex-col gap-1">
                <Row
                    title="Kepler default"
                    meta="Stay in character, actions in *italics*, never write for {{user}}."
                    active={list !== null && !active}
                    selected={false}
                    onSelect={() => setDraft(null)}
                    onUse={() => use(null)}
                    busy={busy === 'use'}
                />
                {list === null ? (
                    <PromptListSkeleton />
                ) : (
                    list.map((prompt) => (
                        <Row
                            key={prompt.id}
                            title={prompt.title}
                            meta={`${estimateTokens(prompt.content).toLocaleString('en-US')} tokens`}
                            active={prompt.is_active}
                            selected={draft?.id === prompt.id}
                            onSelect={() => {
                                setDraft({ id: prompt.id, title: prompt.title, content: prompt.content });
                                setNote(null);
                            }}
                            onUse={() => use(prompt.id)}
                            busy={busy === 'use'}
                        />
                    ))
                )}
            </div>

            {draft && (
                <section className="flex flex-col gap-5 rounded-[24px] bg-surface-plan p-5">
                    <h3 className="text-sm font-medium text-ink-muted">{draft.id ? 'Edit prompt' : 'New prompt'}</h3>
                    <div className="flex flex-col gap-2">
                        <div className="flex items-center justify-between">
                            <Label htmlFor="pt">Title</Label>
                            <span className="font-mono text-xs text-ink-muted">{draft.title.length}/80</span>
                        </div>
                        <Input
                            id="pt"
                            value={draft.title}
                            maxLength={80}
                            placeholder="e.g. Uchiha combat narrator"
                            onChange={(event) => setDraft({ ...draft, title: event.target.value })}
                        />
                    </div>
                    <div className="flex flex-col gap-2">
                        <div className="flex items-center justify-between">
                            <Label htmlFor="pc">Prompt</Label>
                            <span className="font-mono text-xs text-ink-muted">{estimateTokens(draft.content).toLocaleString('en-US')} tokens</span>
                        </div>
                        <Textarea
                            id="pc"
                            rows={14}
                            value={draft.content}
                            maxLength={20000}
                            className="font-mono text-sm leading-relaxed"
                            placeholder="You are {{char}} in an ongoing story with {{user}}…"
                            onChange={(event) => setDraft({ ...draft, content: event.target.value })}
                        />
                        <span className="text-xs text-ink-muted">
                            Supports {'{{char}}'} and {'{{user}}'}. Up to 20,000 characters.
                        </span>
                    </div>
                    {note && (
                        <p role="status" className={noteStyle({ ok: note.ok })}>
                            {note.text}
                        </p>
                    )}
                    <div className="flex gap-2">
                        <Button variant="secondary" size="md" onClick={remove} disabled={busy !== null}>
                            {draft.id ? 'Delete' : 'Cancel'}
                        </Button>
                        <Button size="md" className="flex-1" onClick={save} disabled={busy !== null || !draft.title.trim() || !draft.content.trim()}>
                            {busy === 'save' && <Loader2 className="animate-spin" />} Save
                        </Button>
                    </div>
                </section>
            )}
            {note && !draft && (
                <p role="status" className="rounded-md bg-tag-pink px-4 py-3 text-sm text-accent-pink">
                    {note.text}
                </p>
            )}
        </div>
    );
};

interface RowProps {
    title: string;
    meta: string;
    active: boolean;
    selected: boolean;
    onSelect: () => void;
    onUse: () => void;
    busy: boolean;
}

const Row = ({ title, meta, active, selected, onSelect, onUse, busy }: RowProps) => {
    return (
        <div className={rowStyle({ selected: selected })}>
            <button role="radio" aria-checked={active} onClick={onSelect} className="flex min-w-0 flex-1 flex-col py-2 text-left">
                <span className="truncate font-medium">{title}</span>
                <span className="truncate text-xs text-ink-muted">{meta}</span>
            </button>
            {active ? (
                <Badge variant="green">
                    <Check className="size-3" aria-hidden /> In use
                </Badge>
            ) : (
                <Button variant="ghost" size="sm" onClick={onUse} disabled={busy}>
                    Use
                </Button>
            )}
        </div>
    );
};

const PromptListSkeleton = () => {
    return <div className="h-16 animate-pulse rounded-[20px] bg-surface-plan" />;
};

export { PromptsPanel };
