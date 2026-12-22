'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useEffect, useState } from 'react';
import { Plus, Search } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { TopNav } from '@/components/layout/TopNav';
import { Input } from '@/components/ui/input';
import { BottomNav } from '@/components/layout/BottomNav';
import { ScriptCard } from '@/components/script/ScriptCard';
import { api, ApiError, token } from '@/http/client';
import type { Script, ScriptKind } from '@/http/types';

import { cva } from 'class-variance-authority';

const tabStyle = cva('h-9 rounded-full px-4 text-sm font-medium', { variants: { active: { true: 'bg-primary text-on-primary', false: 'text-ink-muted' } } });
const kindChipStyle = cva('h-8 rounded-full px-3 text-xs', {
    variants: { active: { true: 'bg-ink-bright text-on-primary', false: 'bg-surface-control text-ink-soft' } },
});

export default function ScriptsPage() {
    const router = useRouter();
    const [tab, setTab] = useState<'mine' | 'explore'>('mine');
    const [mine, setMine] = useState<Script[] | null>(null);
    const [found, setFound] = useState<Script[] | null>(null);
    const [query, setQ] = useState('');
    const [kind, setKind] = useState<ScriptKind | ''>('');
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        if (!token.get()) {
            router.push('/login');
            return;
        }

        api.myScripts()
            .then(setMine)
            .catch((failure) => {
                if (failure instanceof ApiError && failure.status === 401) router.push('/login');
                else setError(failure.message);
            });
    }, [router]);

    useEffect(() => {
        if (tab !== 'explore') return;
        const timer = setTimeout(() => {
            api.scripts({ q: query, kind: kind || undefined })
                .then(setFound)
                .catch((failure) => setError(failure.message));
        }, 250);
        return () => clearTimeout(timer);
    }, [tab, query, kind]);

    const list = tab === 'mine' ? mine : found;
    return (
        <>
            <TopNav />
            <main className="mx-auto flex max-w-2xl flex-col gap-6 px-4 pt-5 pb-32">
                <header className="flex items-center justify-between gap-3">
                    <h1 className="display text-5xl">Scripts</h1>
                    <Button asChild size="sm">
                        <Link href="/scripts/new">
                            <Plus /> New script
                        </Link>
                    </Button>
                </header>
                <p className="text-ink-soft">Lorebooks and advanced scripts you can attach to any character to grow its world.</p>

                <div role="tablist" aria-label="Script lists" className="flex gap-1 self-start rounded-full bg-surface-control p-1">
                    {(
                        [
                            ['mine', 'Mine'],
                            ['explore', 'Explore'],
                        ] as const
                    ).map(([value, label]) => (
                        <button
                            key={value}
                            role="tab"
                            aria-selected={tab === value}
                            onClick={() => setTab(value)}
                            className={tabStyle({ active: tab === value })}
                        >
                            {label}
                        </button>
                    ))}
                </div>

                {tab === 'explore' && (
                    <div className="flex flex-col gap-3">
                        <div className="relative">
                            <Search className="pointer-events-none absolute top-1/2 left-4 size-4 -translate-y-1/2 text-ink-muted" aria-hidden />
                            <Input
                                aria-label="Search scripts"
                                value={query}
                                onChange={(event) => setQ(event.target.value)}
                                placeholder="Search public scripts"
                                className="pl-11"
                            />
                        </div>
                        <div className="flex gap-2">
                            {(
                                [
                                    ['', 'All'],
                                    ['lorebook', 'Lorebook'],
                                    ['advanced', 'Advanced'],
                                ] as const
                            ).map(([value, label]) => (
                                <button
                                    key={value}
                                    aria-pressed={kind === value}
                                    onClick={() => setKind(value)}
                                    className={kindChipStyle({ active: kind === value })}
                                >
                                    {label}
                                </button>
                            ))}
                        </div>
                    </div>
                )}

                {error && (
                    <p role="alert" className="text-sm text-accent-pink">
                        {error}
                    </p>
                )}
                {list === null ? (
                    <ScriptListSkeleton />
                ) : list.length === 0 ? (
                    <div className="flex flex-col items-start gap-3 rounded-[24px] bg-surface-plan p-6">
                        <p className="text-ink-soft">
                            {tab === 'mine' ? "You have no scripts yet. Start with a lorebook for your character's world." : 'No public scripts match.'}
                        </p>
                        {tab === 'mine' && (
                            <Button asChild size="sm">
                                <Link href="/scripts/new">
                                    <Plus /> New script
                                </Link>
                            </Button>
                        )}
                    </div>
                ) : (
                    <div className="flex flex-col gap-2">
                        {list.map((script) => (
                            <ScriptCard key={script.id} script={script} />
                        ))}
                    </div>
                )}
                <BottomNav />
            </main>
        </>
    );
}

const ScriptListSkeleton = () => {
    return (
        <div className="flex flex-col gap-3">
            {[0, 1, 2].map((index) => (
                <div key={index} className="h-20 animate-pulse rounded-[20px] bg-surface-plan" />
            ))}
        </div>
    );
};
