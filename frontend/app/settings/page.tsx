"use client";

// Settings: Proxy (each user brings their own OpenAI-compatible endpoint;
// the API key is sent once and stored encrypted, the backend only returns a
// hint like sk-…a1b2) and Prompts (named system prompts, one active).

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState, useSyncExternalStore } from "react";
import { ChevronLeft, KeyRound, Loader2, Plus, RefreshCw, Zap } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { BottomNav } from "@/components/layout/BottomNav";
import { PromptsPanel } from "@/components/settings/PromptsPanel";
import { api, ApiError } from "@/http/client";
import type { LLMProbe, LLMProfile, LLMProfileInput } from "@/http/types";
import { cn } from "@/lib/utils";

type Draft = {
  id?: number;
  name: string;
  base_url: string;
  model: string;
  is_active: boolean;
  /** what is stored on the server, for the hint */
  has_api_key: boolean;
  api_key_hint: string;
  /** keep: leave the stored key; set: send newKey; clear: remove it */
  keyMode: "keep" | "set" | "clear";
  newKey: string;
};

const blank: Draft = {
  name: "New proxy", base_url: "", model: "", is_active: false,
  has_api_key: false, api_key_hint: "", keyMode: "set", newKey: "",
};

const presets = [
  { label: "OpenRouter", url: "https://openrouter.ai/api/v1" },
  { label: "DeepSeek", url: "https://api.deepseek.com/v1" },
  { label: "OpenAI", url: "https://api.openai.com/v1" },
  { label: "Local Ollama", url: "http://localhost:11434/v1" },
];

function fromProfile(p: LLMProfile): Draft {
  return { ...p, keyMode: "keep", newKey: "" };
}

function host(url: string) {
  try {
    return new URL(url).host;
  } catch {
    return url;
  }
}

type Note = { tone: "ok" | "error" | "info"; text: string } | null;

type Tab = "proxy" | "prompts";

/** The tab from ?tab=, read on the client (no Suspense boundary needed). */
function tabFromURL(): Tab {
  return typeof window !== "undefined" && new URLSearchParams(window.location.search).get("tab") === "prompts" ? "prompts" : "proxy";
}
const noSubscribe = () => () => {};

