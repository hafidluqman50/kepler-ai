'use client';

// Owns: asking what to delete from a message on, and showing the consequences.
// Does not own: deleting (ChatRoom).

import { useEffect, useState } from 'react';
import { Loader2, X } from 'lucide-react';
import { Button } from '@/components/ui/button';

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

    useEffect(() => {
        const close = (event: KeyboardEvent) => event.key === 'Escape' && onClose();
        window.addEventListener('keydown', close);
        return () => window.removeEventListener('keydown', close);
    }, [onClose]);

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
        <div className="fixed inset-0 z-40">
            <button aria-label="Close delete message" onClick={onClose} className="absolute inset-0 bg-black/60" />
            <section
                role="dialog"
                aria-modal="true"
                aria-label="Delete message"
                className="absolute inset-x-0 bottom-0 mx-auto flex max-w-2xl flex-col gap-4 rounded-t-[24px] border-t border-hairline-strong bg-surface-plan p-5 pb-[max(1.25rem,env(safe-area-inset-bottom))]"
            >
                <div className="flex items-center justify-between">
                    <h2 className="text-lg font-medium">Delete message</h2>
                    <Button variant="ghost" size="icon-sm" aria-label="Close" onClick={onClose}>
                        <X />
                    </Button>
                </div>
                <p className="text-sm text-ink-soft">This cannot be undone. Uploaded images in deleted messages are deleted too.</p>
                {summarized && (
                    <p className="text-sm text-ink-muted">
                        {summarizedIn ? `This message is already summarized in ${summarizedIn}.` : 'This message is already summarized.'} Deleting only this
                        message keeps the chapter. Deleting from here also removes the chapters that cover it. Story so far and facts stay as they are.{' '}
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
                    <Button variant="ghost" size="md" onClick={onClose} disabled={deleting !== null}>
                        Cancel
                    </Button>
                </div>
            </section>
        </div>
    );
};

export { DeleteMessageSheet };
