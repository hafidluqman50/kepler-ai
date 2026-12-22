'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useEffect, useState, useSyncExternalStore } from 'react';
import { Braces, LogOut, Plus, Settings } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { TopNav } from '@/components/layout/TopNav';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { BottomNav } from '@/components/layout/BottomNav';
import { Avatar } from '@/components/character/CharacterArt';
import { ImageField } from '@/components/media/ImageField';
import { signOut } from '@/lib/session';
import { api, ApiError } from '@/http/client';
import type { Persona } from '@/http/types';
import { estimateTokens } from '@/lib/utils';
import { cva } from 'class-variance-authority';

const personaRowStyle = cva('flex h-16 items-center gap-3 rounded-full px-3 text-left', {
    variants: { active: { true: 'bg-primary text-on-primary', false: 'hover:bg-surface-control' } },
});
const personaMetaStyle = cva('truncate text-sm', { variants: { active: { true: 'text-on-primary/70', false: 'text-ink-muted' } } });

type Draft = Omit<Persona, 'id'> & { id?: number };
const blank: Draft = { name: 'New persona', description: '', avatar_url: null, is_default: false };

const isWelcome = () => {
    return typeof window !== 'undefined' && new URLSearchParams(window.location.search).has('welcome');
};

export default function PersonasPage() {
    const router = useRouter();
    const [list, setList] = useState<Persona[]>([]);
    const [draft, setDraft] = useState<Draft | null>(null);
    const [status, setStatus] = useState<string | null>(null);
    const welcome = useSyncExternalStore(
        () => () => {},
        isWelcome,
        () => false,
    );

    function load(selectId?: number) {
        api.personas()
            .then((personas) => {
                setList(personas);
                const pick = personas.find((persona) => persona.id === selectId) ?? personas.find((persona) => persona.is_default) ?? personas[0];
                setDraft(pick ? { ...pick } : { ...blank });
            })
            .catch((error) => {
                if (error instanceof ApiError && error.status === 401) router.push('/login');
                else setStatus(error.message);
            });
    }

    useEffect(load, []); // eslint-disable-line react-hooks/exhaustive-deps

    async function save() {
        if (!draft) return;
        try {
            await api.savePersona({ name: draft.name, description: draft.description, avatar_url: draft.avatar_url, is_default: draft.is_default }, draft.id);
            setStatus('Saved');
            router.push('/explore');
        } catch (error) {
            setStatus(error instanceof Error ? error.message : 'Could not save');
        }
    }

    async function remove() {
        if (!draft?.id) return setDraft(null);
        await api.deletePersona(draft.id).catch(() => undefined);
        load();
    }

    return (
        <>
            <TopNav />
            <main className="mx-auto flex max-w-2xl flex-col gap-6 px-4 pt-5 pb-48">
                <header className="flex items-center justify-between">
                    <h1 className="display text-5xl">Your personas</h1>
                    <div className="flex gap-2">
                        <Button asChild variant="ghost" size="icon" aria-label="My scripts" className="md:hidden">
                            <Link href="/scripts">
                                <Braces />
                            </Link>
                        </Button>
                        <Button asChild variant="ghost" size="icon" aria-label="Proxy and prompts" className="md:hidden">
                            <Link href="/settings">
                                <Settings />
                            </Link>
                        </Button>
                        <Button
                            variant="ghost"
                            size="icon"
                            aria-label="Sign out"
                            onClick={() => {
                                signOut();
                                router.replace('/');
                            }}
                        >
                            <LogOut />
                        </Button>
                        <Button variant="outline" size="sm" onClick={() => setDraft({ ...blank })}>
                            <Plus /> New
                        </Button>
                    </div>
                </header>
                {welcome && (
                    <div className="flex items-center gap-3 rounded-[20px] bg-surface-plan p-4">
                        <p className="flex-1 text-sm text-ink-soft">Your account is ready. Set up your persona now, or skip and do it later from Profile.</p>
                        <Button asChild variant="ghost" size="sm">
                            <Link href="/explore">Skip</Link>
                        </Button>
                    </div>
                )}
                <p className="text-ink-soft">A persona is who you are in the story. Characters read this description to know who they are talking to.</p>

                <div role="radiogroup" aria-label="Choose a persona" className="flex flex-col gap-1">
                    {list.map((persona) => {
                        const on = draft?.id === persona.id;
                        return (
                            <button
                                key={persona.id}
                                role="radio"
                                aria-checked={on}
                                onClick={() => setDraft({ ...persona })}
                                className={personaRowStyle({ active: on })}
                            >
                                <Avatar name={persona.name} src={persona.avatar_url} size={40} />
                                <span className="flex min-w-0 flex-1 flex-col">
                                    <span className="font-medium">{persona.name}</span>
                                    <span className={personaMetaStyle({ active: on })}>{persona.description || 'No description yet'}</span>
                                </span>
                                {persona.is_default && <Badge variant={on ? 'default' : 'outline'}>Default</Badge>}
                            </button>
                        );
                    })}
                </div>

                {draft && (
                    <section className="flex flex-col gap-5 rounded-[24px] bg-surface-plan p-5">
                        <div className="flex items-center justify-between">
                            <h2 className="text-sm font-medium text-ink-muted">{draft.id ? 'Edit persona' : 'New persona'}</h2>
                            <span className="font-mono text-xs text-ink-muted">{estimateTokens(draft.name + draft.description)} tokens</span>
                        </div>
                        <div className="flex flex-col gap-2">
                            <Label htmlFor="pn">Name</Label>
                            <Input id="pn" value={draft.name} onChange={(event) => setDraft({ ...draft, name: event.target.value })} maxLength={60} />
                        </div>
                        <ImageField
                            id="pa"
                            label="Avatar"
                            kind="persona"
                            shape="round"
                            value={draft.avatar_url ?? ''}
                            onChange={(value) => setDraft({ ...draft, avatar_url: value || null })}
                        />
                        <div className="flex flex-col gap-2">
                            <Label htmlFor="pd">About you</Label>
                            <Textarea
                                id="pd"
                                rows={6}
                                value={draft.description}
                                onChange={(event) => setDraft({ ...draft, description: event.target.value })}
                                placeholder="Looks, personality, background, and anything characters should know."
                            />
                            <span className="text-xs text-ink-muted">
                                Added to the prompt as “About {draft.name || 'you'}”. This name replaces {'{{user}}'}.
                            </span>
                        </div>
                        <div className="flex items-center gap-4">
                            <div className="flex flex-1 flex-col">
                                <Label htmlFor="def">Make default</Label>
                                <span className="text-xs text-ink-muted">Used automatically when you start a new chat.</span>
                            </div>
                            <Switch id="def" checked={draft.is_default} onCheckedChange={(value) => setDraft({ ...draft, is_default: value })} />
                        </div>
                    </section>
                )}
                {status && (
                    <p role="status" className="text-sm text-ink-soft">
                        {status}
                    </p>
                )}

                <div className="fixed inset-x-0 bottom-16 z-20 border-t border-hairline-soft bg-canvas/90 p-4 backdrop-blur-md md:bottom-0">
                    <div className="mx-auto flex max-w-2xl gap-2">
                        <Button variant="secondary" size="md" onClick={remove}>
                            Delete
                        </Button>
                        <Button size="md" className="flex-1" onClick={save}>
                            Save
                        </Button>
                    </div>
                </div>
                <BottomNav />
            </main>
        </>
    );
}
