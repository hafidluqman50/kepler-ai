'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useEffect, useState } from 'react';
import { ChevronDown, Lock, Plus, Search } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { TopNav } from '@/components/layout/TopNav';
import { Badge } from '@/components/ui/badge';
import { BottomNav } from '@/components/layout/BottomNav';
import { CharacterArt } from '@/components/character/CharacterArt';
import { ChatCard } from '@/components/chat/ChatCard';
import { DeleteChatSheet } from '@/components/chat/DeleteChatSheet';
import { ChatRow } from '@/components/chat/ChatRow';
import { UnreadDot } from '@/components/chat/UnreadDot';
import { api, ApiError } from '@/http/client';
import type { CharacterChats, ChatSummary } from '@/http/types';
import { compact, timeAgo } from '@/lib/time';

import { cva } from 'class-variance-authority';

const characterRowStyle = cva('overflow-hidden rounded-[20px] border border-hairline-soft bg-surface-plan', {
    variants: { open: { true: 'border-hairline-strong', false: '' } },
});
const chevronStyle = cva('size-5 shrink-0 text-ink-muted transition-transform', { variants: { open: { true: 'rotate-180', false: '' } } });

const characterListStyle = 'grid items-start gap-2 lg:grid-cols-2 lg:gap-4 2xl:grid-cols-3';

type Sort = 'latest' | 'most' | 'name';
const sorts: { value: Sort; label: string }[] = [
    { value: 'latest', label: 'Latest' },
    { value: 'most', label: 'Most chats' },
    { value: 'name', label: 'Name A–Z' },
];

