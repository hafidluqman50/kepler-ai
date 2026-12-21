import Link from 'next/link';
import { BookOpen, Braces } from 'lucide-react';
import type { Script } from '@/http/types';
import { themeGradient } from '@/lib/scripts';

import { twMerge } from 'tailwind-merge';

const ScriptTile = ({ script, className }: { script: Pick<Script, 'kind' | 'theme' | 'image_url'>; className?: string }) => {
    const Icon = script.kind === 'advanced' ? Braces : BookOpen;
    if (script.image_url) {
        // eslint-disable-next-line @next/next/no-img-element
        return <img src={script.image_url} alt="" className={twMerge('size-11 shrink-0 rounded-[12px] object-cover', className)} />;
    }

    return (
        <span
            aria-hidden
            className={twMerge('grid size-11 shrink-0 place-items-center rounded-[12px] text-white', className)}
            style={{ background: themeGradient(script.theme) }}
        >
            <Icon className="size-5" />
        </span>
    );
};

const scriptMeta = (script: Script) => {
    const parts = [
        script.kind === 'advanced' ? 'Advanced' : `Lorebook · ${script.entry_count} ${script.entry_count === 1 ? 'entry' : 'entries'}`,
        `depth ${script.message_depth}`,
    ];
    if (script.used_by) parts.push(`used by ${script.used_by} ${script.used_by === 1 ? 'character' : 'characters'}`);
    return parts.join(' · ');
};

const ScriptCard = ({ script }: { script: Script }) => {
    return (
        <Link href={`/scripts/${script.id}`} className="flex items-center gap-4 rounded-[20px] bg-surface-plan p-4 hover:bg-surface-control">
            <ScriptTile script={script} />
            <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                <span className="flex items-center gap-2">
                    <span className="truncate font-medium">{script.name}</span>
                    {!script.is_public && <span className="rounded-[6px] border border-hairline-soft px-1.5 text-[11px] text-ink-muted">Private</span>}
                </span>
                <span className="truncate text-sm text-ink-muted">{script.description || scriptMeta(script)}</span>
                {script.description && (
                    <span className="truncate font-mono text-xs text-ink-muted">
                        {scriptMeta(script)}
                        {script.owner_name ? ` · @${script.owner_name}` : ''}
                    </span>
                )}
            </span>
        </Link>
    );
};

export { ScriptTile, scriptMeta, ScriptCard };
