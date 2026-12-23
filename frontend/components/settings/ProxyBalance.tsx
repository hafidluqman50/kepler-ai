'use client';

// Owns: what is left at the provider of one saved proxy.
// Does not own: the proxy itself (ProxyPanel), tokens used by a chat (ContextUsage).

import { useEffect, useState } from 'react';
import { RefreshCw } from 'lucide-react';
import { cva } from 'class-variance-authority';
import { Button } from '@/components/ui/button';
import { api } from '@/http/client';
import type { LLMBalance } from '@/http/types';

const warnShare = 0.8;

const fillStyle = cva('block h-full rounded-full', { variants: { warn: { true: 'bg-accent-pink', false: 'bg-ink-soft' } } });

const refreshStyle = cva('', { variants: { loading: { true: 'animate-spin', false: '' } } });

const money = (amount: number, currency: string) => new Intl.NumberFormat('en-US', { style: 'currency', currency: currency || 'USD' }).format(amount);

const day = (moment: string) => new Date(moment).toLocaleDateString('en-US', { day: 'numeric', month: 'short' });

const timeUntil = (moment: string) => {
    const minutes = Math.max(0, Math.ceil((new Date(moment).getTime() - Date.now()) / 60000));
    if (minutes >= 1440) return `${Math.floor(minutes / 1440)}d ${Math.floor((minutes % 1440) / 60)}h`;
    if (minutes >= 60) return `${Math.floor(minutes / 60)}h ${minutes % 60}m`;
    return `${minutes}m`;
};

const ProxyBalance = ({ profileId }: { profileId: number }) => {
    const [balance, setBalance] = useState<LLMBalance | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [loading, setLoading] = useState(true);
    const [round, setRound] = useState(0);

    useEffect(() => {
        let current = true;
        api.llmBalance(profileId)
            .then((result) => {
                if (!current) return;
                setBalance(result);
                setError(null);
            })
            .catch((failure) => current && setError((failure as Error).message))
            .finally(() => current && setLoading(false));
        return () => {
            current = false;
        };
    }, [profileId, round]);

    function refresh() {
        setLoading(true);
        setRound((value) => value + 1);
    }

    if (!balance && !error) return <ProxyBalanceSkeleton />;
    if (balance && !balance.supported) return <p className="text-xs text-ink-muted">This provider does not share a balance.</p>;

    return (
        <section aria-label="Balance" className="flex flex-col gap-3 rounded-[20px] bg-surface-control p-4">
            <div className="flex items-start justify-between gap-3">
                <div className="flex min-w-0 flex-col gap-0.5">
                    <h3 className="text-xs font-medium text-ink-muted">Balance</h3>
                    {error && <p className="text-sm text-ink-soft">Balance unavailable: {error}</p>}
                    {balance && !error && <BalanceAmount balance={balance} />}
                </div>
                <Button variant="ghost" size="icon-sm" aria-label="Refresh balance" onClick={refresh} disabled={loading}>
                    <RefreshCw className={refreshStyle({ loading })} />
                </Button>
            </div>
            {!error &&
                balance?.windows?.map((window) => {
                    const share = Math.min(1, window.used / window.limit);
                    return (
                        <div key={window.name} className="flex flex-col gap-1.5">
                            <div className="flex items-baseline justify-between gap-3 text-sm">
                                <span>{window.name}</span>
                                <span className="font-mono text-xs text-ink-soft">
                                    {money(window.used, balance.currency)} of {money(window.limit, balance.currency)}
                                </span>
                            </div>
                            <span
                                role="meter"
                                aria-label={`${window.name} limit used`}
                                aria-valuemin={0}
                                aria-valuemax={window.limit}
                                aria-valuenow={window.used}
                                className="h-1 overflow-hidden rounded-full bg-surface"
                            >
                                <span className={fillStyle({ warn: share >= warnShare })} style={{ width: `${share * 100}%` }} />
                            </span>
                            {window.resets_at && <span className="text-xs text-ink-muted">Resets in {timeUntil(window.resets_at)}</span>}
                        </div>
                    );
                })}
        </section>
    );
};

const BalanceAmount = ({ balance }: { balance: LLMBalance }) => {
    const details = [balance.plan && `${balance.plan[0].toUpperCase()}${balance.plan.slice(1)} plan`, balance.renews_at && `renews ${day(balance.renews_at)}`]
        .filter(Boolean)
        .join(' · ');
    return (
        <>
            {balance.remaining !== null && <p className="text-2xl font-medium">{money(balance.remaining, balance.currency)} left</p>}
            {balance.remaining === null && balance.spent !== null && (
                <p className="text-sm">{money(balance.spent, balance.currency)} spent. This key has no limit.</p>
            )}
            {details && <p className="text-xs text-ink-muted">{details}</p>}
        </>
    );
};

const ProxyBalanceSkeleton = () => <div role="status" aria-label="Loading balance" className="h-24 animate-pulse rounded-[20px] bg-surface-control" />;

export { ProxyBalance };
