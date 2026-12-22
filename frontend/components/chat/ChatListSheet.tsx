'use client';

import { useEffect, useState } from 'react';
import { Plus, X } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { DeleteChatSheet } from '@/components/chat/DeleteChatSheet';
import { ChatRow } from '@/components/chat/ChatRow';
import { api } from '@/http/client';
import type { ChatSummary } from '@/http/types';

interface ChatListSheetProps {
    characterId: string;
    characterName: string;
    currentChatId: string;
    onClose: () => void;
    onNewChat: () => void;
}

const ChatListSheet = ({ characterId, characterName, currentChatId, onClose, onNewChat }: ChatListSheetProps) => {
    const [chats, setChats] = useState<ChatSummary[] | null>(null);
    const [deleting, setDeleting] = useState<ChatSummary | null>(null);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        api.chats({ character_id: characterId, limit: 100 })
            .then(setChats)
            .catch((failure: Error) => setError(failure.message));
    }, [characterId]);

    return (
        <div className="fixed inset-0 z-40">
            <button aria-label="Close chat list" onClick={onClose} className="absolute inset-0 bg-black/60" />
            <section
                role="dialog"
                aria-modal="true"
                aria-label={`Chats with ${characterName}`}
                className="absolute inset-x-0 bottom-0 mx-auto flex max-h-[80dvh] max-w-2xl flex-col rounded-t-[24px] border-t border-hairline-strong bg-surface-plan"
            >
                <div className="flex items-center gap-2 px-5 pt-4 pb-2">
                    <h2 className="flex-1 truncate text-lg font-medium">Chats with {characterName}</h2>
                    <Button variant="ghost" size="icon-sm" aria-label="Close" onClick={onClose}>
                        <X />
                    </Button>
                </div>
                <div className="no-scrollbar flex min-h-0 flex-col gap-1 overflow-y-auto px-3 pb-[max(1rem,env(safe-area-inset-bottom))]">
                    <button
                        type="button"
                        onClick={onNewChat}
                        className="flex items-center gap-2 rounded-[14px] px-3 py-2.5 text-left text-sm text-ink-soft hover:bg-surface-control"
                    >
                        <Plus aria-hidden className="size-4" /> New chat with {characterName}
                    </button>
                    {error && <p className="px-3 py-2 text-sm text-accent-pink">{error}</p>}
                    {chats === null && !error ? (
                        <ChatListSkeleton />
                    ) : (
                        chats?.map((chat) => (
                            <ChatRow
                                key={chat.id}
                                chat={chat}
                                characterName={characterName}
                                current={chat.id === currentChatId}
                                onOpen={onClose}
                                onDelete={chat.id === currentChatId ? undefined : () => setDeleting(chat)}
                            />
                        ))
                    )}
                </div>
            </section>
            {deleting && (
                <DeleteChatSheet
                    chatId={deleting.id}
                    messageCount={deleting.message_count}
                    onDeleted={() => {
                        setChats((current) => current?.filter((chat) => chat.id !== deleting.id) ?? null);
                        setDeleting(null);
                    }}
                    onClose={() => setDeleting(null)}
                />
            )}
        </div>
    );
};

const ChatListSkeleton = () => {
    return (
        <div className="flex flex-col gap-1">
            {[0, 1, 2].map((index) => (
                <div key={index} className="h-14 animate-pulse rounded-[14px] bg-surface-control" />
            ))}
        </div>
    );
};

export { ChatListSheet };
