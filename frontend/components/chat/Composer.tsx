'use client';

// Owns: the message being written, its images and their upload, the quick reply options.
// Does not own: sending and streaming (ChatRoom).

import Link from 'next/link';
import { useEffect, useRef, useState } from 'react';
import { ArrowUp, Globe, Lightbulb, Loader2, Paperclip, Square } from 'lucide-react';
import { cva } from 'class-variance-authority';
import { Button } from '@/components/ui/button';
import { ImageAttachments } from '@/components/chat/ImageAttachments';
import { ImageDropZone } from '@/components/chat/ImageDropZone';
import { api } from '@/http/client';
import type { Chat, Persona, ReplyLength } from '@/http/types';
import { prepareImage } from '@/lib/image';

const thinkToggleStyle = cva('flex h-9 shrink-0 items-center gap-1.5 rounded-full px-3 text-sm', {
    variants: { active: { true: 'bg-tag-green text-accent-green', false: 'text-ink-muted hover:bg-surface-raised' } },
});

const maxImages = 4;

const imageTypes = ['image/png', 'image/jpeg', 'image/webp', 'image/gif'];

type PickedImage = { file: File; preview: string };

const lengths: { value: ReplyLength; label: string }[] = [
    { value: 'short', label: 'Short' },
    { value: 'medium', label: 'Medium' },
    { value: 'long', label: 'Long' },
];

const isTouch = () => window.matchMedia('(pointer: coarse)').matches;

interface ComposerProps {
    chat: Chat | null;
    characterName: string;
    personas: Persona[];
    busy: boolean;
    onSend: (text: string, images: string[]) => void;
    onStop: () => void;
    onPatch: (changes: Partial<Chat>) => void;
    onError: (message: string | null) => void;
}

