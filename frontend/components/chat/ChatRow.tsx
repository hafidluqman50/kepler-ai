import Link from 'next/link';
import { ChevronRight } from 'lucide-react';
import { cva } from 'class-variance-authority';
import { Avatar } from '@/components/character/CharacterArt';
import { UnreadDot } from '@/components/chat/UnreadDot';
import { fillNames, isFork } from '@/lib/utils';
import { timeAgo } from '@/lib/time';
import type { ChatSummary } from '@/http/types';

const rowStyle = cva('flex items-center gap-3 rounded-[14px] px-3 py-2.5', {
    variants: { current: { true: 'bg-surface-control', false: 'hover:bg-surface-control' } },
});

interface ChatRowProps {
    chat: ChatSummary;
    characterName: string;
    current?: boolean;
    onOpen?: () => void;
}

const ChatRow = ({ chat, characterName, current = false, onOpen }: ChatRowProps) => {
    const user = chat.persona?.name ?? 'you';
    const preview = fillNames(chat.last_message, characterName, user)
        .replace(/[*_`#>]+/g, '')
        .replace(/\s+/g, ' ')
        .trim();

    return (
        <Link href={`/chats/${chat.id}`} onClick={onOpen} aria-current={current ? 'page' : undefined} className={rowStyle({ current })}>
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
            <ChevronRight aria-hidden className="size-4 shrink-0 text-ink-muted" />
        </Link>
    );
};

export { ChatRow };
