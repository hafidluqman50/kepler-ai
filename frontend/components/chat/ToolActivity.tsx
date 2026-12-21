'use client';

import Link from 'next/link';
import { useState } from 'react';
import { ChevronDown, FileText, Globe, LoaderCircle, Search, TriangleAlert } from 'lucide-react';
import { cva } from 'class-variance-authority';
import type { ToolActivity as ToolActivityData } from '@/http/types';

const cardStyle = cva('flex flex-col rounded-[16px] border bg-surface-plan', {
    variants: { failed: { true: 'border-accent-pink/40', false: 'border-hairline-soft' } },
});
const iconStyle = cva('size-4 shrink-0', {
    variants: { state: { running: 'animate-spin text-accent-green', failed: 'text-accent-pink', done: '' } },
});
const chevronStyle = cva('size-4 transition-transform', { variants: { open: { true: 'rotate-180', false: '' } } });

interface ToolActivityProps {
    activity: ToolActivityData;
    characterName: string;
}

const domain = (address: string) => {
    try {
        return new URL(address).hostname.replace(/^www\./, '');
    } catch {
        return address;
    }
};

const ToolActivity = ({ activity, characterName }: ToolActivityProps) => {
    const [open, setOpen] = useState(false);
    const running = activity.status === 'running';
    const failed = activity.status === 'failed';
    const search = activity.name === 'web_search';
    const target = search ? activity.query : activity.url ? domain(activity.url) : '';
    const sources = activity.sources ?? [];
    const title = running
        ? `${characterName} is ${search ? 'searching' : 'reading'}${target ? ` ${search ? `“${target}”` : target}` : ''}…`
        : `${search ? 'Searched' : 'Read'}${target ? ` ${search ? `“${target}”` : target}` : ''}`;
    const Icon = running ? LoaderCircle : failed ? TriangleAlert : search ? Search : FileText;
    const canOpen = !running && sources.length > 0;

    return (
        <div className={cardStyle({ failed })}>
            <button
                type="button"
                onClick={() => setOpen((wasOpen) => !wasOpen)}
                disabled={!canOpen}
                aria-expanded={canOpen ? open : undefined}
                className="flex min-w-0 items-center gap-2 px-3.5 py-2.5 text-left text-sm text-ink-muted"
            >
                <Icon aria-hidden className={iconStyle({ state: running ? 'running' : failed ? 'failed' : 'done' })} />
                <span className="min-w-0 flex-1 truncate">{title}</span>
                {canOpen && search && (
                    <span className="shrink-0 text-xs">
                        {sources.length} {sources.length === 1 ? 'source' : 'sources'}
                    </span>
                )}
                {canOpen && <ChevronDown aria-hidden className={chevronStyle({ open })} />}
            </button>
            {failed && activity.error && <p className="border-t border-hairline-soft px-3.5 py-2.5 text-sm text-accent-pink">Failed: {activity.error}</p>}
            {open && canOpen && (
                <ul className="flex flex-col gap-1 border-t border-hairline-soft px-2 py-2">
                    {sources.map((source) => (
                        <li key={source.url}>
                            <Link
                                href={source.url}
                                target="_blank"
                                rel="noopener noreferrer"
                                className="flex min-w-0 items-center gap-2 rounded-[10px] px-1.5 py-1.5 text-sm text-ink-soft hover:bg-surface-raised"
                            >
                                <Globe aria-hidden className="size-3.5 shrink-0 text-ink-muted" />
                                <span className="min-w-0 flex-1 truncate">{source.title || domain(source.url)}</span>
                                <span className="shrink-0 text-xs text-ink-muted">{domain(source.url)}</span>
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
};

export { ToolActivity };
