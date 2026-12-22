'use client';

import Link from 'next/link';
import { useState, useSyncExternalStore } from 'react';
import { ChevronLeft } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { TopNav } from '@/components/layout/TopNav';
import { BottomNav } from '@/components/layout/BottomNav';
import { PromptsPanel } from '@/components/settings/PromptsPanel';
import { ProxyPanel } from '@/components/settings/ProxyPanel';
import { WebSearchPanel } from '@/components/settings/WebSearchPanel';

import { cva } from 'class-variance-authority';

const tabStyle = cva('h-9 rounded-full px-4 text-sm font-medium', { variants: { active: { true: 'bg-primary text-on-primary', false: 'text-ink-muted' } } });

type Tab = 'proxy' | 'prompts' | 'tools';

const tabFromURL = (): Tab => {
    const value = typeof window !== 'undefined' ? new URLSearchParams(window.location.search).get('tab') : null;
    return value === 'prompts' || value === 'tools' ? value : 'proxy';
};
const noSubscribe = () => () => {};

export default function SettingsPage() {
    const urlTab = useSyncExternalStore(noSubscribe, tabFromURL, () => 'proxy' as Tab);
    const [picked, setPicked] = useState<Tab | null>(null);
    const tab = picked ?? urlTab;
    function pickTab(nextTab: Tab) {
        setPicked(nextTab);
        history.replaceState(null, '', nextTab === 'proxy' ? '/settings' : `/settings?tab=${nextTab}`);
    }

    return (
        <>
            <TopNav />
            <main className="mx-auto flex max-w-2xl flex-col gap-6 px-4 pt-5 pb-28">
                <header className="flex items-center gap-2">
                    <Button asChild variant="ghost" size="icon" aria-label="Back to profile">
                        <Link href="/personas">
                            <ChevronLeft />
                        </Link>
                    </Button>
                    <h1 className="display flex-1 text-5xl">Settings</h1>
                </header>

                <div role="tablist" aria-label="Settings sections" className="flex gap-1 self-start rounded-full bg-surface-control p-1">
                    {(
                        [
                            ['proxy', 'Proxy'],
                            ['prompts', 'Prompts'],
                            ['tools', 'Tools'],
                        ] as const
                    ).map(([value, label]) => (
                        <button
                            key={value}
                            role="tab"
                            aria-selected={tab === value}
                            onClick={() => pickTab(value)}
                            className={tabStyle({ active: tab === value })}
                        >
                            {label}
                        </button>
                    ))}
                </div>

                {tab === 'prompts' ? <PromptsPanel /> : tab === 'tools' ? <WebSearchPanel /> : <ProxyPanel onOpenPrompts={() => pickTab('prompts')} />}
                <BottomNav />
            </main>
        </>
    );
}
