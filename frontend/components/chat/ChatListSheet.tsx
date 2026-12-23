'use client';

import { useEffect, useState } from 'react';
import { Plus } from 'lucide-react';
import { ChatDrawer } from '@/components/chat/ChatDrawer';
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
        <>
            <ChatDrawer title={`Chats with ${characterName}`} onClose={onClose} dragByHeader>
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
            </ChatDrawer>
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
        </>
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
