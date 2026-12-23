'use client';

// Owns: naming what deleting a chat loses, asking once, and deleting it.
// Does not own: where to go afterwards (the caller).

import { useState } from 'react';
import { Loader2, Trash2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { DrawerClose } from '@/components/ui/drawer';
import { ChatDrawer } from '@/components/chat/ChatDrawer';
import { api } from '@/http/client';

interface DeleteChatSheetProps {
    chatId: string;
    messageCount: number;
    onDeleted: () => void;
    onClose: () => void;
}

const DeleteChatSheet = ({ chatId, messageCount, onDeleted, onClose }: DeleteChatSheetProps) => {
    const [deleting, setDeleting] = useState(false);
    const [error, setError] = useState<string | null>(null);

    async function remove() {
        setDeleting(true);
        setError(null);
        try {
            await api.deleteChat(chatId);
            onDeleted();
        } catch (failure) {
            setError(failure instanceof Error ? failure.message : 'Could not delete the chat.');
            setDeleting(false);
        }
    }

    return (
        <ChatDrawer title="Delete chat" onClose={onClose}>
            <p className="text-sm text-ink-soft">
                {messageCount} {messageCount === 1 ? 'message' : 'messages'} and this chat’s memory are deleted for good. Forks stay.
            </p>
            {error && (
                <p role="alert" className="text-sm text-accent-pink">
                    {error}
                </p>
            )}
            <div className="flex flex-col gap-2">
                <Button size="md" onClick={remove} disabled={deleting}>
                    {deleting ? <Loader2 className="animate-spin" /> : <Trash2 />} Delete chat
                </Button>
                <DrawerClose asChild>
                    <Button variant="ghost" size="md" disabled={deleting}>
                        Cancel
                    </Button>
                </DrawerClose>
            </div>
        </ChatDrawer>
    );
};

export { DeleteChatSheet };