export default function SettingsPage() {
  const router = useRouter();
  const [list, setList] = useState<LLMProfile[]>([]);
  const [draft, setDraft] = useState<Draft | null>(null);
  const [models, setModels] = useState<string[]>([]);
  const [busy, setBusy] = useState<"save" | "test" | "models" | null>(null);
  const [note, setNote] = useState<Note>(null);
  const urlTab = useSyncExternalStore(noSubscribe, tabFromURL, () => "proxy" as Tab);
  const [picked, setPicked] = useState<Tab | null>(null);
  const tab = picked ?? urlTab;
  function pickTab(t: Tab) {
    setPicked(t);
    history.replaceState(null, "", t === "prompts" ? "/settings?tab=prompts" : "/settings");
  }

  function load(selectId?: number) {
    api
      .llmProfiles()
      .then((ps) => {
        setList(ps);
        const pick = ps.find((p) => p.id === selectId) ?? ps.find((p) => p.is_active) ?? ps[0];
        setDraft(pick ? fromProfile(pick) : { ...blank });
      })
      .catch((e) => {
        if (e instanceof ApiError && e.status === 401) router.push("/login");
        else setNote({ tone: "error", text: e.message });
      });
  }
  useEffect(load, []); // eslint-disable-line react-hooks/exhaustive-deps

  function set<K extends keyof Draft>(k: K, v: Draft[K]) {
    setDraft((d) => (d ? { ...d, [k]: v } : d));
  }

  function select(d: Draft) {
    setDraft(d);
    setModels([]);
    setNote(null);
  }

  /** The connection as the form describes it right now. */
  function probe(d: Draft): LLMProbe {
    const p: LLMProbe = { base_url: d.base_url, model: d.model };
    if (d.keyMode === "set") p.api_key = d.newKey;
    else if (d.keyMode === "clear") p.api_key = "";
    else if (d.id) p.profile_id = d.id;
    return p;
  }

  async function fetchModels() {
    if (!draft) return;
    setBusy("models");
    setNote(null);
    try {
      const ids = await api.llmModels(probe(draft));
      setModels(ids);
      setNote(ids.length ? { tone: "info", text: `${ids.length} ${ids.length === 1 ? "model" : "models"} available` } : { tone: "info", text: "The provider did not return a model list. Type the model name yourself." });
    } catch (e) {
      setNote({ tone: "error", text: (e as Error).message });
    } finally {
      setBusy(null);
    }
  }

  async function test() {
    if (!draft) return;
    setBusy("test");
    setNote(null);
    try {
      const r = await api.testLLM(probe(draft));
      setNote({ tone: "ok", text: `Connected · ${r.latency_ms} ms${r.reply ? ` · reply: “${r.reply}”` : ""}` });
    } catch (e) {
      setNote({ tone: "error", text: (e as Error).message });
    } finally {
      setBusy(null);
    }
  }

  async function save() {
    if (!draft) return;
    setBusy("save");
    setNote(null);
    const input: LLMProfileInput = {
      name: draft.name, base_url: draft.base_url, model: draft.model, is_active: draft.is_active,
    };
    if (draft.keyMode === "set" && draft.newKey.trim()) input.api_key = draft.newKey;
    if (draft.keyMode === "clear") input.api_key = "";
    try {
      const saved = await api.saveLLMProfile(input, draft.id);
      load(saved.id);
      setNote({ tone: "ok", text: "Saved" });
    } catch (e) {
      setNote({ tone: "error", text: (e as Error).message });
    } finally {
      setBusy(null);
    }
  }

  async function remove() {
    if (!draft?.id) return load();
    await api.deleteLLMProfile(draft.id).catch(() => undefined);
    load();
  }

  async function activate(id: number) {
    await api.activateLLMProfile(id).catch((e) => setNote({ tone: "error", text: e.message }));
    load(id);
  }

  return (
    <main className="mx-auto flex max-w-2xl flex-col gap-6 px-4 pt-5 pb-48">
      <header className="flex items-center gap-2">
        <Button asChild variant="ghost" size="icon" aria-label="Back to profile"><Link href="/personas"><ChevronLeft /></Link></Button>
        <h1 className="display flex-1 text-5xl">Settings</h1>
        {tab === "proxy" && <Button variant="outline" size="sm" onClick={() => select({ ...blank })}><Plus /> New</Button>}
      </header>

      <div role="tablist" aria-label="Settings sections" className="flex gap-1 self-start rounded-full bg-surface-control p-1">
        {([["proxy", "Proxy"], ["prompts", "Prompts"]] as const).map(([v, l]) => (
          <button key={v} role="tab" aria-selected={tab === v} onClick={() => pickTab(v)}
            className={cn("h-9 rounded-full px-4 text-sm font-medium", tab === v ? "bg-primary text-on-primary" : "text-ink-muted")}>{l}</button>
        ))}
      </div>

      {tab === "prompts" ? <PromptsPanel /> : <>
      <section className="flex flex-col gap-2">
        <h2 className="text-lg font-medium">Proxy</h2>
        <p className="text-ink-soft">
          Kepler does not provide a model. Connect your own OpenAI-compatible endpoint: OpenRouter, DeepSeek, a proxy
          such as Command Code, or a local server. The active proxy is used for every chat.
        </p>
      </section>

      {list.length > 0 && (
        <div role="radiogroup" aria-label="Proxies" className="flex flex-col gap-1">
          {list.map((p) => {
            const on = draft?.id === p.id;
            return (
              <div key={p.id} className={cn("flex h-16 items-center gap-3 rounded-full pr-2 pl-4", on ? "bg-primary text-on-primary" : "hover:bg-surface-control")}>
                <button role="radio" aria-checked={on} onClick={() => select(fromProfile(p))} className="flex min-w-0 flex-1 flex-col text-left">
                  <span className="font-medium">{p.name}</span>
                  <span className={cn("truncate font-mono text-xs", on ? "text-on-primary/70" : "text-ink-muted")}>{p.model} · {host(p.base_url)}</span>
                </button>
                {p.is_active ? (
                  <Badge variant="green">Active</Badge>
                ) : (
                  <Button variant={on ? "secondary" : "ghost"} size="sm" onClick={() => activate(p.id)}>Activate</Button>
                )}
              </div>
            );
          })}
        </div>
      )}

      {draft && (
        <section className="flex flex-col gap-5 rounded-[24px] bg-surface-plan p-5">
          <h2 className="text-sm font-medium text-ink-muted">{draft.id ? "Edit proxy" : "New proxy"}</h2>

          <div className="flex flex-col gap-2">
            <Label htmlFor="ln">Proxy name</Label>
            <Input id="ln" value={draft.name} maxLength={60} onChange={(e) => set("name", e.target.value)} />
          </div>

          <div className="flex flex-col gap-2">
            <Label htmlFor="lu">Base URL</Label>
            <Input id="lu" inputMode="url" autoComplete="off" spellCheck={false} placeholder="https://openrouter.ai/api/v1"
              value={draft.base_url} onChange={(e) => set("base_url", e.target.value)} className="font-mono text-sm" />
            <div className="flex flex-wrap gap-2">
              {presets.map((p) => (
                <button key={p.label} type="button" onClick={() => set("base_url", p.url)}
                  className={cn("h-8 rounded-full px-3 text-xs", draft.base_url === p.url ? "bg-ink-bright text-on-primary" : "bg-surface-control text-ink-soft hover:bg-surface")}>
                  {p.label}
                </button>
              ))}
            </div>
            <span className="text-xs text-ink-muted">The part before <code className="font-mono">/chat/completions</code>. A full URL is trimmed automatically. Local addresses only work when the server runs in development mode.</span>
          </div>

          <div className="flex flex-col gap-2">
            <Label htmlFor="lk">API key</Label>
            {draft.has_api_key && draft.keyMode === "keep" ? (
              <div className="flex h-12 items-center gap-3 rounded-[12px] bg-surface-control px-4">
                <KeyRound className="size-4 text-ink-muted" aria-hidden />
                <span className="flex-1 font-mono text-sm">{draft.api_key_hint}</span>
                <Button variant="ghost" size="sm" onClick={() => set("keyMode", "set")}>Replace</Button>
                <Button variant="ghost" size="sm" onClick={() => setDraft({ ...draft, keyMode: "clear", newKey: "" })}>Remove</Button>
              </div>
            ) : (
              <>
                <Input id="lk" type="password" autoComplete="off" spellCheck={false} className="font-mono text-sm"
                  placeholder={draft.keyMode === "clear" ? "The key is removed when you save" : "sk-…"}
                  value={draft.newKey} onChange={(e) => setDraft({ ...draft, keyMode: "set", newKey: e.target.value })} />
                {draft.has_api_key && (
                  <button type="button" className="self-start text-xs text-ink-soft underline underline-offset-4" onClick={() => setDraft({ ...draft, keyMode: "keep", newKey: "" })}>
                    Cancel, keep {draft.api_key_hint}
                  </button>
                )}
              </>
            )}
            <span className="text-xs text-ink-muted">Stored encrypted on the server and never shown again. Leave empty for endpoints without a key.</span>
          </div>

          <div className="flex flex-col gap-2">
            <div className="flex items-center justify-between">
              <Label htmlFor="lm">Model</Label>
              <Button variant="ghost" size="sm" onClick={fetchModels} disabled={busy !== null || !draft.base_url}>
                {busy === "models" ? <Loader2 className="animate-spin" /> : <RefreshCw />} Fetch models
              </Button>
            </div>
            <Input id="lm" list="llm-models" autoComplete="off" spellCheck={false} placeholder="deepseek-chat"
              value={draft.model} onChange={(e) => set("model", e.target.value)} className="font-mono text-sm" />
            <datalist id="llm-models">{models.map((m) => <option key={m} value={m} />)}</datalist>
            {models.length > 0 && (
              <div className="no-scrollbar flex max-h-40 flex-wrap gap-2 overflow-y-auto">
                {models.slice(0, 60).map((m) => (
                  <button key={m} type="button" onClick={() => set("model", m)}
                    className={cn("h-8 rounded-full px-3 font-mono text-xs", draft.model === m ? "bg-ink-bright text-on-primary" : "bg-surface-control text-ink-soft hover:bg-surface")}>
                    {m}
                  </button>
                ))}
              </div>
            )}
          </div>

          <p className="text-xs text-ink-muted">
            The system prompt is no longer part of a proxy. Pick or write one in the{" "}
            <button type="button" className="underline underline-offset-4" onClick={() => pickTab("prompts")}>Prompts</button> tab.
          </p>

          <div className="flex items-center gap-4">
            <div className="flex flex-1 flex-col">
              <Label htmlFor="la">Make this the active proxy</Label>
              <span className="text-xs text-ink-muted">Your first proxy is active automatically.</span>
            </div>
            <Switch id="la" checked={draft.is_active} disabled={list.find((p) => p.id === draft.id)?.is_active}
              onCheckedChange={(v) => set("is_active", v)} />
          </div>

          <Button variant="outline" size="md" onClick={test} disabled={busy !== null || !draft.base_url || !draft.model}>
            {busy === "test" ? <Loader2 className="animate-spin" /> : <Zap />} Test connection
          </Button>
          {note && <NoteLine note={note} />}
        </section>
      )}

      {note && !draft && <NoteLine note={note} />}

      <div className="fixed inset-x-0 bottom-16 z-20 border-t border-hairline-soft bg-canvas/90 p-4 backdrop-blur-md md:bottom-0">
        <div className="mx-auto flex max-w-2xl gap-2">
          <Button variant="secondary" size="md" onClick={remove} disabled={busy !== null}>Remove</Button>
          <Button size="md" className="flex-1" onClick={save} disabled={busy !== null || !draft}>
            {busy === "save" && <Loader2 className="animate-spin" />} Save
          </Button>
        </div>
      </div>
      </>}
      <BottomNav />
    </main>
  );
}

function NoteLine({ note }: { note: NonNullable<Note> }) {
  return (
    <p role="status" className={cn("rounded-md px-4 py-3 text-sm",
      note.tone === "ok" && "bg-tag-green text-accent-green",
      note.tone === "error" && "bg-tag-pink text-accent-pink",
      note.tone === "info" && "bg-surface-control text-ink-soft")}>
      {note.text}
    </p>
  );
}
