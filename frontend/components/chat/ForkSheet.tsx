'use client';

// Owns: explaining a fork and asking once before it is made.
// Does not own: making it (ChatRoom).

import { useState } from 'react';
import { Loader2, Split } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { DrawerClose } from '@/components/ui/drawer';
import { ChatDrawer } from '@/components/chat/ChatDrawer';

interface ForkSheetProps {
    messageCount: number;
    onFork: () => Promise<void>;
    onClose: () => void;
}

const ForkSheet = ({ messageCount, onFork, onClose }: ForkSheetProps) => {
    const [forking, setForking] = useState(false);
    const [error, setError] = useState<string | null>(null);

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
        <ChatDrawer title="Fork the story" onClose={onClose}>
            <p className="text-sm text-ink-soft">
                A new chat starts here with {messageCount === 1 ? 'the first message' : `the ${messageCount} messages up to this one`}. This chat stays as it
                is.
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
                <DrawerClose asChild>
                    <Button variant="ghost" size="md" disabled={forking}>
                        Cancel
                    </Button>
                </DrawerClose>
            </div>
        </ChatDrawer>
    );
};

export { ForkSheet };
