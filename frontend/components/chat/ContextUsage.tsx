'use client';

// Owns: the context fill bar under the chat header and its token usage sheet.
// Does not own: loading usage or totals (ChatRoom).

import { useEffect, useState, type ReactNode } from 'react';
import { X } from 'lucide-react';
import { cva } from 'class-variance-authority';
import { twMerge } from 'tailwind-merge';
import { Button } from '@/components/ui/button';
import type { ChatTotals, TokenUsage } from '@/http/types';

const WARN_SHARE = 0.8;

const compact = new Intl.NumberFormat('en-US', { notation: 'compact', maximumFractionDigits: 1 });
const full = new Intl.NumberFormat('en-US');

const fillStyle = cva('h-full rounded-full transition-[width] duration-500', {
    variants: { warn: { true: 'bg-accent-pink', false: 'bg-ink-soft' } },
});

interface ContextUsageProps {
    usage: TokenUsage | null;
    estimate: number | null;
    contextSize: number;
    totals: ChatTotals | null;
    className?: string;
}

const ContextUsage = ({ usage, estimate, contextSize, totals, className }: ContextUsageProps) => {
    const [open, setOpen] = useState(false);
    const used = usage?.context || estimate || 0;
    const approximate = !usage?.context || Boolean(usage?.estimated);
    const share = contextSize > 0 ? Math.min(1, used / contextSize) : 0;
    const percent = Math.round(share * 100);
    const label = used
        ? `${approximate ? '≈' : ''}${compact.format(used)} / ${compact.format(contextSize)} · ${percent}%`
        : `— / ${compact.format(contextSize)}`;

    useEffect(() => {
        if (!open) return;
        const close = (event: KeyboardEvent) => event.key === 'Escape' && setOpen(false);
        window.addEventListener('keydown', close);
        return () => window.removeEventListener('keydown', close);
    }, [open]);

    return (
        <>
            <button
                type="button"
                onClick={() => setOpen(true)}
                aria-label={`Context usage ${label}`}
                className={twMerge('flex h-7 w-full shrink-0 items-center gap-3 border-b border-hairline-soft px-4', className)}
            >
                <span
                    role="meter"
                    aria-valuemin={0}
                    aria-valuemax={contextSize}
                    aria-valuenow={used}
                    aria-label="Context used"
                    className="h-1 flex-1 overflow-hidden rounded-full bg-surface-control"
                >
                    <span className={fillStyle({ warn: share >= WARN_SHARE })} style={{ width: `${Math.max(share * 100, used ? 1 : 0)}%`, display: 'block' }} />
                </span>
                <span className="shrink-0 font-mono text-[11px] text-ink-muted">{label}</span>
            </button>
            {open && (
                <div className="fixed inset-0 z-40">
                    <button aria-label="Close token usage" onClick={() => setOpen(false)} className="absolute inset-0 bg-black/60" />
                    <section
                        role="dialog"
                        aria-modal="true"
                        aria-label="Token usage"
                        className="absolute inset-x-0 bottom-0 mx-auto flex max-w-2xl flex-col gap-5 rounded-t-[24px] border-t border-hairline-strong bg-surface-plan p-5 pb-8"
                    >
                        <div className="flex items-center justify-between">
                            <h2 className="text-lg font-medium">Token usage</h2>
                            <Button variant="ghost" size="icon-sm" aria-label="Close" onClick={() => setOpen(false)}>
                                <X />
                            </Button>
                        </div>
                        <UsageRow title="Context">
                            {used ? (
                                <>
                                    {approximate && '≈'}
                                    {full.format(used)} of {full.format(contextSize)} tokens ({percent}%)
                                </>
                            ) : (
                                'No reply yet.'
                            )}
                        </UsageRow>
                        <UsageRow title="Last reply">
                            {usage && (usage.input || usage.output) ? (
                                <>
                                    {usage.estimated && '≈'}input {full.format(usage.input)}
                                    {usage.cached > 0 && ` (cached ${full.format(usage.cached)})`} · output {full.format(usage.output)}
                                    {usage.reasoning > 0 && ` · reasoning ${full.format(usage.reasoning)}`}
                                </>
                            ) : (
                                'No usage recorded for the latest reply.'
                            )}
                        </UsageRow>
                        <UsageRow title="This chat">
                            {totals ? (
                                <>
                                    {totals.estimated && '≈'}input {compact.format(totals.input)} · output {compact.format(totals.output)}
                                    {totals.summary_calls > 0 && ` · ${totals.summary_calls} summary ${totals.summary_calls === 1 ? 'call' : 'calls'}`}
                                </>
                            ) : (
                                '—'
                            )}
                        </UsageRow>
                        <p className="text-xs text-ink-muted">
                            Every reply resends the prompt, so input grows with the context. ≈ marks numbers Kepler estimated because the provider sent none.
                            Totals count every swipe.
                        </p>
                    </section>
                </div>
            )}
        </>
    );
};

const UsageRow = ({ title, children }: { title: string; children: ReactNode }) => (
    <div className="flex flex-col gap-1">
        <span className="text-xs font-medium uppercase tracking-wide text-ink-muted">{title}</span>
        <span className="font-mono text-sm text-ink">{children}</span>
    </div>
);

export { ContextUsage };
