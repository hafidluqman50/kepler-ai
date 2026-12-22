'use client';

// Owns: explaining a fork and asking once before it is made.
// Does not own: making it (ChatRoom).

import { useEffect, useState } from 'react';
import { Loader2, Split, X } from 'lucide-react';
import { Button } from '@/components/ui/button';

interface ForkSheetProps {
    messageCount: number;
    onFork: () => Promise<void>;
    onClose: () => void;
}

const ForkSheet = ({ messageCount, onFork, onClose }: ForkSheetProps) => {
    const [forking, setForking] = useState(false);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        const close = (event: KeyboardEvent) => event.key === 'Escape' && onClose();
        window.addEventListener('keydown', close);
        return () => window.removeEventListener('keydown', close);
    }, [onClose]);

    async function fork() {
        setForking(true);
        setError(null);
        try {
            await onFork();
        } catch (failure) {
            setError(failure instanceof Error ? failure.message : 'Could not fork the story.');
            setForking(false);
        }
    }

    return (
        <div className="fixed inset-0 z-40">
            <button aria-label="Close fork" onClick={onClose} className="absolute inset-0 bg-black/60" />
            <section
                role="dialog"
                aria-modal="true"
                aria-label="Fork the story"
                className="absolute inset-x-0 bottom-0 mx-auto flex max-w-2xl flex-col gap-4 rounded-t-[24px] border-t border-hairline-strong bg-surface-plan p-5 pb-[max(1.25rem,env(safe-area-inset-bottom))]"
            >
                <div className="flex items-center justify-between">
                    <h2 className="text-lg font-medium">Fork the story</h2>
                    <Button variant="ghost" size="icon-sm" aria-label="Close" onClick={onClose}>
                        <X />
                    </Button>
                </div>
                <p className="text-sm text-ink-soft">
                    A new chat starts here with {messageCount === 1 ? 'the first message' : `the ${messageCount} messages up to this one`}. This chat stays as
                    it is.
                </p>
                {error && (
                    <p role="alert" className="text-sm text-accent-pink">
                        {error}
                    </p>
                )}
                <div className="flex flex-col gap-2">
                    <Button size="md" onClick={fork} disabled={forking}>
                        {forking ? <Loader2 className="animate-spin" /> : <Split />} Fork from here
                    </Button>
                    <Button variant="ghost" size="md" onClick={onClose} disabled={forking}>
                        Cancel
                    </Button>
                </div>
            </section>
        </div>
    );
};

export { ForkSheet };
