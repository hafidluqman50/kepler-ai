"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { ArrowUp, ChevronLeft, Copy, RotateCcw, SlidersHorizontal, Square } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Avatar } from "@/components/character/CharacterArt";
import { Markdown } from "@/components/character/Markdown";
import { fillNames } from "@/lib/utils";
import { ChatSettingsSheet } from "@/components/chat/ChatSettingsSheet";
import { api, ApiError } from "@/http/client";
import type { Character, Chat, ChatMessage, MemoryEntry, Persona, ReplyLength } from "@/http/types";

const lengths: { value: ReplyLength; label: string }[] = [
  { value: "short", label: "Singkat" },
  { value: "medium", label: "Sedang" },
  { value: "long", label: "Panjang" },
];

export function ChatRoom() {
  const { id } = useParams<{ id: string }>();
  const chatId = Number(id);
  const router = useRouter();
  const list = useRef<HTMLDivElement>(null);
  const abort = useRef<AbortController | null>(null);

  const [chat, setChat] = useState<Chat | null>(null);
  const [character, setCharacter] = useState<Character | null>(null);
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [memory, setMemory] = useState<MemoryEntry[]>([]);
  const [personas, setPersonas] = useState<Persona[]>([]);
  const [draft, setDraft] = useState("");
  const [streaming, setStreaming] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [needsLLM, setNeedsLLM] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);

  useEffect(() => {
    api
      .chat(chatId)
      .then(async (d) => {
        setChat(d.chat);
        setMessages(d.messages);
        setMemory(d.memory);
        setCharacter(await api.character(d.chat.character_id));
        setPersonas(await api.personas());
      })
      .catch((e) => {
        if (e instanceof ApiError && e.status === 401) router.push("/login");
        else setError(e.message);
      });
  }, [chatId, router]);

  useEffect(() => {
    list.current?.scrollTo({ top: list.current.scrollHeight });
  }, [messages, streaming]);

  const persona = personas.find((p) => p.id === chat?.persona_id);

  async function run(kind: "send" | "regenerate", content = "") {
    setError(null);
    setNeedsLLM(false);
    const before = messages;
    setStreaming("");
    const ctrl = new AbortController();
    abort.current = ctrl;
    if (kind === "send" && content) {
      setMessages((m) => [...m, { id: -Date.now(), role: "user", content, created_at: new Date().toISOString() }]);
    }
    if (kind === "regenerate") {
      setMessages((m) => {
        const i = m.map((x) => x.role).lastIndexOf("assistant");
        return i === -1 ? m : m.filter((_, j) => j !== i);
      });
    }
    const handlers = {
      onDelta: (t: string) => setStreaming((s) => (s ?? "") + t),
      onDone: (msg: ChatMessage) => setMessages((m) => [...m, msg]),
      onError: (msg: string, code: string) => {
        if (code === "llm_not_configured") setNeedsLLM(true);
        else setError(msg);
        // The backend keeps the old reply when regenerate fails; show it again.
        if (kind === "regenerate") setMessages(before);
      },
    };
    try {
      if (kind === "send") await api.sendMessage(chatId, content, handlers, ctrl.signal);
      else await api.regenerate(chatId, handlers, ctrl.signal);
    } catch (e) {
      if ((e as Error).name !== "AbortError") setError((e as Error).message);
    } finally {
      setStreaming(null);
      abort.current = null;
    }
  }

  function submit(e?: React.FormEvent) {
    e?.preventDefault();
    const text = draft.trim();
    if (!text || streaming !== null) return;
    setDraft("");
    run("send", text);
  }

  async function patch(p: Partial<Chat>) {
    if (!chat) return;
    setChat({ ...chat, ...p });
    setChat(await api.updateChatSettings(chat.id, p));
  }

  const name = character?.chat_name || character?.name || chat?.title || "";
  const show = (t: string) => fillNames(t, name, persona?.name ?? "kamu");
  const lengthIdx = Math.max(0, lengths.findIndex((l) => l.value === chat?.reply_length));

  return (
    <main className="mx-auto flex h-dvh max-w-2xl flex-col">
      <header className="flex h-14 shrink-0 items-center gap-2 border-b border-hairline-soft px-2">
        <Button asChild variant="ghost" size="icon" aria-label="Kembali"><Link href={character ? `/characters/${character.id}` : "/chats"}><ChevronLeft /></Link></Button>
        <Avatar name={name || "?"} src={character?.avatar_url} size={32} />
        <div className="flex min-w-0 flex-1 flex-col">
          <h1 className="truncate text-[15px] font-medium leading-5">{name}</h1>
          <span className="text-xs text-ink-muted">{streaming !== null ? "sedang menulis…" : `Sebagai ${persona?.name ?? "kamu"}`}</span>
        </div>
        <button onClick={() => setSettingsOpen(true)} className="flex h-8 items-center gap-1.5 rounded-full bg-tag-green px-3 text-xs font-medium text-accent-green">
          {memory.length} memori
        </button>
        <Button variant="ghost" size="icon" aria-label="Pengaturan chat" onClick={() => setSettingsOpen(true)}><SlidersHorizontal /></Button>
      </header>

      <div ref={list} aria-live="polite" className="no-scrollbar flex flex-1 flex-col gap-6 overflow-y-auto px-4 py-6">
        {messages.map((m, i) =>
          m.role === "user" ? (
            <div key={m.id} className="max-w-[85%] self-end rounded-[20px] bg-surface px-4 py-3 text-[17px] leading-relaxed whitespace-pre-wrap">{m.content}</div>
          ) : (
            <div key={m.id} className="flex flex-col gap-2">
              <span className="text-xs font-medium text-ink-muted">{name}</span>
              <Markdown>{show(m.content)}</Markdown>
              {i === messages.length - 1 && streaming === null && (
                <div className="-ml-2 flex gap-1">
                  <Button variant="ghost" size="icon-sm" aria-label="Buat ulang balasan" onClick={() => run("regenerate")}><RotateCcw /></Button>
                  <Button variant="ghost" size="icon-sm" aria-label="Salin" onClick={() => navigator.clipboard?.writeText(show(m.content))}><Copy /></Button>
                </div>
              )}
            </div>
          ),
        )}
        {streaming !== null && (
          <div className="flex flex-col gap-2">
            <span className="text-xs font-medium text-ink-muted">{name}</span>
            {streaming ? <Markdown>{show(streaming)}</Markdown> : <span className="h-6 w-16 animate-pulse rounded-full bg-surface" aria-label="Menunggu balasan" />}
          </div>
        )}
        {needsLLM && (
          <div role="alert" className="flex flex-col gap-3 rounded-[20px] bg-surface-plan p-4">
            <p className="text-sm text-ink-soft">Belum ada koneksi LLM. Hubungkan endpoint OpenAI-compatible milikmu dulu, lalu kirim ulang pesannya.</p>
            <Button asChild size="sm" className="self-start"><Link href="/settings">Buka Pengaturan LLM</Link></Button>
          </div>
        )}
        {error && <p role="alert" className="rounded-md bg-tag-pink px-4 py-3 text-sm text-accent-pink">{error}</p>}
      </div>

      <form onSubmit={submit} className="shrink-0 border-t border-hairline-soft p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]">
        <div className="flex flex-col gap-2 rounded-[20px] border border-hairline-soft bg-surface-control p-2">
          <label className="sr-only" htmlFor="composer">Pesan untuk {name}</label>
          <textarea
            id="composer"
            rows={1}
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.shiftKey) {
                e.preventDefault();
                submit();
              }
            }}
            placeholder={`Balas ${name}…`}
            className="max-h-40 min-h-11 w-full resize-none bg-transparent px-2 py-2.5 text-base outline-none placeholder:text-ink-muted/70"
          />
          <div className="flex items-center gap-1.5">
            <label className="relative">
              <span className="sr-only">Persona</span>
              <select
                value={chat?.persona_id ?? ""}
                onChange={(e) => patch({ persona_id: Number(e.target.value) })}
                className="h-9 appearance-none rounded-full border border-hairline-soft bg-canvas pr-3 pl-3 text-sm text-ink-soft"
              >
                {personas.map((p) => <option key={p.id} value={p.id}>Sebagai {p.name}</option>)}
              </select>
            </label>
            <button type="button" onClick={() => patch({ reply_length: lengths[(lengthIdx + 1) % 3].value })} className="h-9 rounded-full px-3 text-sm text-ink-muted hover:bg-surface-raised" aria-label={`Panjang balasan: ${lengths[lengthIdx].label}`}>
              {lengths[lengthIdx].label}
            </button>
            <span className="flex-1" />
            {streaming !== null ? (
              <Button type="button" size="icon" variant="secondary" aria-label="Hentikan" onClick={() => abort.current?.abort()}><Square /></Button>
            ) : (
              <Button type="submit" size="icon" aria-label="Kirim" disabled={!draft.trim()}><ArrowUp /></Button>
            )}
          </div>
        </div>
      </form>

      {chat && settingsOpen && (
        <ChatSettingsSheet
          onClose={() => setSettingsOpen(false)}
          chat={chat}
          memory={memory}
          onPatch={patch}
          onSaveMemory={async (summary, facts) => {
            await api.saveMemory(chat.id, summary, facts);
            const d = await api.chat(chat.id);
            setChat(d.chat);
            setMemory(d.memory);
          }}
        />
      )}
    </main>
  );
}
