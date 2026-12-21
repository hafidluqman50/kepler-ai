'use client';

import Link from 'next/link';
import { useEffect, useState } from 'react';
import { ArrowDown, ArrowUp, ExternalLink, Plus, RefreshCw, Search, X } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { ScriptTile, scriptMeta } from '@/components/script/ScriptCard';
import { api } from '@/http/client';
import type { Script } from '@/http/types';

import { cva } from 'class-variance-authority';

const tabStyle = cva('h-9 rounded-full px-4 text-sm font-medium', { variants: { active: { true: 'bg-primary text-on-primary', false: 'text-ink-muted' } } });

interface ScriptPickerProps {
    attached: Script[];
    onChange: (list: Script[]) => void;
    imported: number;
    onDropImported: () => void;
}

const ScriptPicker = ({ attached, onChange, imported, onDropImported }: ScriptPickerProps) => {
    const [open, setOpen] = useState(false);
    const [tab, setTab] = useState<'mine' | 'public'>('mine');
    const [mine, setMine] = useState<Script[] | null>(null);
    const [pub, setPub] = useState<Script[] | null>(null);
    const [query, setQ] = useState('');

    function loadMine() {
        api.myScripts()
            .then(setMine)
            .catch(() => setMine([]));
    }

    function openPicker() {
        setOpen(true);
        if (mine === null) loadMine();
    }

    useEffect(() => {
        if (!open || tab !== 'public') return;
        const timer = setTimeout(
            () =>
                api
                    .scripts({ q: query })
                    .then(setPub)
                    .catch(() => setPub([])),
            250,
        );
        return () => clearTimeout(timer);
    }, [open, tab, query]);

    const ids = new Set(attached.map((script) => script.id));
    const source = (tab === 'mine' ? mine : pub)?.filter((script) => !query || tab === 'public' || script.name.toLowerCase().includes(query.toLowerCase()));

    function move(index: number, dir: -1 | 1) {
        const otherIndex = index + dir;
        if (otherIndex < 0 || otherIndex >= attached.length) return;
        const next = [...attached];
        [next[index], next[otherIndex]] = [next[otherIndex], next[index]];
        onChange(next);
    }

    return (
        <div className="flex flex-col gap-2">
            {attached.map((script, index) => (
                <div key={script.id} className="flex items-center gap-3 rounded-[20px] bg-surface-plan p-3">
                    <ScriptTile script={script} />
                    <div className="flex min-w-0 flex-1 flex-col">
                        <span className="truncate font-medium">{script.name}</span>
                        <span className="truncate font-mono text-xs text-ink-muted">{scriptMeta({ ...script, used_by: 0 })}</span>
                    </div>
                    <Button variant="ghost" size="icon-sm" aria-label={`Move ${script.name} up`} onClick={() => move(index, -1)} disabled={index === 0}>
                        <ArrowUp />
                    </Button>
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label={`Move ${script.name} down`}
                        onClick={() => move(index, 1)}
                        disabled={index === attached.length - 1}
                    >
                        <ArrowDown />
                    </Button>
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label={`Detach ${script.name}`}
                        onClick={() => onChange(attached.filter((scriptItem) => scriptItem.id !== script.id))}
                    >
                        <X />
                    </Button>
                </div>
            ))}

            {imported > 0 && (
                <div className="flex items-center gap-3 rounded-[20px] border border-dashed border-hairline-strong p-3">
                    <ScriptTile script={{ kind: 'lorebook', theme: 'purple', image_url: null }} />
                    <div className="flex flex-1 flex-col">
                        <span className="font-medium">Lorebook from the Tavern card</span>
                        <span className="text-xs text-ink-muted">
                            {imported} {imported === 1 ? 'entry' : 'entries'} · saved as a private script when you save the character
                        </span>
                    </div>
                    <Button variant="ghost" size="icon-sm" aria-label="Discard imported lorebook" onClick={onDropImported}>
                        <X />
                    </Button>
                </div>
            )}

            {open ? (
                <div className="flex flex-col gap-3 rounded-[24px] border border-hairline-soft p-4">
                    <div className="flex items-center gap-2">
                        <div role="tablist" aria-label="Sumber script" className="flex flex-1 gap-1">
                            {(
                                [
                                    ['mine', 'Mine'],
                                    ['public', 'Public'],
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
                        {tab === 'mine' && (
                            <Button
                                variant="ghost"
                                size="icon-sm"
                                aria-label="Reload"
                                onClick={() => {
                                    setMine(null);
                                    loadMine();
                                }}
                            >
                                <RefreshCw />
                            </Button>
                        )}
                        <Button variant="ghost" size="icon-sm" aria-label="Close" onClick={() => setOpen(false)}>
                            <X />
                        </Button>
                    </div>
                    <div className="relative">
                        <Search className="pointer-events-none absolute top-1/2 left-4 size-4 -translate-y-1/2 text-ink-muted" aria-hidden />
                        <Input
                            aria-label="Search scripts"
                            value={query}
                            onChange={(event) => setQ(event.target.value)}
                            placeholder="Search scripts"
                            className="h-10 pl-11"
                        />
                    </div>
                    <div className="flex max-h-80 flex-col gap-1 overflow-y-auto">
                        {source === undefined || source === null ? (
                            <ScriptOptionsSkeleton />
                        ) : source.length === 0 ? (
                            <span className="p-3 text-sm text-ink-muted">
                                {tab === 'mine' ? 'No scripts yet. Create one, then reload this list.' : 'No public scripts match.'}
                            </span>
                        ) : (
                            source.map((script) => {
                                const on = ids.has(script.id);
                                return (
                                    <button
                                        key={script.id}
                                        disabled={on || attached.length >= 20}
                                        onClick={() => onChange([...attached, script])}
                                        className="flex items-center gap-3 rounded-[16px] p-2 text-left hover:bg-surface-control disabled:opacity-50"
                                    >
                                        <ScriptTile script={script} className="size-9 rounded-[10px]" />
                                        <span className="flex min-w-0 flex-1 flex-col">
                                            <span className="truncate text-sm font-medium">{script.name}</span>
                                            <span className="truncate font-mono text-xs text-ink-muted">
                                                {scriptMeta(script)}
                                                {script.owner_name && tab === 'public' ? ` · @${script.owner_name}` : ''}
                                            </span>
                                        </span>
                                        <span className="text-xs text-ink-muted">{on ? 'Attached' : 'Add'}</span>
                                    </button>
                                );
                            })
                        )}
                    </div>
                    <Button asChild variant="outline" size="sm" className="self-start">
                        <Link href="/scripts/new" target="_blank">
                            <ExternalLink /> New script
                        </Link>
                    </Button>
                </div>
            ) : (
                <Button variant="outline" size="md" onClick={openPicker} disabled={attached.length >= 20}>
                    <Plus /> Add script
                </Button>
            )}
        </div>
    );
};

const ScriptOptionsSkeleton = () => {
    return <div className="m-1 h-12 animate-pulse rounded-[14px] bg-surface-control" aria-busy />;
};

export { ScriptPicker };
