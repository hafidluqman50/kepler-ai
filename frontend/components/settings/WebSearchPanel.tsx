'use client';

import Link from 'next/link';
import { useEffect, useState } from 'react';
import { Loader2, Zap } from 'lucide-react';
import { cva } from 'class-variance-authority';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { api } from '@/http/client';
import type { WebSearchStatus } from '@/http/types';

type Note = { tone: 'ok' | 'error'; text: string } | null;

const noteStyle = cva('rounded-md px-4 py-3 text-sm', {
    variants: { tone: { ok: 'bg-tag-green text-accent-green', error: 'bg-tag-pink text-accent-pink' } },
});

const WebSearchPanel = () => {
    const [status, setStatus] = useState<WebSearchStatus | null>(null);
    const [apiKey, setApiKey] = useState('');
    const [busy, setBusy] = useState<'save' | 'test' | 'remove' | null>(null);
    const [note, setNote] = useState<Note>(null);

    useEffect(() => {
        api.webSearch()
            .then(setStatus)
            .catch((failure: Error) => setNote({ tone: 'error', text: failure.message }));
    }, []);

    async function act(kind: 'save' | 'test' | 'remove') {
        setBusy(kind);
        setNote(null);
        try {
            if (kind === 'save') {
                setStatus(await api.saveWebSearchKey(apiKey));
                setApiKey('');
                setNote({ tone: 'ok', text: 'Key saved. Turn on Web in a chat to let the character search.' });
            } else if (kind === 'test') {
                await api.testWebSearch(apiKey || undefined);
                setNote({ tone: 'ok', text: 'The key works.' });
            } else {
                await api.removeWebSearchKey();
                setStatus({ has_key: false, key_hint: '' });
                setNote({ tone: 'ok', text: 'Key removed. Web search is off for every chat.' });
            }
        } catch (failure) {
            setNote({ tone: 'error', text: (failure as Error).message });
        } finally {
            setBusy(null);
        }
    }

    if (status === null && note === null) return <WebSearchPanelSkeleton />;

    return (
        <section className="flex flex-col gap-4">
            <div className="flex flex-col gap-2">
                <h2 className="text-lg font-medium">Web search</h2>
                <p className="text-ink-soft">
                    Let characters look things up while you talk: news, prices, stock data, a page you send them. Search runs through Tavily with your own API
                    key, which stays on the server.
                </p>
            </div>
            <div className="flex flex-col gap-4 rounded-[20px] bg-surface-plan p-4">
                <div className="flex flex-col gap-2">
                    <Label htmlFor="tavily-key">Tavily API key</Label>
                    <Input
                        id="tavily-key"
                        type="password"
                        autoComplete="off"
                        value={apiKey}
                        onChange={(event) => setApiKey(event.target.value)}
                        placeholder={status?.has_key ? `Saved: ${status.key_hint}` : 'tvly-…'}
                    />
                    <p className="text-sm text-ink-muted">
                        Get a free key at{' '}
                        <Link href="https://app.tavily.com" target="_blank" rel="noopener noreferrer" className="underline underline-offset-4">
                            app.tavily.com
                        </Link>
                        . A basic search uses one credit.
                    </p>
                </div>
                {note && (
                    <p role="status" className={noteStyle({ tone: note.tone })}>
                        {note.text}
                    </p>
                )}
                <div className="flex gap-2 [&>*]:min-w-0 [&>*]:flex-1 [&>*]:px-3">
                    <Button
                        variant="outline"
                        size="md"
                        className="flex-1"
                        onClick={() => act('test')}
                        disabled={busy !== null || (!apiKey && !status?.has_key)}
                    >
                        {busy === 'test' ? <Loader2 className="animate-spin" /> : <Zap />} Test
                    </Button>
                    {status?.has_key && (
                        <Button variant="secondary" size="md" className="flex-1" onClick={() => act('remove')} disabled={busy !== null}>
                            {busy === 'remove' && <Loader2 className="animate-spin" />} Remove
                        </Button>
                    )}
                    <Button size="md" className="flex-1" onClick={() => act('save')} disabled={busy !== null || !apiKey.trim()}>
                        {busy === 'save' && <Loader2 className="animate-spin" />} Save
                    </Button>
                </div>
            </div>
        </section>
    );
};

const WebSearchPanelSkeleton = () => {
    return <div className="h-64 animate-pulse rounded-[20px] bg-surface-plan" aria-busy />;
};

export { WebSearchPanel };
