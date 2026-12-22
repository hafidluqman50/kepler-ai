'use client';

import { useEffect, useRef, useState } from 'react';
import { Brain, List, Loader2, Menu, MessageSquarePlus, SlidersHorizontal, Trash2 } from 'lucide-react';
import { cva } from 'class-variance-authority';
import { Button } from '@/components/ui/button';

const iconStyle = cva('size-4', { variants: { spinning: { true: 'animate-spin', false: '' } } });

interface ChatMenuProps {
    onSettings: () => void;
    onMemory: () => void;
    onNewChat: () => void;
    onAllChats: () => void;
    onDelete: () => void;
    busy: boolean;
    starting: boolean;
}

const ChatMenu = ({ onSettings, onMemory, onNewChat, onAllChats, onDelete, busy, starting }: ChatMenuProps) => {
    const [open, setOpen] = useState(false);
    const root = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (!open) return;
        const close = (event: MouseEvent | KeyboardEvent) => {
            if (event instanceof KeyboardEvent ? event.key === 'Escape' : !root.current?.contains(event.target as Node)) setOpen(false);
        };

        document.addEventListener('mousedown', close);
        document.addEventListener('keydown', close);
        return () => {
            document.removeEventListener('mousedown', close);
            document.removeEventListener('keydown', close);
        };
    }, [open]);

    const items = [
        { label: 'Chat settings', icon: SlidersHorizontal, action: onSettings },
        { label: 'Chat memory', icon: Brain, action: onMemory },
        { label: 'New chat', icon: starting ? Loader2 : MessageSquarePlus, action: onNewChat },
        { label: 'All chats', icon: List, action: onAllChats },
        { label: 'Delete chat', icon: Trash2, action: onDelete },
    ];

    return (
        <div ref={root} className="relative">
            <Button variant="ghost" size="icon" aria-label="Chat menu" aria-haspopup="menu" aria-expanded={open} onClick={() => setOpen((wasOpen) => !wasOpen)}>
                <Menu />
            </Button>
            {open && (
                <div
                    role="menu"
                    className="absolute top-full right-0 z-30 mt-1 flex w-56 flex-col rounded-[16px] border border-hairline-strong bg-surface-plan p-1.5 shadow-xl"
                >
                    {items.map((item) => (
                        <button
                            key={item.label}
                            role="menuitem"
                            type="button"
                            disabled={(item.label === 'New chat' && starting) || (item.label === 'Delete chat' && busy)}
                            onClick={() => {
                                setOpen(false);
                                item.action();
                            }}
                            className="flex items-center gap-3 rounded-[12px] px-3 py-2.5 text-left text-[15px] text-ink-soft hover:bg-surface-control disabled:opacity-60"
                        >
                            <item.icon aria-hidden className={iconStyle({ spinning: item.icon === Loader2 })} />
                            {item.label}
                        </button>
                    ))}
                </div>
            )}
        </div>
    );
};

export { ChatMenu };
