'use client';

import Link from 'next/link';
import { useEffect, useMemo, useState, useSyncExternalStore } from 'react';
import { Loader2, Plus, Search, X } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { TopNav } from '@/components/layout/TopNav';
import { Badge } from '@/components/ui/badge';
import { BottomNav } from '@/components/layout/BottomNav';
import { CharacterArt } from '@/components/character/CharacterArt';
import { ChatCard } from '@/components/chat/ChatCard';
import { api, token } from '@/http/client';
import type { Character, ChatSummary, TagCount } from '@/http/types';

import { cva } from 'class-variance-authority';

const recentCardStyle = cva('w-72 shrink-0 snap-start lg:w-auto', { variants: { wideOnly: { true: 'lg:hidden 2xl:flex', false: '' } } });
const tagStyle = cva('', { variants: { selected: { true: 'bg-primary text-on-primary', false: '' } } });

const characterGridStyle = 'grid grid-cols-2 gap-x-3 gap-y-5 md:grid-cols-[repeat(auto-fill,minmax(190px,1fr))] md:gap-x-5 md:gap-y-8';

const PAGE = 24;
const MAX_TAGS = 10;

type Filter = { q: string; tags: string[] };

const parseFilter = (search: string): Filter => {
    const params = new URLSearchParams(search);
    const tags = (params.get('tags') ?? '')
        .split(',')
        .map((text) => text.trim())
        .filter(Boolean)
        .slice(0, MAX_TAGS);
    return { q: params.get('q') ?? '', tags };
};

const filterURL = (filter: Filter) => {
    const params = new URLSearchParams();
    if (filter.q.trim()) params.set('q', filter.q.trim());
    if (filter.tags.length) params.set('tags', filter.tags.join(','));
    const queryString = params.toString();
    return queryString ? `/explore?${queryString}` : '/explore';
};

const same = (left: string, right: string) => left.toLowerCase() === right.toLowerCase();
const noSubscribe = () => () => {};