const Composer = ({ chat, characterName, personas, busy, onSend, onStop, onPatch, onError }: ComposerProps) => {
    const [draft, setDraft] = useState('');
    const [picked, setPicked] = useState<PickedImage[]>([]);
    const [uploading, setUploading] = useState(false);
    const [hasSearchKey, setHasSearchKey] = useState(false);
    const fileInput = useRef<HTMLInputElement>(null);
    const pickedRef = useRef<PickedImage[]>([]);

    useEffect(() => {
        api.webSearch()
            .then((status) => setHasSearchKey(status.has_key))
            .catch(() => setHasSearchKey(false));
    }, []);

    useEffect(() => {
        pickedRef.current = picked;
    }, [picked]);

    useEffect(() => {
        return () => pickedRef.current.forEach((image) => URL.revokeObjectURL(image.preview));
    }, []);

    function pick(files: FileList | null) {
        if (!files) return;
        const room = maxImages - picked.length;
        const images = Array.from(files).filter((file) => imageTypes.includes(file.type));
        const chosen = images.slice(0, room).map((file) => ({ file, preview: URL.createObjectURL(file) }));
        if (images.length < files.length) onError('Only PNG, JPG, WebP and GIF images can be attached.');
        else if (images.length > room) onError(`You can attach up to ${maxImages} images.`);
        else onError(null);
        setPicked((current) => [...current, ...chosen]);
        if (fileInput.current) fileInput.current.value = '';
    }

    function unpick(index: number) {
        setPicked((current) => {
            URL.revokeObjectURL(current[index].preview);
            return current.filter((_, position) => position !== index);
        });
    }

    async function submit(event?: React.FormEvent) {
        event?.preventDefault();
        const text = draft.trim();
        if ((!text && picked.length === 0) || busy || uploading) return;
        let urls: string[] = [];
        if (picked.length > 0) {
            setUploading(true);
            onError(null);
            try {
                for (const image of picked) {
                    const prepared = await prepareImage(image.file, 'chat');
                    urls = [...urls, (await api.uploadImage(prepared, 'chat')).url];
                }
            } catch (failure) {
                onError(`Could not upload the image: ${(failure as Error).message}`);
                return;
            } finally {
                setUploading(false);
            }

            picked.forEach((image) => URL.revokeObjectURL(image.preview));
            setPicked([]);
        }

        setDraft('');
        onSend(text, urls);
    }

    const lengthIdx = Math.max(
        0,
        lengths.findIndex((option) => option.value === chat?.reply_length),
    );
    const thinkOn = !!chat && chat.reasoning !== 'off';
    const webOn = !!chat?.web_tools && hasSearchKey;

    return (
        <>
            <ImageDropZone
                disabled={uploading}
                onFiles={(files) => {
                    pick(files);
                    document.getElementById('composer')?.focus();
                }}
            />
            <form onSubmit={submit} className="shrink-0 border-t border-hairline-soft p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]">
                <div className="flex flex-col gap-2 rounded-[20px] border border-hairline-soft bg-surface-control p-2">
                    {picked.length > 0 && (
                        <div className="px-1 pt-1">
                            <ImageAttachments images={picked.map((image) => image.preview)} onRemove={uploading ? undefined : unpick} size="composer" />
                        </div>
                    )}
                    <label className="sr-only" htmlFor="composer">
                        Message to {characterName}
                    </label>
                    <textarea
                        id="composer"
                        rows={1}
                        value={draft}
                        onChange={(event) => setDraft(event.target.value)}
                        onPaste={(event) => {
                            if (event.clipboardData.files.length === 0 || uploading) return;
                            if (event.clipboardData.types.includes('text/plain')) return;
                            event.preventDefault();
                            pick(event.clipboardData.files);
                        }}
                        onKeyDown={(event) => {
                            if (event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing && !isTouch()) {
                                event.preventDefault();
                                submit();
                            }
                        }}
                        placeholder={`Reply to ${characterName}…`}
                        className="field-sizing-content max-h-40 min-h-11 w-full resize-none bg-transparent px-2 py-2.5 text-base outline-none placeholder:text-ink-muted/70"
                    />
                    <div className="flex min-w-0 items-center gap-1">
                        <label className="relative min-w-0 shrink">
                            <span className="sr-only">Persona</span>
                            <select
                                value={chat?.persona_id ?? ''}
                                onChange={(event) => onPatch({ persona_id: Number(event.target.value) })}
                                className="h-9 w-full max-w-40 appearance-none truncate rounded-full border border-hairline-soft bg-canvas pr-3 pl-3 text-sm text-ink-soft"
                            >
                                {personas.map((candidate) => (
                                    <option key={candidate.id} value={candidate.id}>
                                        As {candidate.name}
                                    </option>
                                ))}
                            </select>
                        </label>
                        <button
                            type="button"
                            onClick={() => onPatch({ reasoning: thinkOn ? 'off' : 'medium' })}
                            aria-pressed={thinkOn}
                            title="Ask the model to think before it answers. Set the level in chat settings."
                            className={thinkToggleStyle({ active: thinkOn })}
                        >
                            <Lightbulb className="size-4" aria-hidden /> <span className="max-[400px]:sr-only">Think</span>
                        </button>
                        {hasSearchKey ? (
                            <button
                                type="button"
                                onClick={() => onPatch({ web_tools: !webOn })}
                                aria-pressed={webOn}
                                title="Let the character search the web and read pages while it answers."
                                className={thinkToggleStyle({ active: webOn })}
                            >
                                <Globe className="size-4" aria-hidden /> <span className="max-[400px]:sr-only">Web</span>
                            </button>
                        ) : (
                            <Link
                                href="/settings?tab=tools"
                                title="Add a Tavily API key in Settings → Tools to turn on web search."
                                className={thinkToggleStyle({ active: false })}
                            >
                                <Globe className="size-4" aria-hidden /> <span className="max-[400px]:sr-only">Web</span>
                            </Link>
                        )}
                        <button
                            type="button"
                            onClick={() => onPatch({ reply_length: lengths[(lengthIdx + 1) % 3].value })}
                            className="h-9 shrink-0 rounded-full px-2.5 text-sm text-ink-muted hover:bg-surface-raised"
                            aria-label={`Reply length: ${lengths[lengthIdx].label}`}
                        >
                            {lengths[lengthIdx].label}
                        </button>
                        <span className="min-w-0 flex-1" />
                        <input ref={fileInput} type="file" accept={imageTypes.join(',')} multiple hidden onChange={(event) => pick(event.target.files)} />
                        <Button
                            type="button"
                            variant="ghost"
                            size="icon"
                            className="shrink-0"
                            aria-label="Attach images"
                            disabled={busy || uploading || picked.length >= maxImages}
                            onClick={() => fileInput.current?.click()}
                        >
                            <Paperclip />
                        </Button>
                        {busy ? (
                            <Button type="button" size="icon" variant="secondary" className="shrink-0" aria-label="Stop" onClick={onStop}>
                                <Square />
                            </Button>
                        ) : (
                            <Button
                                type="submit"
                                size="icon"
                                className="shrink-0"
                                aria-label="Send"
                                disabled={uploading || (!draft.trim() && picked.length === 0)}
                            >
                                {uploading ? <Loader2 className="animate-spin" /> : <ArrowUp />}
                            </Button>
                        )}
                    </div>
                </div>
            </form>
        </>
    );
};

export { Composer };
