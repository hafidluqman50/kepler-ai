import Link from "next/link";
import { Avatar } from "@/components/character/CharacterArt";
import { fillNames } from "@/lib/utils";
import { timeAgo } from "@/lib/time";
import type { ChatSummary } from "@/http/types";

/** Strips markdown emphasis so a preview line reads as plain text. */
function plain(text: string) {
  return text.replace(/[*_`#>]+/g, "").replace(/\s+/g, " ").trim();
}

/** A "continue this chat" card: character, when, last line, persona. */
export function ChatCard({ chat, className }: { chat: ChatSummary; className?: string }) {
  const name = chat.character.chat_name || chat.character.name;
  const user = chat.persona?.name ?? "kamu";
  const preview = plain(fillNames(chat.last_message, name, user));
  return (
    <Link
      href={`/chats/${chat.id}`}
      className={`flex min-w-0 flex-col gap-3 rounded-[20px] border border-hairline-soft bg-surface-plan p-4 transition-colors hover:border-hairline-strong hover:bg-surface-control ${className ?? ""}`}
    >
      <span className="flex items-center gap-3">
        <Avatar name={name} src={chat.character.avatar_url} size={44} />
        <span className="flex min-w-0 flex-col">
          <span className="truncate font-medium">{name}</span>
          <span className="text-xs text-ink-muted">{timeAgo(chat.updated_at)}</span>
        </span>
      </span>
      <span className="line-clamp-2 min-h-[2.75em] text-sm leading-snug text-ink-soft">
        {chat.last_role === "user" && <span className="text-ink-muted">Kamu: </span>}
        {preview || "Belum ada pesan."}
      </span>
      <span className="flex items-center gap-1.5 self-start rounded-full border border-hairline-soft px-2 py-0.5 text-xs text-ink-muted">
        <Avatar name={user} src={chat.persona?.avatar_url} size={16} />
        sebagai {user}
      </span>
    </Link>
  );
}
