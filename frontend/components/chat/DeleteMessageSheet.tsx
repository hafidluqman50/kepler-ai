'use client';

// Owns: asking what to delete from a message on, and showing the consequences.
// Does not own: deleting (ChatRoom).

import { useState } from 'react';
import { Loader2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { DrawerClose } from '@/components/ui/drawer';
import { ChatDrawer } from '@/components/chat/ChatDrawer';

interface DeleteMessageSheetProps {
    following: number;
    summarized: boolean;
    summarizedIn?: string;
    onDelete: (following: boolean) => Promise<void>;
    onOpenMemory: () => void;
    onClose: () => void;
}

const DeleteMessageSheet = ({ following, summarized, summarizedIn, onDelete, onOpenMemory, onClose }: DeleteMessageSheetProps) => {
    const [deleting, setDeleting] = useState<'one' | 'following' | null>(null);
    const [error, setError] = useState<string | null>(null);

    async function remove(withFollowing: boolean) {
        setDeleting(withFollowing ? 'following' : 'one');
        setError(null);
        try {
            await onDelete(withFollowing);
        } catch (failure) {
            setError(failure instanceof Error ? failure.message : 'Could not delete the message.');
            setDeleting(null);
        }
    }

    return (
        <ChatDrawer title="Delete message" onClose={onClose}>
            <p className="text-sm text-ink-soft">This cannot be undone. Uploaded images in deleted messages are deleted too.</p>
            {summarized && (
                <p className="text-sm text-ink-muted">
                    {summarizedIn ? `This message is already summarized in ${summarizedIn}.` : 'This message is already summarized.'} Deleting only this message
                    keeps the chapter. Deleting from here also removes the chapters that cover it. Story so far and facts stay as they are.{' '}
                    <button type="button" className="underline underline-offset-4" onClick={onOpenMemory}>
                        Open Chat memory
                    </button>
                </p>
            )}
            {error && (
                <p role="alert" className="text-sm text-accent-pink">
                    {error}
                </p>
            )}
            <div className="flex flex-col gap-2">
                <Button variant="secondary" size="md" onClick={() => remove(false)} disabled={deleting !== null}>
                    {deleting === 'one' && <Loader2 className="animate-spin" />} Delete this message
                </Button>
                {following > 0 && (
                    <Button variant="secondary" size="md" onClick={() => remove(true)} disabled={deleting !== null}>
                        {deleting === 'following' && <Loader2 className="animate-spin" />} Delete this and {following} after it
                    </Button>
                )}
                <DrawerClose asChild>
                    <Button variant="ghost" size="md" disabled={deleting !== null}>
                        Cancel
                    </Button>
                </DrawerClose>
            </div>
        </ChatDrawer>
    );
};

export { DeleteMessageSheet };
