"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { ChevronLeft, ChevronRight, Share } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Avatar, CharacterArt } from "@/components/character/CharacterArt";
import { ScriptTile, scriptMeta } from "@/components/script/ScriptCard";
import { Markdown } from "@/components/character/Markdown";
import { api, ApiError, token } from "@/http/client";
import type { Character, ChatSummary } from "@/http/types";
import { estimateTokens } from "@/lib/utils";

export function CharacterProfile() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const [c, setC] = useState<Character | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [greeting, setGreeting] = useState(0);
  const [starting, setStarting] = useState(false);

  const [meId, setMeId] = useState<number | null>(null);
  const [latest, setLatest] = useState<ChatSummary | null>(null);

  useEffect(() => {
    api.character(id).then(setC).catch((e: Error) =>
      setError(e instanceof ApiError && (e.status === 400 || e.status === 404) ? "Karakter tidak ditemukan." : e.message),
    );
    if (token.get()) {
      api.me().then((u) => setMeId(u.id)).catch(() => setMeId(null));
      api.chats({ character_id: id, limit: 1 }).then((l) => setLatest(l[0] ?? null)).catch(() => setLatest(null));
    }
  }, [id]);

  async function start() {
    if (!c) return;
    setStarting(true);
    try {
      const chat = await api.startChat(c.id, greeting);
      router.push(`/chats/${chat.id}`);
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) router.push("/login");
      else setError(e instanceof Error ? e.message : "Could not start chat");
      setStarting(false);
    }
  }

  if (error) return <p role="alert" className="p-6 text-ink-soft">{error}</p>;
  if (!c) return <div className="h-dvh animate-pulse bg-surface-plan" aria-busy />;

  const greetings = c.greetings ?? [];
  const scripts = c.scripts ?? [];
  const loreCount = scripts.reduce((a, s) => a + (s.kind === "lorebook" ? s.entry_count : 0), 0);
  const defs = [
    { title: "Skenario", body: c.scenario },
    { title: "Kepribadian", body: c.personality },
    { title: "Contoh dialog", body: c.example_dialogue },
  ];
  const total = estimateTokens(c.scenario) + estimateTokens(c.personality) + greetings.reduce((a, g) => a + estimateTokens(g.content), 0);

  return (
    <main className={latest ? "mx-auto max-w-2xl pb-44" : "mx-auto max-w-2xl pb-32"}>
      <div className="relative">
        <CharacterArt name={c.name} src={c.cover_url} className="h-60 w-full rounded-none md:rounded-b-[36px]" />
        <div className="absolute inset-x-3 top-3 flex justify-between">
          <Button asChild variant="secondary" size="icon" aria-label="Kembali" className="bg-canvas/70 backdrop-blur">
            <Link href="/explore"><ChevronLeft /></Link>
          </Button>
          <Button variant="secondary" size="icon" aria-label="Bagikan" className="bg-canvas/70 backdrop-blur" onClick={() => navigator.share?.({ url: location.href, title: c.name })}>
            <Share />
          </Button>
        </div>
      </div>

      <div className="-mt-12 flex flex-col gap-5 px-4">
        <div className="relative flex flex-col gap-3">
          <Avatar name={c.name} src={c.avatar_url} size={80} />
          <div className="flex items-end justify-between gap-3">
            <h1 className="display text-5xl">{c.chat_name || c.name}</h1>
            {meId === c.creator_id && (
              <Button asChild variant="outline" size="sm"><Link href={`/characters/${c.id}/edit`}>Edit</Link></Button>
            )}
          </div>
          <p className="text-ink-soft">{c.tagline}</p>
          <div className="flex flex-wrap gap-1.5">
            <Badge variant={c.content_rating === "limitless" ? "pink" : "green"}>{c.content_rating === "limitless" ? "Tanpa batas" : "Terbatas"}</Badge>
            {c.tags.map((t) => <Badge key={t}>{t}</Badge>)}
            {loreCount > 0 && <Badge variant="green">Lorebook · {loreCount}</Badge>}
          </div>
        </div>

        <Tabs defaultValue="desc">
          <TabsList>
            <TabsTrigger value="desc">Deskripsi</TabsTrigger>
            {c.definition_visible && <TabsTrigger value="def">Definisi</TabsTrigger>}
            {scripts.length > 0 && <TabsTrigger value="lore">Script · {scripts.length}</TabsTrigger>}
          </TabsList>

          <TabsContent value="desc">
            {c.description_md ? <Markdown>{c.description_md}</Markdown> : <p className="text-ink-muted">Belum ada deskripsi.</p>}
          </TabsContent>

          <TabsContent value="def" className="flex flex-col gap-3">
            <span className="font-mono text-xs text-ink-muted">Definisi · sekitar {total.toLocaleString("id-ID")} token</span>
            {defs.map((d) => (
              <details key={d.title} className="group rounded-[20px] bg-surface-plan p-5 open:bg-surface-control">
                <summary className="flex cursor-pointer list-none items-center justify-between font-medium">
                  {d.title}
                  <span className="font-mono text-xs text-ink-muted">{estimateTokens(d.body)} token</span>
                </summary>
                <p className="mt-4 whitespace-pre-line text-ink-soft">{d.body || "—"}</p>
              </details>
            ))}
          </TabsContent>

          <TabsContent value="lore" className="flex flex-col gap-3">
            <p className="text-sm text-ink-muted">Script yang memperluas dunia karakter ini, dijalankan berurutan sebelum tiap balasan.</p>
            {scripts.map((sc) => (
              <details key={sc.id} className="group rounded-[20px] bg-surface-plan p-4 open:bg-surface-control">
                <summary className="flex cursor-pointer list-none items-center gap-3">
                  <ScriptTile script={sc} />
                  <span className="flex min-w-0 flex-1 flex-col">
                    <span className="truncate font-medium">{sc.name}</span>
                    <span className="truncate font-mono text-xs text-ink-muted">{scriptMeta({ ...sc, used_by: 0 })}</span>
                  </span>
                  {sc.is_public && <Link href={`/scripts/${sc.id}`} className="text-xs text-ink-soft underline underline-offset-4">Lihat</Link>}
                </summary>
                <div className="mt-4 flex flex-col gap-2">
                  {sc.description && <p className="text-sm text-ink-soft">{sc.description}</p>}
                  {sc.kind === "lorebook" ? (sc.entries ?? []).map((e, i) => (
                    <div key={e.id ?? i} className="flex flex-col gap-1.5 rounded-[16px] bg-surface-plan p-4">
                      <div className="flex items-center gap-2">
                        <span className="flex-1 text-sm font-medium">{e.title}</span>
                        {e.always_active && <Badge variant="ivory">Selalu aktif</Badge>}
                      </div>
                      {e.keys.length > 0 && <div className="flex flex-wrap gap-1">{e.keys.map((k) => <span key={k} className="rounded-[6px] border border-hairline-soft px-1.5 font-mono text-xs text-ink-muted">{k}</span>)}</div>}
                      {e.content ? <p className="text-sm text-ink-soft">{e.content}</p> : <p className="text-xs text-ink-muted">Isi disembunyikan pembuatnya.</p>}
                    </div>
                  )) : sc.code ? (
                    <pre className="overflow-x-auto rounded-[16px] bg-surface-plan p-4 font-mono text-xs leading-5">{sc.code}</pre>
                  ) : (
                    <p className="text-xs text-ink-muted">Kode disembunyikan pembuatnya.</p>
                  )}
                </div>
              </details>
            ))}
          </TabsContent>
        </Tabs>

        {greetings.length > 0 && (
          <section className="flex flex-col gap-3 rounded-[24px] bg-surface-plan p-5">
            <div className="flex items-center justify-between">
              <h2 className="text-sm font-medium text-ink-muted">Pesan pembuka</h2>
              {greetings.length > 1 && (
                <div className="flex items-center gap-2">
                  <Button variant="secondary" size="icon-sm" aria-label="Pesan sebelumnya" onClick={() => setGreeting((greeting + greetings.length - 1) % greetings.length)}><ChevronLeft /></Button>
                  <span className="font-mono text-sm">{greeting + 1} / {greetings.length}</span>
                  <Button variant="secondary" size="icon-sm" aria-label="Pesan berikutnya" onClick={() => setGreeting((greeting + 1) % greetings.length)}><ChevronRight /></Button>
                </div>
              )}
            </div>
            <Markdown>{greetings[greeting].content}</Markdown>
          </section>
        )}
      </div>

      <div className="fixed inset-x-0 bottom-0 z-20 border-t border-hairline-soft bg-canvas/90 p-4 pb-[max(1rem,env(safe-area-inset-bottom))] backdrop-blur-md">
        <div className="mx-auto flex max-w-2xl flex-col gap-2">
          {latest ? (
            <>
              <Button asChild size="md" className="w-full">
                <Link href={`/chats/${latest.id}`}>Lanjutkan chat terakhir</Link>
              </Button>
              <Button size="md" variant="ghost" className="w-full" onClick={start} disabled={starting}>
                {starting ? "Menyiapkan…" : greetings.length > 1 ? `Mulai chat baru · pembuka ${greeting + 1}` : "Mulai chat baru"}
              </Button>
            </>
          ) : (
            <Button size="md" className="w-full" onClick={start} disabled={starting}>
              {starting ? "Menyiapkan…" : "Mulai chat"}
            </Button>
          )}
        </div>
      </div>
    </main>
  );
}
