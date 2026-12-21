'use client';

import { useState } from 'react';
import { ChevronDown, Lightbulb } from 'lucide-react';

import { cva } from 'class-variance-authority';

const bulbStyle = cva('size-4', { variants: { live: { true: 'text-accent-green', false: '' } } });
const chevronStyle = cva('size-4 transition-transform', { variants: { open: { true: 'rotate-180', false: '' } } });

const Thinking = ({ text, live = false }: { text: string; live?: boolean }) => {
    const [open, setOpen] = useState(false);
    const shown = live || open;
    return (
        <div className="flex flex-col gap-2 rounded-[16px] border border-hairline-soft bg-surface-plan">
            <button
                type="button"
                onClick={() => setOpen((wasOpen) => !wasOpen)}
                aria-expanded={shown}
                disabled={live}
                className="flex items-center gap-2 px-3.5 py-2.5 text-left text-sm text-ink-muted"
            >
                <Lightbulb aria-hidden className={bulbStyle({ live: live })} />
                <span className="flex-1">{live ? 'Thinking…' : 'Thought process'}</span>
                {!live && <ChevronDown aria-hidden className={chevronStyle({ open: open })} />}
            </button>
            {shown && (
                <p className="max-h-72 overflow-y-auto border-t border-hairline-soft px-3.5 py-3 text-sm leading-relaxed whitespace-pre-wrap text-ink-muted">
                    {text}
                </p>
            )}
        </div>
    );
};

export { Thinking };
