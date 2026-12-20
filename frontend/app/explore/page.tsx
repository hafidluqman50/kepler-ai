"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { Plus, Search } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { BottomNav } from "@/components/layout/BottomNav";
import { CharacterArt } from "@/components/character/CharacterArt";
import { ChatCard } from "@/components/chat/ChatCard";
import { api, token } from "@/http/client";
import type { Character, ChatSummary } from "@/http/types";
import { cn } from "@/lib/utils";

const genres = ["Semua", "Petualangan", "Misteri", "Slice of life", "Fantasi", "Belajar", "Komedi"];

export default function ExplorePage() {
  const [q, setQ] = useState("");
  const [genre, setGenre] = useState("Semua");
  const [items, setItems] = useState<Character[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [recent, setRecent] = useState<ChatSummary[]>([]);

  useEffect(() => {
    if (token.get()) api.chats({ limit: 6 }).then(setRecent).catch(() => setRecent([]));
  }, []);

  useEffect(() => {
    const t = setTimeout(() => {
      api
        .characters({ q, tag: genre === "Semua" ? undefined : genre })
        .then((list) => {
          setItems(list);
          setError(null);
        })
        .catch((e: Error) => setError(e.message));
    }, 250);
    return () => clearTimeout(t);
  }, [q, genre]);

  return (
    <main className="mx-auto max-w-5xl px-4 pb-28">
      <header className="flex flex-col gap-4 pt-5 pb-4">
        <div className="flex items-center justify-between">
          <h1 className="display text-5xl">Jelajahi</h1>
          <Button asChild variant="create" size="sm">
            <Link href="/characters/new">
              <Plus aria-hidden /> Buat
            </Link>
          </Button>
        </div>
        <label className="relative block">
          <span className="sr-only">Cari karakter</span>
          <Search aria-hidden className="absolute top-1/2 left-4 size-4 -translate-y-1/2 text-ink-muted" />
          <input
            type="search"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Cari karakter atau kreator"
            className="h-12 w-full rounded-full border border-hairline-soft bg-surface-control pr-4 pl-11 text-base outline-none placeholder:text-ink-muted/70 focus-visible:border-ink-soft"
          />
        </label>
        <div role="tablist" aria-label="Genre" className="no-scrollbar -mx-4 flex gap-1 overflow-x-auto px-4">
          {genres.map((g) => (
            <button
              key={g}
              role="tab"
              aria-selected={genre === g}
              onClick={() => setGenre(g)}
              className={cn(
                "h-10 shrink-0 rounded-full px-4 text-sm font-medium",
                genre === g ? "bg-primary text-on-primary" : "text-ink-muted hover:text-ink",
              )}
            >
              {g}
            </button>
          ))}
        </div>
      </header>

      {recent.length > 0 && !q && (
        <section aria-labelledby="my-chats" className="mb-6 flex flex-col gap-3">
          <div className="flex items-center justify-between">
            <h2 id="my-chats" className="text-sm font-medium text-ink-muted">Chat saya</h2>
            <Link href="/chats" className="text-sm text-ink-soft underline-offset-4 hover:underline">Lihat semua</Link>
          </div>
          <div className="no-scrollbar -mx-4 flex snap-x gap-3 overflow-x-auto px-4">
            {recent.map((c) => <ChatCard key={c.id} chat={c} className="w-72 shrink-0 snap-start" />)}
          </div>
        </section>
      )}

      {error && (
        <p role="alert" className="rounded-xl bg-surface-plan p-4 text-sm text-ink-soft">
          Couldn&apos;t load characters: {error}
        </p>
      )}
      {items && items.length === 0 && !error && (
        <div className="flex flex-col items-center gap-4 rounded-[24px] bg-surface-plan px-6 py-14 text-center">
          <p className="display text-3xl">Belum ada karakter di sini.</p>
          <Button asChild>
            <Link href="/characters/new">Buat yang pertama</Link>
          </Button>
        </div>
      )}
      <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
        {(items ?? []).map((c) => (
          <li key={c.id}>
            <Link href={`/characters/${c.id}`} className="group flex flex-col gap-2">
              <CharacterArt name={c.name} src={c.avatar_url} className="aspect-[4/5] w-full rounded-[20px] transition-transform group-hover:scale-[1.02]" />
              <div className="flex flex-col gap-1 px-1">
                <span className="text-base font-medium leading-6">{c.name}</span>
                <span className="line-clamp-2 text-sm text-ink-muted">{c.tagline}</span>
                {c.tags[0] && <Badge className="mt-1 self-start">{c.tags[0]}</Badge>}
              </div>
            </Link>
          </li>
        ))}
      </ul>
      <BottomNav />
    </main>
  );
}
