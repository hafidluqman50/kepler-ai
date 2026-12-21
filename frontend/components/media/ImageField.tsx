'use client';

import { useRef, useState } from 'react';
import { ImageUp, Loader2, X } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { api, ApiError } from '@/http/client';
import { prepareImage, type UploadKind } from '@/lib/image';

import { twMerge } from 'tailwind-merge';

const uploadImage = async (file: Blob, kind: UploadKind): Promise<string> => {
    const ready = await prepareImage(file, kind);
    try {
        return (await api.uploadImage(ready, kind)).url;
    } catch (error) {
        if (error instanceof ApiError && error.status === 503) throw new Error('Image uploads are not enabled on this server. Paste an image URL instead.');
        if (error instanceof ApiError && error.status === 401) throw new Error('Sign in to upload images.');
        throw new Error(`Upload failed: ${(error as Error).message}`);
    }
};

interface ImageFieldProps {
    id: string;
    label: string;
    kind: UploadKind;
    value: string;
    onChange: (address: string) => void;
    shape?: 'square' | 'wide' | 'round';
}

const ImageField = ({ id, label, kind, value, onChange, shape = 'square' }: ImageFieldProps) => {
    const fileRef = useRef<HTMLInputElement>(null);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [pasting, setPasting] = useState(false);

    async function pick(file: File) {
        setBusy(true);
        setError(null);
        try {
            onChange(await uploadImage(file, kind));
        } catch (failure) {
            setError((failure as Error).message);
        } finally {
            setBusy(false);
            if (fileRef.current) fileRef.current.value = '';
        }
    }

    const frame = shape === 'wide' ? 'aspect-[16/9] w-28' : shape === 'round' ? 'size-16 rounded-full' : 'size-16';
    return (
        <div className="flex flex-col gap-2">
            <span id={`${id}-label`} className="text-sm font-medium">
                {label}
            </span>
            <div className="flex items-center gap-3">
                <div className={twMerge('relative shrink-0 overflow-hidden rounded-[12px] bg-surface-control', frame)}>
                    {value ? (
                        // eslint-disable-next-line @next/next/no-img-element
                        <img src={value} alt="" className="size-full object-cover" />
                    ) : (
                        <ImageUp className="absolute inset-0 m-auto size-5 text-ink-muted" aria-hidden />
                    )}
                    {busy && <Loader2 className="absolute inset-0 m-auto size-5 animate-spin text-ink" aria-hidden />}
                </div>
                <div className="flex flex-wrap items-center gap-2">
                    <Button type="button" variant="outline" size="sm" disabled={busy} aria-describedby={`${id}-label`} onClick={() => fileRef.current?.click()}>
                        {busy ? 'Uploading…' : value ? 'Replace' : 'Upload image'}
                    </Button>
                    {!pasting && (
                        <Button type="button" variant="ghost" size="sm" onClick={() => setPasting(true)}>
                            Paste URL
                        </Button>
                    )}
                    {value && (
                        <Button type="button" variant="ghost" size="icon-sm" aria-label={`Remove ${label.toLowerCase()}`} onClick={() => onChange('')}>
                            <X />
                        </Button>
                    )}
                </div>
                <input
                    ref={fileRef}
                    type="file"
                    accept="image/png,image/jpeg,image/webp,image/gif"
                    hidden
                    onChange={(event) => event.target.files?.[0] && pick(event.target.files[0])}
                />
            </div>
            {pasting && <Input id={id} inputMode="url" value={value} onChange={(event) => onChange(event.target.value)} placeholder="https://…" autoFocus />}
            <span className="text-xs text-ink-muted">PNG, JPG, WebP or GIF. Resized automatically before upload.</span>
            {error && (
                <span role="alert" className="text-xs text-accent-pink">
                    {error}
                </span>
            )}
        </div>
    );
};

export { uploadImage, ImageField };
