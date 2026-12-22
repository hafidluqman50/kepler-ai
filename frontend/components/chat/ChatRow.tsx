import Link from 'next/link';
import { ChevronRight, Trash2 } from 'lucide-react';
import { cva } from 'class-variance-authority';
import { Button } from '@/components/ui/button';
import { Avatar } from '@/components/character/CharacterArt';
import { UnreadDot } from '@/components/chat/UnreadDot';
import { fillNames, isFork } from '@/lib/utils';
import { timeAgo } from '@/lib/time';
import type { ChatSummary } from '@/http/types';

const rowStyle = cva('flex items-center gap-1 rounded-[14px]', {
    variants: { current: { true: 'bg-surface-control', false: 'hover:bg-surface-control' } },
});

interface ChatRowProps {
    chat: ChatSummary;
    characterName: string;
    current?: boolean;
    onOpen?: () => void;
    onDelete?: () => void;
}

const ChatRow = ({ chat, characterName, current = false, onOpen, onDelete }: ChatRowProps) => {
    const user = chat.persona?.name ?? 'you';
    const preview = fillNames(chat.last_message, characterName, user)
        .replace(/[*_`#>]+/g, '')
        .replace(/\s+/g, ' ')
        .trim();

    return (
        <div className={rowStyle({ current })}>
            <Link
                href={`/chats/${chat.id}`}
                onClick={onOpen}
                aria-current={current ? 'page' : undefined}
                className="flex min-w-0 flex-1 items-center gap-3 px-3 py-2.5"
            >
                <Avatar name={user} src={chat.persona?.avatar_url} size={28} />
                <span className="flex min-w-0 flex-1 flex-col">
                    <span className="truncate text-sm text-ink-soft">
                        {chat.last_role === 'user' && <span className="text-ink-muted">You: </span>}
                        {preview || 'No messages yet.'}
                    </span>
                    <span className="text-xs text-ink-muted">
                        {current ? 'This chat · ' : ''}
                        {isFork(chat.title) && `${chat.title} · `}
                        {timeAgo(chat.updated_at)} · {chat.message_count} messages · as {user}
                    </span>
                </span>
                {chat.unread && !current && <UnreadDot />}
                {!onDelete && <ChevronRight aria-hidden className="size-4 shrink-0 text-ink-muted" />}
            </Link>
            {onDelete && (
                <Button variant="ghost" size="icon-sm" aria-label="Delete chat" className="mr-1.5 shrink-0 text-ink-muted" onClick={onDelete}>
                    <Trash2 />
                </Button>
            )}
        </div>
    );
};

export { ChatRow };
