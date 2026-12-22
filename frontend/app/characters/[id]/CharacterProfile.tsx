'use client';

import Link from 'next/link';
import { useParams, useRouter } from 'next/navigation';
import { useEffect, useState } from 'react';
import { ChevronLeft, ChevronRight, Share } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { TopNav } from '@/components/layout/TopNav';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Avatar, CharacterArt } from '@/components/character/CharacterArt';
import { ScriptTile, scriptMeta } from '@/components/script/ScriptCard';
import { Markdown } from '@/components/character/Markdown';
import { api, ApiError, token } from '@/http/client';
import type { Character, ChatSummary } from '@/http/types';
import { estimateTokens } from '@/lib/utils';
import { PageSkeleton } from '@/components/layout/PageSkeleton';

const CharacterProfile = () => {
    const { id } = useParams<{ id: string }>();
    const router = useRouter();
    const [character, setC] = useState<Character | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [greeting, setGreeting] = useState(0);
    const [starting, setStarting] = useState(false);

    const [meId, setMeId] = useState<number | null>(null);
    const [latest, setLatest] = useState<ChatSummary | null>(null);

    useEffect(() => {
        api.character(id)
            .then(setC)
            .catch((failure: Error) =>
                setError(failure instanceof ApiError && (failure.status === 400 || failure.status === 404) ? 'Character not found.' : failure.message),
            );
        if (token.get()) {
            api.me()
                .then((user) => setMeId(user.id))
                .catch(() => setMeId(null));
            api.chats({ character_id: id, limit: 1 })
                .then((chats) => setLatest(chats[0] ?? null))
                .catch(() => setLatest(null));
        }
    }, [id]);

    async function start() {
        if (!character) return;
        setStarting(true);
        try {
            const chat = await api.startChat(character.id, greeting);
            router.push(`/chats/${chat.id}`);
        } catch (failure) {
            if (failure instanceof ApiError && failure.status === 401) router.push('/login');
            else setError(failure instanceof Error ? failure.message : 'Could not start chat');
            setStarting(false);
        }
    }

    if (error)
        return (
            <p role="alert" className="p-6 text-ink-soft">
                {error}
            </p>
        );
    if (!character) return <PageSkeleton />;

    const greetings = character.greetings ?? [];
    const scripts = character.scripts ?? [];
    const loreCount = scripts.reduce((left, script) => left + (script.kind === 'lorebook' ? script.entry_count : 0), 0);
    const defs = [
        { title: 'Scenario', body: character.scenario },
        { title: 'Personality', body: character.personality },
        { title: 'Example dialogue', body: character.example_dialogue },
    ];
    const total =
        estimateTokens(character.scenario) + estimateTokens(character.personality) + greetings.reduce((left, entry) => left + estimateTokens(entry.content), 0);

    return (
        <>
            <TopNav />
            <main className={latest ? 'mx-auto max-w-2xl pb-44' : 'mx-auto max-w-2xl pb-32'}>
                <div className="relative">
                    <CharacterArt name={character.name} src={character.cover_url} className="h-60 w-full rounded-none md:rounded-b-[36px]" />
                    <div className="absolute inset-x-3 top-3 flex justify-between">
                        <Button asChild variant="secondary" size="icon" aria-label="Back" className="bg-canvas/70 backdrop-blur">
                            <Link href="/explore">
                                <ChevronLeft />
                            </Link>
                        </Button>
                        <Button
                            variant="secondary"
                            size="icon"
                            aria-label="Share"
                            className="bg-canvas/70 backdrop-blur"
                            onClick={() => navigator.share?.({ url: location.href, title: character.name })}
                        >
                            <Share />
                        </Button>
                    </div>
                </div>

                <div className="-mt-12 flex flex-col gap-5 px-4">
                    <div className="relative flex flex-col gap-3">
                        <Avatar name={character.name} src={character.avatar_url} size={80} />
                        <div className="flex items-end justify-between gap-3">
                            <h1 className="display text-5xl">{character.chat_name || character.name}</h1>
                            {meId === character.creator_id && (
                                <Button asChild variant="outline" size="sm">
                                    <Link href={`/characters/${character.id}/edit`}>Edit</Link>
                                </Button>
                            )}
                        </div>
                        <p className="text-ink-soft">{character.tagline}</p>
                        <div className="flex flex-wrap gap-1.5">
                            <Badge variant={character.content_rating === 'limitless' ? 'pink' : 'green'}>
                                {character.content_rating === 'limitless' ? 'Unrestricted' : 'Limited'}
                            </Badge>
                            {character.tags.map((text) => (
                                <Badge key={text}>{text}</Badge>
                            ))}
                            {loreCount > 0 && <Badge variant="green">Lorebook · {loreCount}</Badge>}
                        </div>
                    </div>

                    <Tabs defaultValue="desc">
                        <TabsList>
                            <TabsTrigger value="desc">Description</TabsTrigger>
                            {character.definition_visible && <TabsTrigger value="def">Definition</TabsTrigger>}
                            {scripts.length > 0 && <TabsTrigger value="lore">Scripts · {scripts.length}</TabsTrigger>}
                        </TabsList>

                        <TabsContent value="desc">
                            {character.description_md ? <Markdown>{character.description_md}</Markdown> : <p className="text-ink-muted">No description yet.</p>}
                        </TabsContent>

                        <TabsContent value="def" className="flex flex-col gap-3">
                            <span className="font-mono text-xs text-ink-muted">Definition · about {total.toLocaleString('en-US')} tokens</span>
                            {defs.map((item) => (
                                <details key={item.title} className="group rounded-[20px] bg-surface-plan p-5 open:bg-surface-control">
                                    <summary className="flex cursor-pointer list-none items-center justify-between font-medium">
                                        {item.title}
                                        <span className="font-mono text-xs text-ink-muted">{estimateTokens(item.body)} tokens</span>
                                    </summary>
                                    <p className="mt-4 whitespace-pre-line text-ink-soft">{item.body || '—'}</p>
                                </details>
                            ))}
                        </TabsContent>

                        <TabsContent value="lore" className="flex flex-col gap-3">
                            <p className="text-sm text-ink-muted">Scripts that grow this character’s world, run in order before every reply.</p>
                            {scripts.map((script) => (
                                <details key={script.id} className="group rounded-[20px] bg-surface-plan p-4 open:bg-surface-control">
                                    <summary className="flex cursor-pointer list-none items-center gap-3">
                                        <ScriptTile script={script} />
                                        <span className="flex min-w-0 flex-1 flex-col">
                                            <span className="truncate font-medium">{script.name}</span>
                                            <span className="truncate font-mono text-xs text-ink-muted">{scriptMeta({ ...script, used_by: 0 })}</span>
                                        </span>
                                        {script.is_public && (
                                            <Link href={`/scripts/${script.id}`} className="text-xs text-ink-soft underline underline-offset-4">
                                                View
                                            </Link>
                                        )}
                                    </summary>
                                    <div className="mt-4 flex flex-col gap-2">
                                        {script.description && <p className="text-sm text-ink-soft">{script.description}</p>}
                                        {script.kind === 'lorebook' ? (
                                            (script.entries ?? []).map((entry, index) => (
                                                <div key={entry.id ?? index} className="flex flex-col gap-1.5 rounded-[16px] bg-surface-plan p-4">
                                                    <div className="flex items-center gap-2">
                                                        <span className="flex-1 text-sm font-medium">{entry.title}</span>
                                                        {entry.always_active && <Badge variant="ivory">Always on</Badge>}
                                                    </div>
                                                    {entry.keys.length > 0 && (
                                                        <div className="flex flex-wrap gap-1">
                                                            {entry.keys.map((key) => (
                                                                <span
                                                                    key={key}
                                                                    className="rounded-[6px] border border-hairline-soft px-1.5 font-mono text-xs text-ink-muted"
                                                                >
                                                                    {key}
                                                                </span>
                                                            ))}
                                                        </div>
                                                    )}
                                                    {entry.content ? (
                                                        <p className="text-sm text-ink-soft">{entry.content}</p>
                                                    ) : (
                                                        <p className="text-xs text-ink-muted">The creator has hidden the contents.</p>
                                                    )}
                                                </div>
                                            ))
                                        ) : script.code ? (
                                            <pre className="overflow-x-auto rounded-[16px] bg-surface-plan p-4 font-mono text-xs leading-5">{script.code}</pre>
                                        ) : (
                                            <p className="text-xs text-ink-muted">The creator has hidden the code.</p>
                                        )}
                                    </div>
                                </details>
                            ))}
                        </TabsContent>
                    </Tabs>

                    {greetings.length > 0 && (
                        <section className="flex flex-col gap-3 rounded-[24px] bg-surface-plan p-5">
                            <div className="flex items-center justify-between">
                                <h2 className="text-sm font-medium text-ink-muted">Greeting</h2>
                                {greetings.length > 1 && (
                                    <div className="flex items-center gap-2">
                                        <Button
                                            variant="secondary"
                                            size="icon-sm"
                                            aria-label="Previous greeting"
                                            onClick={() => setGreeting((greeting + greetings.length - 1) % greetings.length)}
                                        >
                                            <ChevronLeft />
                                        </Button>
                                        <span className="font-mono text-sm">
                                            {greeting + 1} / {greetings.length}
                                        </span>
                                        <Button
                                            variant="secondary"
                                            size="icon-sm"
                                            aria-label="Next greeting"
                                            onClick={() => setGreeting((greeting + 1) % greetings.length)}
                                        >
                                            <ChevronRight />
                                        </Button>
                                    </div>
                                )}
                            </div>
                            <Markdown variant="story">{greetings[greeting].content}</Markdown>
                        </section>
                    )}
                </div>

                <div className="fixed inset-x-0 bottom-0 z-20 border-t border-hairline-soft bg-canvas/90 p-4 pb-[max(1rem,env(safe-area-inset-bottom))] backdrop-blur-md">
                    <div className="mx-auto flex max-w-2xl flex-col gap-2">
                        {latest ? (
                            <>
                                <Button asChild size="md" className="w-full">
                                    <Link href={`/chats/${latest.id}`}>Continue latest chat</Link>
                                </Button>
                                <Button size="md" variant="ghost" className="w-full" onClick={start} disabled={starting}>
                                    {starting ? 'Starting…' : greetings.length > 1 ? `Start a new chat · greeting ${greeting + 1}` : 'Start a new chat'}
                                </Button>
                            </>
                        ) : (
                            <Button size="md" className="w-full" onClick={start} disabled={starting}>
                                {starting ? 'Starting…' : 'Start chat'}
                            </Button>
                        )}
                    </div>
                </div>
            </main>
        </>
    );
};

export { CharacterProfile };
