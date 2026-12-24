'use client';

// Owns: the scene line under the chat header and its drawer.
// Does not own: when the status is written (ChatRoom, the API).

import { useState } from 'react';
import { ChevronRight, Loader2, MapPin } from 'lucide-react';
import { cva } from 'class-variance-authority';
import { ChatDrawer } from '@/components/chat/ChatDrawer';
import { Button } from '@/components/ui/button';
import type { OffScreenPerson, Scene } from '@/http/types';

const lineStyle = cva('flex h-9 w-full shrink-0 items-center gap-2 border-b border-hairline-soft px-4 text-xs text-ink-soft');

const textStyle = cva('min-w-0 truncate transition-opacity', { variants: { updating: { true: 'opacity-50', false: '' } } });

interface SceneStatusProps {
    scene: Scene | null;
    updating: boolean;
    onClearOffScreen: () => Promise<void>;
}

const SceneStatus = ({ scene, updating, onClearOffScreen }: SceneStatusProps) => {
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
                        {(!!scene.story || !!scene.off_screen?.length) && (
                            <OffScreenNotes people={scene.off_screen ?? []} updating={updating} onClear={onClearOffScreen} />
                        )}
                        <p className="text-xs text-ink-muted">Written by the AI after each reply. The characters read only the off-screen part.</p>
                    </div>
                </ChatDrawer>
            )}
        </>
    );
};

interface OffScreenNotesProps {
    people: OffScreenPerson[];
    updating: boolean;
    onClear: () => Promise<void>;
}

const OffScreenNotes = ({ people, updating, onClear }: OffScreenNotesProps) => {
    const [shown, setShown] = useState(false);
    const [clearing, setClearing] = useState(false);
    const [error, setError] = useState<string | null>(null);

    async function clear() {
        setClearing(true);
        setError(null);
        try {
            await onClear();
        } catch (failure) {
            setError((failure as Error).message);
        } finally {
            setClearing(false);
        }
    }

    return (
        <section aria-label="Off screen" className="flex flex-col gap-3 rounded-[20px] bg-surface-control p-4">
            <div className="flex items-center gap-2">
                <h3 className="min-w-0 flex-1 text-sm font-medium">Off screen · {people.length}</h3>
                {shown && people.length > 0 && (
                    <Button variant="ghost" size="sm" onClick={clear} disabled={clearing || updating}>
                        Start over
                    </Button>
                )}
                {people.length > 0 && (
                    <Button variant="outline" size="sm" aria-expanded={shown} onClick={() => setShown(!shown)}>
                        {shown ? 'Hide' : 'Show'}
                    </Button>
                )}
            </div>
            {people.length === 0 && <p className="text-xs text-ink-muted">Nobody. Everyone the story follows is here.</p>}
            {people.length > 0 && !shown && (
                <p className="text-xs text-ink-muted">What the others are doing meanwhile. Hidden, because it can spoil the story.</p>
            )}
            {error && (
                <p role="alert" className="text-xs text-accent-pink">
                    {error}
                </p>
            )}
            {shown && (
                <ul className="flex flex-col divide-y divide-hairline-soft">
                    {people.map((person) => (
                        <li key={person.name} className="flex flex-col gap-0.5 py-3 first:pt-0 last:pb-0">
                            <span className="text-[15px] font-medium">{person.name}</span>
                            {person.place && <span className="text-sm text-ink-soft">{person.place}</span>}
                            {person.reaction && <span className="text-sm">{person.reaction}</span>}
                            {person.doing && <span className="text-sm text-ink-soft">{person.doing}</span>}
                            {person.recent && <span className="text-sm text-ink-muted">Before: {person.recent}</span>}
                            {person.next && <span className="text-sm text-ink-muted">Next: {person.next}</span>}
                            {person.goal && <span className="text-sm text-ink-muted">Wants: {person.goal}</span>}
                            {person.news && <span className="text-sm text-ink-muted">Has news</span>}
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
};

export { SceneStatus };
