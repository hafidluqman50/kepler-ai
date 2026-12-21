'use client';

// Owns: editing one chat message in place (text, save, save and regenerate, the summarized note).
// Does not own: saving or regenerating (ChatRoom), sending new messages (the composer).

import { useEffect, useRef, useState } from 'react';
import { Loader2 } from 'lucide-react';
import { twMerge } from 'tailwind-merge';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';

const MAX_MESSAGE = 16000;

interface MessageEditorProps {
    initial: string;
    summarized: boolean;
    summarizedIn?: string;
    allowEmpty: boolean;
    canRegenerate: boolean;
    onCancel: () => void;
    onSave: (content: string, regenerate: boolean) => Promise<void>;
    onOpenMemory: () => void;
    className?: string;
}

const MessageEditor = ({ initial, summarized, summarizedIn, allowEmpty, canRegenerate, onCancel, onSave, onOpenMemory, className }: MessageEditorProps) => {
    const [text, setText] = useState(initial);
    const [saving, setSaving] = useState<'save' | 'regenerate' | null>(null);
    const [error, setError] = useState<string | null>(null);
    const field = useRef<HTMLTextAreaElement>(null);
    const empty = !text.trim() && !allowEmpty;
    const tooLong = text.length > MAX_MESSAGE;

    useEffect(() => {
        const element = field.current;
        if (!element) return;
        element.focus();
        element.setSelectionRange(element.value.length, element.value.length);
    }, []);

    async function save(regenerate: boolean) {
        setSaving(regenerate ? 'regenerate' : 'save');
        setError(null);
        try {
            await onSave(text, regenerate);
        } catch (failure) {
            setError(failure instanceof Error ? failure.message : 'Could not save the message.');
            setSaving(null);
        }
    }

    return (
        <div className={twMerge('flex w-full flex-col gap-2', className)}>
            <Textarea
                ref={field}
                aria-label="Edit message"
                rows={Math.min(14, Math.max(3, text.split('\n').length + 1))}
                value={text}
                onChange={(event) => setText(event.target.value)}
                onKeyDown={(event) => {
                    if (event.key === 'Escape') onCancel();
                    if (event.key === 'Enter' && (event.metaKey || event.ctrlKey) && !empty && !tooLong) void save(false);
                }}
            />
            {summarized && (
                <p className="text-xs text-ink-muted">
                    {summarizedIn ? `This message is already summarized in ${summarizedIn}.` : 'This message is already summarized.'} Edit the chapter in Chat
                    memory to change what the AI remembers.{' '}
                    <button type="button" className="underline underline-offset-4" onClick={onOpenMemory}>
                        Open Chat memory
                    </button>
                </p>
            )}
            {tooLong && <p className="text-xs text-accent-pink">Messages can be up to {MAX_MESSAGE.toLocaleString('en-US')} characters.</p>}
            {error && (
                <p role="alert" className="text-xs text-accent-pink">
                    {error}
                </p>
            )}
            <div className="flex flex-wrap justify-end gap-2">
                <Button variant="ghost" size="sm" onClick={onCancel} disabled={saving !== null}>
                    Cancel
                </Button>
                <Button variant={canRegenerate ? 'secondary' : 'default'} size="sm" onClick={() => save(false)} disabled={saving !== null || empty || tooLong}>
                    {saving === 'save' && <Loader2 className="animate-spin" />} Save
                </Button>
                {canRegenerate && (
                    <Button size="sm" onClick={() => save(true)} disabled={saving !== null || empty || tooLong}>
                        {saving === 'regenerate' && <Loader2 className="animate-spin" />} Save & regenerate
                    </Button>
                )}
            </div>
        </div>
    );
};

export { MessageEditor };
