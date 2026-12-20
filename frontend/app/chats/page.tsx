"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { BottomNav } from "@/components/layout/BottomNav";
import { Avatar } from "@/components/character/CharacterArt";
import { api, ApiError } from "@/http/client";
import type { Chat } from "@/http/types";

export default function ChatsPage() {
  const router = useRouter();
  const [chats, setChats] = useState<Chat[] | null>(null);

  useEffect(() => {
    api.chats().then(setChats).catch((e) => {
      if (e instanceof ApiError && e.status === 401) router.push("/login");
      else setChats([]);
    });
  }, [router]);

  return (
    <main className="mx-auto flex max-w-2xl flex-col gap-4 px-4 pt-5 pb-28">
      <h1 className="display text-5xl">Chat</h1>
      {chats?.length === 0 && (
        <div className="flex flex-col items-center gap-4 rounded-[24px] bg-surface-plan px-6 py-14 text-center">
          <p className="display text-3xl">Belum ada percakapan.</p>
          <Button asChild><Link href="/explore">Cari karakter</Link></Button>
        </div>
      )}
      <ul className="flex flex-col gap-1">
        {(chats ?? []).map((c) => (
          <li key={c.id}>
            <Link href={`/chats/${c.id}`} className="flex h-16 items-center gap-3 rounded-full px-3 hover:bg-surface-control">
              <Avatar name={c.title} size={40} />
              <span className="flex flex-1 flex-col">
                <span className="font-medium">{c.title}</span>
                <span className="text-sm text-ink-muted">{new Date(c.updated_at).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" })}</span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
      <BottomNav />
    </main>
  );
}
