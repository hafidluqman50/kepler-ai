'use client';

// Owns: naming what deleting a chat loses, asking once, and deleting it.
// Does not own: where to go afterwards (the caller).

import { useEffect, useState } from 'react';
import { Loader2, Trash2, X } from 'lucide-react';
import { Button } from '@/components/ui/button';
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

    useEffect(() => {
        const close = (event: KeyboardEvent) => event.key === 'Escape' && onClose();
        window.addEventListener('keydown', close);
        return () => window.removeEventListener('keydown', close);
    }, [onClose]);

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
        <div className="fixed inset-0 z-40">
            <button aria-label="Close delete chat" onClick={onClose} className="absolute inset-0 bg-black/60" />
            <section
                role="dialog"
                aria-modal="true"
                aria-label="Delete chat"
                className="absolute inset-x-0 bottom-0 mx-auto flex max-w-2xl flex-col gap-4 rounded-t-[24px] border-t border-hairline-strong bg-surface-plan p-5 pb-[max(1.25rem,env(safe-area-inset-bottom))]"
            >
                <div className="flex items-center justify-between">
                    <h2 className="text-lg font-medium">Delete chat</h2>
                    <Button variant="ghost" size="icon-sm" aria-label="Close" onClick={onClose}>
                        <X />
                    </Button>
                </div>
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
                    <Button variant="ghost" size="md" onClick={onClose} disabled={deleting}>
                        Cancel
                    </Button>
                </div>
            </section>
        </div>
    );
};

export { DeleteChatSheet };