export default function ChatsPage() {
    const router = useRouter();
    const [recent, setRecent] = useState<ChatSummary[] | null>(null);
    const [groups, setGroups] = useState<CharacterChats[] | null>(null);
    const [query, setQ] = useState('');
    const [sort, setSort] = useState<Sort>('latest');
    const [error, setError] = useState<string | null>(null);

    const onError = (failure: unknown) => {
        if (failure instanceof ApiError && failure.status === 401) router.push('/login');
        else setError(failure instanceof Error ? failure.message : 'Could not load chats');
    };

    function reload() {
        api.chats({ limit: 3 }).then(setRecent).catch(onError);
        api.chattedCharacters({ q: query, sort }).then(setGroups).catch(onError);
    }

    useEffect(() => {
        api.chats({ limit: 3 }).then(setRecent).catch(onError);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    useEffect(() => {
        const timer = setTimeout(
            () => {
                api.chattedCharacters({ q: query, sort }).then(setGroups).catch(onError);
            },
            query ? 250 : 0,
        );
        return () => clearTimeout(timer);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [query, sort]);

    const totalChats = (groups ?? []).reduce((left, group) => left + group.chat_count, 0);
    const empty = recent?.length === 0 && !query;

    return (
        <>
            <TopNav />
            <main className="flex flex-col gap-6 px-5 pt-5 pb-28 md:gap-8 md:px-8 md:pt-8 xl:px-12 2xl:px-16">
                <header className="flex flex-col gap-1">
                    <h1 className="display text-5xl">My chats</h1>
                    {groups && !empty && (
                        <p className="text-sm text-ink-muted">
                            {compact(groups.length)} {groups.length === 1 ? 'character' : 'characters'} · {compact(totalChats)}{' '}
                            {totalChats === 1 ? 'conversation' : 'conversations'}
                        </p>
                    )}
                </header>

                {error && (
                    <p role="alert" className="rounded-md bg-tag-pink px-4 py-3 text-sm text-accent-pink">
                        {error}
                    </p>
                )}

                {empty ? (
                    <div className="flex flex-col items-center gap-4 rounded-[24px] bg-surface-plan px-6 py-14 text-center">
                        <p className="display text-3xl">No conversations yet.</p>
                        <p className="max-w-sm text-sm text-ink-muted">Pick a character and start chatting. All your stories end up here.</p>
                        <Button asChild>
                            <Link href="/explore">Find characters</Link>
                        </Button>
                    </div>
                ) : (
                    <>
                        {!query && (
                            <section aria-labelledby="continue" className="flex flex-col gap-3">
                                <h2 id="continue" className="text-sm font-medium text-ink-muted">
                                    Continue
                                </h2>
                                <div className="no-scrollbar -mx-5 flex snap-x scroll-px-5 gap-3 overflow-x-auto px-5 md:mx-0 md:grid md:grid-cols-3 md:gap-5 md:overflow-visible md:px-0">
                                    {recent === null ? (
                                        <RecentChatsSkeleton />
                                    ) : (
                                        recent.map((chat) => <ChatCard key={chat.id} chat={chat} className="w-72 shrink-0 snap-start md:w-auto" />)
                                    )}
                                </div>
                            </section>
                        )}

                        <section aria-labelledby="all" className="flex flex-col gap-3">
                            <div className="flex flex-col gap-3 md:flex-row md:items-center">
                                <h2 id="all" className="flex-1 text-sm font-medium text-ink-muted">
                                    All characters
                                </h2>
                                <div className="flex gap-2">
                                    <label className="relative block flex-1 md:w-64 md:flex-none">
                                        <span className="sr-only">Search characters</span>
                                        <Search aria-hidden className="absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-ink-muted" />
                                        <input
                                            type="search"
                                            value={query}
                                            onChange={(event) => setQ(event.target.value)}
                                            placeholder="Search characters…"
                                            className="h-10 w-full rounded-full border border-hairline-soft bg-surface-control pr-4 pl-10 text-sm outline-none placeholder:text-ink-muted/70 focus-visible:border-ink-soft"
                                        />
                                    </label>
                                    <label className="relative">
                                        <span className="sr-only">Sort</span>
                                        <select
                                            value={sort}
                                            onChange={(event) => setSort(event.target.value as Sort)}
                                            className="h-10 appearance-none rounded-full border border-hairline-soft bg-surface-control pr-9 pl-4 text-sm text-ink-soft"
                                        >
                                            {sorts.map((option) => (
                                                <option key={option.value} value={option.value}>
                                                    {option.label}
                                                </option>
                                            ))}
                                        </select>
                                        <ChevronDown
                                            aria-hidden
                                            className="pointer-events-none absolute top-1/2 right-3 size-4 -translate-y-1/2 text-ink-muted"
                                        />
                                    </label>
                                </div>
                            </div>

                            {groups === null ? (
                                <CharacterGroupsSkeleton />
                            ) : groups.length === 0 ? (
                                <p className="rounded-[20px] bg-surface-plan px-5 py-8 text-center text-sm text-ink-muted">No characters match “{query}”.</p>
                            ) : (
                                <ul className={characterListStyle}>
                                    {groups.map((group) => (
                                        <CharacterRow key={group.id} group={group} onChanged={reload} />
                                    ))}
                                </ul>
                            )}
                        </section>
                    </>
                )}
                <BottomNav />
            </main>
        </>
    );
}

const CharacterRow = ({ group, onChanged }: { group: CharacterChats; onChanged: () => void }) => {
    const [open, setOpen] = useState(false);
    const [chats, setChats] = useState<ChatSummary[] | null>(null);
    const [deleting, setDeleting] = useState<ChatSummary | null>(null);
    const name = group.chat_name || group.name;

    function toggle() {
        setOpen((wasOpen) => !wasOpen);
        if (!chats)
            api.chats({ character_id: group.id, limit: 100 })
                .then(setChats)
                .catch(() => setChats([]));
    }

    return (
        <li className={characterRowStyle({ open: open })}>
            <button onClick={toggle} aria-expanded={open} className="flex w-full items-center gap-3 p-2 pr-4 text-left hover:bg-surface-control">
                <CharacterArt name={name} src={group.avatar_url} className="size-16 shrink-0 rounded-[14px]" />
                <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                    <span className="flex items-center gap-2">
                        <span className="truncate font-medium">{name}</span>
                        {!group.is_public && (
                            <Badge variant="pink">
                                <Lock className="size-3" aria-hidden /> Private
                            </Badge>
                        )}
                    </span>
                    <span className="text-sm text-ink-muted">
                        {group.chat_count} {group.chat_count === 1 ? 'chat' : 'chats'} · {compact(group.message_count)} messages · {timeAgo(group.last_chat_at)}
                    </span>
                </span>
                {group.unread && <UnreadDot />}
                <ChevronDown aria-hidden className={chevronStyle({ open: open })} />
            </button>
            {open && (
                <div className="flex flex-col gap-1 border-t border-hairline-soft p-2">
                    {chats === null ? (
                        <CharacterChatsSkeleton />
                    ) : (
                        chats.map((chat) => <ChatRow key={chat.id} chat={chat} characterName={name} onDelete={() => setDeleting(chat)} />)
                    )}
                    <Link
                        href={`/characters/${group.id}`}
                        className="flex items-center gap-2 rounded-[14px] px-3 py-2.5 text-sm text-ink-soft hover:bg-surface-control"
                    >
                        <Plus aria-hidden className="size-4" /> New chat with {name}
                    </Link>
                </div>
            )}
            {deleting && (
                <DeleteChatSheet
                    chatId={deleting.id}
                    messageCount={deleting.message_count}
                    onDeleted={() => {
                        setChats((current) => current?.filter((chat) => chat.id !== deleting.id) ?? null);
                        setDeleting(null);
                        onChanged();
                    }}
                    onClose={() => setDeleting(null)}
                />
            )}
        </li>
    );
};

const RecentChatsSkeleton = () => {
    return [0, 1, 2].map((index) => <div key={index} className="h-40 w-72 shrink-0 animate-pulse rounded-[20px] bg-surface-plan md:w-auto" />);
};

const CharacterGroupsSkeleton = () => {
    return (
        <div className={characterListStyle}>
            {[0, 1, 2].map((index) => (
                <div key={index} className="h-20 animate-pulse rounded-[20px] bg-surface-plan" />
            ))}
        </div>
    );
};

const CharacterChatsSkeleton = () => {
    return <div className="h-14 animate-pulse rounded-[14px] bg-surface-control" />;
};
