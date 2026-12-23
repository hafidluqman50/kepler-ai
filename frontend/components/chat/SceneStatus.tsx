'use client';

// Owns: the scene line under the chat header and its drawer.
// Does not own: when the status is written (ChatRoom, the API).

import { useState } from 'react';
import { ChevronRight, Loader2, MapPin } from 'lucide-react';
import { cva } from 'class-variance-authority';
import { ChatDrawer } from '@/components/chat/ChatDrawer';
import type { Scene } from '@/http/types';

const lineStyle = cva('flex h-9 w-full shrink-0 items-center gap-2 border-b border-hairline-soft px-4 text-xs text-ink-soft');

const textStyle = cva('min-w-0 truncate transition-opacity', { variants: { updating: { true: 'opacity-50', false: '' } } });

const SceneStatus = ({ scene, updating }: { scene: Scene | null; updating: boolean }) => {
    const [open, setOpen] = useState(false);
    if (!scene) {
        return (
            <div role="status" className={lineStyle()}>
                <Loader2 aria-hidden className="size-3.5 shrink-0 animate-spin text-ink-muted" />
                <span className="text-ink-muted">Reading the scene…</span>
            </div>
        );
    }

    const count = scene.people.length;
    const line = [scene.place, scene.time].filter(Boolean).join(' · ') || scene.mood || 'Scene';
    const setting = [scene.time, scene.mood].filter(Boolean).join(' · ');

    return (
        <>
            <button type="button" onClick={() => setOpen(true)} aria-label="Scene status" className={lineStyle()}>
                {updating ? (
                    <Loader2 aria-hidden className="size-3.5 shrink-0 animate-spin text-ink-muted" />
                ) : (
                    <MapPin aria-hidden className="size-3.5 shrink-0 text-ink-muted" />
                )}
                <span className={textStyle({ updating })}>{line}</span>
                {updating && (
                    <span role="status" className="shrink-0 text-ink-muted">
                        updating…
                    </span>
                )}
                {!updating && count > 0 && (
                    <span className="shrink-0 text-ink-muted">
                        {count} {count === 1 ? 'person' : 'people'}
                    </span>
                )}
                <ChevronRight aria-hidden className="ml-auto size-3.5 shrink-0 text-ink-muted" />
            </button>
            {open && (
                <ChatDrawer title={updating ? 'Scene · updating…' : 'Scene'} onClose={() => setOpen(false)} dragByHeader>
                    <div className="no-scrollbar flex min-h-0 flex-col gap-5 overflow-y-auto px-5 pb-[max(1.5rem,env(safe-area-inset-bottom))]">
                        {(scene.place || setting) && (
                            <div className="flex flex-col gap-1">
                                {scene.place && <p className="text-[15px] font-medium">{scene.place}</p>}
                                {setting && <p className="text-sm text-ink-soft">{setting}</p>}
                            </div>
                        )}
                        {count > 0 && (
                            <ul className="flex flex-col divide-y divide-hairline-soft">
                                {scene.people.map((person, index) => (
                                    <li key={`${person.name}-${index}`} className="flex flex-col gap-0.5 py-3 first:pt-0">
                                        <span className="text-[15px] font-medium">{person.name}</span>
                                        {person.state && <span className="text-sm text-ink-soft">{person.state}</span>}
                                        {person.feeling && <span className="text-sm text-ink-muted">{person.feeling}</span>}
                                    </li>
                                ))}
                            </ul>
                        )}
                        <p className="text-xs text-ink-muted">Written by the AI after each reply. It is only for you; the character does not read it.</p>
                    </div>
                </ChatDrawer>
            )}
        </>
    );
};

export { SceneStatus };
