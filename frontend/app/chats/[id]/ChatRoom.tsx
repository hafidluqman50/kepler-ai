"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { ArrowUp, ChevronLeft, ChevronRight, Copy, Lightbulb, RotateCcw, SlidersHorizontal, Square, StepForward } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Avatar } from "@/components/character/CharacterArt";
import { Markdown } from "@/components/character/Markdown";
import { fillNames } from "@/lib/utils";
import { ChatSettingsSheet } from "@/components/chat/ChatSettingsSheet";
import { TypingDots } from "@/components/chat/TypingDots";
import { Thinking } from "@/components/chat/Thinking";
import { cn } from "@/lib/utils";
import { api, ApiError } from "@/http/client";
import type { Character, Chat, ChatMessage, MemoryEntry, Persona, ReplyLength } from "@/http/types";

const lengths: { value: ReplyLength; label: string }[] = [
  { value: "short", label: "Singkat" },
  { value: "medium", label: "Sedang" },
  { value: "long", label: "Panjang" },
];

export function ChatRoom() {
  const { id } = useParams<{ id: string }>();
  const chatId = id;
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
  const [thinking, setThinking] = useState("");
  // "continue" streams into the newest reply instead of a new bubble.
  const [mode, setMode] = useState<"send" | "regenerate" | "continue" | null>(null);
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
        else if (e instanceof ApiError && (e.status === 400 || e.status === 404)) setError("Chat tidak ditemukan.");
        else setError(e.message);
      });
  }, [chatId, router]);

  useEffect(() => {
    list.current?.scrollTo({ top: list.current.scrollHeight });
  }, [messages, streaming]);

  const persona = personas.find((p) => p.id === chat?.persona_id);

  async function run(kind: "send" | "regenerate" | "continue", content = "") {
    setError(null);
    setNeedsLLM(false);
    setStreaming("");
    setThinking("");
    setMode(kind);
    const ctrl = new AbortController();
    abort.current = ctrl;
    if (kind === "send" && content) {
      setMessages((m) => [...m, { id: -Date.now(), role: "user", content, created_at: new Date().toISOString() }]);
    }
    // regenerate and continue return the updated newest reply; send returns a new one.
    const replaceLast = kind !== "send";
    const handlers = {
      onDelta: (t: string) => setStreaming((s) => (s ?? "") + t),
      onReasoning: (t: string) => setThinking((s) => s + t),
      onDone: (msg: ChatMessage) =>
        setMessages((m) => {
          const last = m[m.length - 1];
          if (replaceLast && last?.role === "assistant" && last.id === msg.id) return [...m.slice(0, -1), msg];
          return [...m, msg];
        }),
      onError: (msg: string, code: string) => {
        if (code === "llm_not_configured") setNeedsLLM(true);
        else setError(msg);
      },
    };
    try {
      if (kind === "send") await api.sendMessage(chatId, content, handlers, ctrl.signal);
      else if (kind === "regenerate") await api.regenerate(chatId, handlers, ctrl.signal);
      else await api.continueReply(chatId, handlers, ctrl.signal);
    } catch (e) {
      if ((e as Error).name !== "AbortError") setError((e as Error).message);
    } finally {
      setStreaming(null);
      setThinking("");
      setMode(null);
      abort.current = null;
    }
  }

  async function swipe(m: ChatMessage, dir: -1 | 1) {
    const count = Math.max(1, m.swipes?.length ?? 0);
    const at = m.swipe_index ?? 0;
    // Past the newest version: write another one.
    if (dir === 1 && at >= count - 1) return run("regenerate");
    const next = at + dir;
    if (next < 0) return;
    setMessages((list) => list.map((x) => (x.id === m.id && x.swipes ? { ...x, swipe_index: next, ...x.swipes[next] } : x)));
    try {
      const saved = await api.selectSwipe(chatId, m.id, next);
      setMessages((list) => list.map((x) => (x.id === m.id ? saved : x)));
    } catch (e) {
      setError((e as Error).message);
      setMessages((list) => list.map((x) => (x.id === m.id ? m : x)));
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
  const thinkOn = !!chat && chat.reasoning !== "off";
  const busy = streaming !== null;

  return (
    <main className="mx-auto flex h-dvh max-w-2xl flex-col">
      <header className="flex h-14 shrink-0 items-center gap-2 border-b border-hairline-soft px-2">
        <Button asChild variant="ghost" size="icon" aria-label="Kembali"><Link href={character ? `/characters/${character.id}` : "/chats"}><ChevronLeft /></Link></Button>
        <Avatar name={name || "?"} src={character?.avatar_url} size={32} />
        <div className="flex min-w-0 flex-1 flex-col">
          <h1 className="truncate text-[15px] font-medium leading-5">{name}</h1>
          <span className="text-xs text-ink-muted">{busy ? (thinking && !streaming ? "sedang berpikir…" : "sedang menulis…") : `Sebagai ${persona?.name ?? "kamu"}`}</span>
        </div>
        <button onClick={() => setSettingsOpen(true)} className="flex h-8 items-center gap-1.5 rounded-full bg-tag-green px-3 text-xs font-medium text-accent-green">
          {memory.length} memori
        </button>
        <Button variant="ghost" size="icon" aria-label="Pengaturan chat" onClick={() => setSettingsOpen(true)}><SlidersHorizontal /></Button>
      </header>

      <div ref={list} aria-live="polite" className="no-scrollbar flex flex-1 flex-col gap-6 overflow-y-auto px-4 py-6">
        {messages.map((m, i) => {
          const newest = i === messages.length - 1;
          if (m.role === "user") {
            return <div key={m.id} className="max-w-[85%] self-end rounded-[20px] bg-surface px-4 py-3 text-[17px] leading-relaxed whitespace-pre-wrap">{m.content}</div>;
          }
          // While regenerating, the newest reply is replaced by the live one;
          // while continuing, the live text is appended to it.
          if (newest && busy && mode === "regenerate") return null;
          const live = newest && busy && mode === "continue";
          const swipes = Math.max(1, m.swipes?.length ?? 0);
          const at = (m.swipe_index ?? 0) + 1;
          return (
            <div key={m.id} className="flex flex-col gap-2">
              <span className="text-xs font-medium text-ink-muted">{name}</span>
              {(m.reasoning || (live && thinking)) && <Thinking text={live && thinking ? `${m.reasoning ?? ""}${m.reasoning ? "\n\n" : ""}${thinking}` : m.reasoning!} live={live && !streaming} />}
              <Markdown>{show(live ? joinLive(m.content, streaming ?? "") : m.content)}</Markdown>
              {live && !streaming && !thinking && <TypingDots />}
              {newest && !busy && (
                <div className="-ml-2 flex flex-wrap items-center gap-1">
                  <Button variant="ghost" size="icon-sm" aria-label="Buat versi lain" onClick={() => run("regenerate")}><RotateCcw /></Button>
                  <Button variant="ghost" size="icon-sm" aria-label="Salin" onClick={() => navigator.clipboard?.writeText(show(m.content))}><Copy /></Button>
                  <span className="flex items-center" aria-label={`Versi ${at} dari ${swipes}`}>
                    <Button variant="ghost" size="icon-sm" aria-label="Versi sebelumnya" disabled={at <= 1} onClick={() => swipe(m, -1)}><ChevronLeft /></Button>
                    <span className="min-w-9 text-center font-mono text-xs text-ink-muted">{at}/{swipes}</span>
                    <Button variant="ghost" size="icon-sm" aria-label={at >= swipes ? "Buat versi baru" : "Versi berikutnya"} onClick={() => swipe(m, 1)}><ChevronRight /></Button>
                  </span>
                  {m.truncated && (
                    <>
                      <span className="ml-1 rounded-full bg-tag-pink px-2 py-0.5 text-xs text-accent-pink">Terpotong</span>
                      <Button variant="secondary" size="sm" className="ml-1 h-8" onClick={() => run("continue")}><StepForward /> Lanjutkan</Button>
                    </>
                  )}
                </div>
              )}
            </div>
          );
        })}
        {busy && mode !== "continue" && (
          <div className="flex flex-col gap-2">
            <span className="text-xs font-medium text-ink-muted">{name}</span>
            {thinking && <Thinking text={thinking} live={!streaming} />}
            {streaming ? <Markdown>{show(streaming)}</Markdown> : !thinking && <TypingDots />}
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
          <div className="flex min-w-0 items-center gap-1">
            <label className="relative min-w-0 shrink">
              <span className="sr-only">Persona</span>
              <select
                value={chat?.persona_id ?? ""}
                onChange={(e) => patch({ persona_id: Number(e.target.value) })}
                className="h-9 w-full max-w-40 appearance-none truncate rounded-full border border-hairline-soft bg-canvas pr-3 pl-3 text-sm text-ink-soft"
              >
                {personas.map((p) => <option key={p.id} value={p.id}>Sebagai {p.name}</option>)}
              </select>
            </label>
            <button
              type="button"
              onClick={() => patch({ reasoning: thinkOn ? "off" : "medium" })}
              aria-pressed={thinkOn}
              title="Minta model berpikir dulu sebelum menjawab. Tingkatnya diatur di pengaturan chat."
              className={cn("flex h-9 shrink-0 items-center gap-1.5 rounded-full px-3 text-sm", thinkOn ? "bg-tag-green text-accent-green" : "text-ink-muted hover:bg-surface-raised")}
            >
              <Lightbulb className="size-4" aria-hidden /> <span className="max-[400px]:sr-only">Berpikir</span>
            </button>
            <button type="button" onClick={() => patch({ reply_length: lengths[(lengthIdx + 1) % 3].value })} className="h-9 shrink-0 rounded-full px-2.5 text-sm text-ink-muted hover:bg-surface-raised" aria-label={`Panjang balasan: ${lengths[lengthIdx].label}`}>
              {lengths[lengthIdx].label}
            </button>
            <span className="min-w-0 flex-1" />
            {streaming !== null ? (
              <Button type="button" size="icon" variant="secondary" className="shrink-0" aria-label="Hentikan" onClick={() => abort.current?.abort()}><Square /></Button>
            ) : (
              <Button type="submit" size="icon" className="shrink-0" aria-label="Kirim" disabled={!draft.trim()}><ArrowUp /></Button>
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

/** Mirrors the server's joinContinuation while text streams in. */
function joinLive(prev: string, next: string) {
  if (!next) return prev;
  if (!prev || /\s$/.test(prev) || /^[\s\p{P}]/u.test(next)) return prev + next;
  return `${prev} ${next}`;
}