export default function ExplorePage() {
    const search = useSyncExternalStore(
        noSubscribe,
        () => window.location.search,
        () => '',
    );
    const fromURL = useMemo(() => parseFilter(search), [search]);
    const [edited, setEdited] = useState<Filter | null>(null);
    const filter = edited ?? fromURL;

    const [items, setItems] = useState<Character[] | null>(null);
    const [hasMore, setHasMore] = useState(false);
    const [loadingMore, setLoadingMore] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [tags, setTags] = useState<TagCount[]>([]);
    const [recent, setRecent] = useState<ChatSummary[]>([]);

    useEffect(() => {
        if (token.get())
            api.chats({ limit: 6 })
                .then(setRecent)
                .catch(() => setRecent([]));
        api.publicTags()
            .then((tagCounts) => setTags(tagCounts ?? []))
            .catch(() => setTags([]));
    }, []);

    const key = `${filter.q.trim()}|${filter.tags.join(',')}`;
    useEffect(() => {
        const timer = setTimeout(() => {
            api.characters({ q: filter.q.trim(), tags: filter.tags, limit: PAGE })
                .then((characters) => {
                    const list = characters ?? [];
                    setItems(list);
                    setHasMore(list.length === PAGE);
                    setError(null);
                })
                .catch((failure: Error) => setError(failure.message));
        }, 250);
        return () => clearTimeout(timer);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [key]);

    function update(next: Filter) {
        setEdited(next);
        history.replaceState(null, '', filterURL(next));
    }

    function toggleTag(tag: string) {
        const on = filter.tags.some((text) => same(text, tag));
        if (!on && filter.tags.length >= MAX_TAGS) return;
        update({ ...filter, tags: on ? filter.tags.filter((text) => !same(text, tag)) : [...filter.tags, tag] });
    }

    async function loadMore() {
        if (!items) return;
        setLoadingMore(true);
        try {
            const more = (await api.characters({ q: filter.q.trim(), tags: filter.tags, limit: PAGE, offset: items.length })) ?? [];
            setItems([...items, ...more]);
            setHasMore(more.length === PAGE);
        } catch (failure) {
            setError((failure as Error).message);
        } finally {
            setLoadingMore(false);
        }
    }

    const otherTags = tags.filter((tagCount) => !filter.tags.some((text) => same(text, tagCount.tag)));
    const filtering = filter.q.trim() !== '' || filter.tags.length > 0;

    return (
        <>
            <TopNav />
            <main className="px-5 pb-28 md:px-8 xl:px-12 2xl:px-16">
                <header className="flex flex-col gap-4 pt-5 pb-6 md:pt-8">
                    <div className="flex flex-wrap items-center justify-between gap-x-8 gap-y-4">
                        <h1 className="display text-5xl">Explore</h1>
                        <label className="relative order-last block w-full lg:order-none lg:w-auto lg:max-w-2xl lg:flex-1">
                            <span className="sr-only">Search characters</span>
                            <Search aria-hidden className="absolute top-1/2 left-4 size-4 -translate-y-1/2 text-ink-muted" />
                            <input
                                type="search"
                                value={filter.q}
                                onChange={(event) => update({ ...filter, q: event.target.value })}
                                onKeyDown={(event) => {
                                    const value = filter.q.trim();
                                    if (event.key === 'Enter' && value.startsWith('#') && value.length > 1) {
                                        event.preventDefault();
                                        const tag = value.slice(1).trim();
                                        const known = tags.find((tagCount) => same(tagCount.tag, tag))?.tag ?? tag;
                                        if (!filter.tags.some((text) => same(text, known)) && filter.tags.length < MAX_TAGS) {
                                            update({ q: '', tags: [...filter.tags, known] });
                                        } else update({ ...filter, q: '' });
                                    }
                                }}
                                placeholder="Search characters, #tags or @creator"
                                className="h-12 w-full rounded-full border border-hairline-soft bg-surface-control pr-4 pl-11 text-base outline-none placeholder:text-ink-muted/70 focus-visible:border-ink-soft"
                            />
                        </label>
                        <Button asChild variant="create" size="sm" className="md:hidden">
                            <Link href="/characters/new">
                                <Plus aria-hidden /> Create
                            </Link>
                        </Button>
                    </div>
                    <div
                        role="group"
                        aria-label="Filter by tag"
                        className="no-scrollbar -mx-5 flex items-center gap-1.5 overflow-x-auto px-5 md:mx-0 md:max-h-[78px] md:flex-wrap md:overflow-hidden md:px-0"
                    >
                        {filter.tags.map((text) => (
                            <button
                                key={text}
                                onClick={() => toggleTag(text)}
                                aria-pressed
                                aria-label={`Remove tag ${text}`}
                                className="flex h-9 shrink-0 items-center gap-1 rounded-full bg-primary pr-2.5 pl-4 text-sm font-medium text-on-primary"
                            >
                                {text} <X className="size-3.5" aria-hidden />
                            </button>
                        ))}
                        {filtering && (
                            <button
                                onClick={() => update({ q: '', tags: [] })}
                                className="h-9 shrink-0 rounded-full px-3 text-sm text-ink-soft underline-offset-4 hover:underline"
                            >
                                Clear
                            </button>
                        )}
                        {otherTags.map((tagCount) => (
                            <button
                                key={tagCount.tag}
                                onClick={() => toggleTag(tagCount.tag)}
                                aria-pressed={false}
                                disabled={filter.tags.length >= MAX_TAGS}
                                className="flex h-9 shrink-0 items-center gap-1.5 rounded-full border border-hairline-soft px-3.5 text-sm text-ink-soft hover:bg-surface-control disabled:opacity-40"
                            >
                                {tagCount.tag} <span className="font-mono text-xs text-ink-muted">{tagCount.count}</span>
                            </button>
                        ))}
                    </div>
                </header>

                {recent.length > 0 && !filtering && (
                    <section aria-labelledby="my-chats" className="mb-8 flex flex-col gap-3">
                        <div className="flex items-center justify-between">
                            <h2 id="my-chats" className="text-sm font-medium text-ink-muted">
                                My chats
                            </h2>
                            <Link href="/chats" className="text-sm text-ink-soft underline-offset-4 hover:underline">
                                See all
                            </Link>
                        </div>
                        <div className="no-scrollbar -mx-5 flex snap-x scroll-px-5 gap-3 overflow-x-auto px-5 md:-mx-8 md:scroll-px-8 md:px-8 lg:mx-0 lg:grid lg:grid-cols-4 lg:gap-5 lg:overflow-visible lg:px-0 2xl:grid-cols-6">
                            {recent.map((chat, index) => (
                                <ChatCard key={chat.id} chat={chat} className={recentCardStyle({ wideOnly: index >= 4 })} />
                            ))}
                        </div>
                    </section>
                )}

                {error && (
                    <p role="alert" className="mb-4 rounded-xl bg-surface-plan p-4 text-sm text-ink-soft">
                        Couldn’t load characters: {error}
                    </p>
                )}
                {items === null && !error && <ExploreGridSkeleton />}
                {items &&
                    items.length === 0 &&
                    !error &&
                    (filtering ? (
                        <div className="flex flex-col items-center gap-3 rounded-[24px] bg-surface-plan px-6 py-12 text-center">
                            <p className="display text-3xl">Nothing matches.</p>
                            <p className="max-w-sm text-sm text-ink-muted">
                                {filter.q.trim() ? <>No characters match “{filter.q.trim()}”</> : <>No characters</>}
                                {filter.tags.length > 0 && <> tagged {filter.tags.join(' + ')}</>}.
                            </p>
                            <Button variant="outline" onClick={() => update({ q: '', tags: [] })}>
                                Clear search
                            </Button>
                        </div>
                    ) : (
                        <div className="flex flex-col items-center gap-4 rounded-[24px] bg-surface-plan px-6 py-14 text-center">
                            <p className="display text-3xl">No characters here yet.</p>
                            <Button asChild>
                                <Link href="/characters/new">Create the first one</Link>
                            </Button>
                        </div>
                    ))}
                <ul className={characterGridStyle}>
                    {(items ?? []).map((character) => (
                        <li key={character.id}>
                            <Link href={`/characters/${character.id}`} className="group flex flex-col gap-2">
                                <CharacterArt
                                    name={character.name}
                                    src={character.avatar_url}
                                    className="aspect-[4/5] w-full rounded-[20px] transition-transform group-hover:scale-[1.02]"
                                />
                                <div className="flex flex-col gap-1 px-1">
                                    <span className="text-base font-medium leading-6">{character.chat_name || character.name}</span>
                                    <span className="line-clamp-2 text-sm text-ink-muted">{character.tagline}</span>
                                    {character.creator_name && <span className="truncate text-xs text-ink-muted">@{character.creator_name}</span>}
                                    {character.tags.length > 0 && (
                                        <span className="mt-1 flex flex-wrap gap-1">
                                            {character.tags.slice(0, 2).map((text) => (
                                                <Badge key={text} className={tagStyle({ selected: filter.tags.some((textItem) => same(textItem, text)) })}>
                                                    {text}
                                                </Badge>
                                            ))}
                                        </span>
                                    )}
                                </div>
                            </Link>
                        </li>
                    ))}
                </ul>
                {hasMore && items && (
                    <div className="mt-8 flex justify-center">
                        <Button variant="outline" onClick={loadMore} disabled={loadingMore}>
                            {loadingMore && <Loader2 className="animate-spin" />} Load more
                        </Button>
                    </div>
                )}
                <BottomNav />
            </main>
        </>
    );
}

const ExploreGridSkeleton = () => {
    return (
        <ul className={characterGridStyle} aria-busy>
            {[0, 1, 2, 3, 4, 5].map((index) => (
                <li key={index} className="aspect-[4/5] animate-pulse rounded-[20px] bg-surface-plan" />
            ))}
        </ul>
    );
};
