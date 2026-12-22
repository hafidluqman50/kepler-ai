'use client';

import Link from 'next/link';
import { useParams } from 'next/navigation';
import { useEffect, useState } from 'react';
import { ChevronLeft } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { TopNav } from '@/components/layout/TopNav';
import { ScriptEditor } from '@/components/script/ScriptEditor';
import { ScriptTile, scriptMeta } from '@/components/script/ScriptCard';
import { api, token } from '@/http/client';
import type { Script } from '@/http/types';
import { PageSkeleton } from '@/components/layout/PageSkeleton';

const ScriptDetail = () => {
    const { id } = useParams<{ id: string }>();
    const [script, setScript] = useState<Script | null>(null);
    const [meId, setMeId] = useState<number | null>(null);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        api.script(Number(id))
            .then(setScript)
            .catch((failure: Error) => setError(failure.message));
        (token.get() ? api.me().then((user) => user.id) : Promise.resolve(0)).then(setMeId).catch(() => setMeId(0));
    }, [id]);

    if (error)
        return (
            <p role="alert" className="p-6 text-ink-soft">
                {error}
            </p>
        );
    if (!script || meId === null) return <PageSkeleton />;
    if (script.owner_id === meId) return <ScriptEditor script={script} />;

    return (
        <>
            <TopNav />
            <main className="mx-auto flex max-w-2xl flex-col gap-6 px-4 pt-5 pb-24">
                <Button asChild variant="ghost" className="self-start">
                    <Link href="/scripts">
                        <ChevronLeft /> Scripts
                    </Link>
                </Button>
                <header className="flex items-center gap-4">
                    <ScriptTile script={script} className="size-16 rounded-[16px]" />
                    <div className="flex flex-col gap-1">
                        <h1 className="display text-4xl">{script.name}</h1>
                        <span className="font-mono text-xs text-ink-muted">
                            {scriptMeta(script)}
                            {script.owner_name ? ` · @${script.owner_name}` : ''}
                        </span>
                    </div>
                </header>
                {script.description && <p className="text-ink-soft">{script.description}</p>}
                <p className="rounded-[20px] bg-surface-plan p-4 text-sm text-ink-soft">
                    To use it, open your character’s editor and pick this script under Definition → Scripts.
                </p>
                {script.kind === 'lorebook' ? (
                    <div className="flex flex-col gap-2">
                        {(script.entries ?? []).map((entry, index) => (
                            <details key={entry.id ?? index} className="rounded-[20px] bg-surface-plan p-5">
                                <summary className="flex cursor-pointer list-none items-center gap-2 font-medium">
                                    <span className="flex-1">{entry.title}</span>
                                    {entry.always_active && <Badge variant="ivory">Always on</Badge>}
                                </summary>
                                <div className="mt-3 flex flex-wrap gap-1">
                                    {entry.keys.map((key) => (
                                        <span key={key} className="rounded-[6px] border border-hairline-soft px-1.5 font-mono text-xs text-ink-muted">
                                            {key}
                                        </span>
                                    ))}
                                </div>
                                <p className="mt-3 whitespace-pre-line text-sm text-ink-soft">{entry.content}</p>
                            </details>
                        ))}
                    </div>
                ) : (
                    <pre className="overflow-x-auto rounded-[20px] bg-surface-plan p-5 font-mono text-[13px] leading-6">{script.code}</pre>
                )}
            </main>
        </>
    );
};

export { ScriptDetail };
