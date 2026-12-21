"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { ChevronDown, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Slider } from "@/components/ui/slider";
import { Textarea } from "@/components/ui/textarea";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { api } from "@/http/client";
import type { Chat, LLMProfile, MemoryEntry, Prompt, PromptPreview, ReasoningLevel } from "@/http/types";
import { cn } from "@/lib/utils";

const reasoningLevels: { value: ReasoningLevel; label: string }[] = [
  { value: "off", label: "Off" },
  { value: "low", label: "Low" },
  { value: "medium", label: "Medium" },
  { value: "high", label: "High" },
];

type Props = {
  onClose: () => void;
  chat: Chat;
  memory: MemoryEntry[];
  onPatch: (p: Partial<Chat>) => Promise<void>;
  onSaveMemory: (summary: string, facts: string[]) => Promise<void>;
};

const sliders: { key: keyof Chat; label: string; min: number; max: number; step: number; hint: string; fmt?: (v: number) => string }[] = [
  { key: "temperature", label: "Temperature", min: 0, max: 2, step: 0.05, hint: "Lower is more focused, higher is more creative.", fmt: (v) => v.toFixed(2) },
  { key: "max_tokens", label: "Max reply tokens", min: 0, max: 4000, step: 50, hint: "0 lets the model decide the length.", fmt: (v) => (v === 0 ? "Auto" : v.toLocaleString("en-US")) },
  { key: "context_size", label: "Context length", min: 4000, max: 128000, step: 4000, hint: "How much history the AI reads. The oldest messages are dropped first.", fmt: (v) => v.toLocaleString("en-US") },
];
const advanced: typeof sliders = [
  { key: "top_p", label: "Top P", min: 0, max: 1, step: 0.01, hint: "", fmt: (v) => v.toFixed(2) },
  { key: "top_k", label: "Top K", min: 0, max: 100, step: 1, hint: "" },
  { key: "repetition_penalty", label: "Rep. penalty", min: 1, max: 2, step: 0.05, hint: "", fmt: (v) => v.toFixed(2) },
  { key: "frequency_penalty", label: "Freq. penalty", min: 0, max: 2, step: 0.05, hint: "", fmt: (v) => v.toFixed(2) },
];

export function ChatSettingsSheet({ onClose, chat, memory, onPatch, onSaveMemory }: Props) {
  const [local, setLocal] = useState(chat);
  const [summary, setSummary] = useState(chat.memory_summary);
  const [facts, setFacts] = useState(memory.map((m) => m.content));
  const [preview, setPreview] = useState<PromptPreview | null>(null);
  const [saving, setSaving] = useState(false);
  // Proxy and prompt are account-wide, so they apply at once (not on Save).
  const [proxies, setProxies] = useState<LLMProfile[] | null>(null);
  const [prompts, setPrompts] = useState<Prompt[] | null>(null);
  const [accountError, setAccountError] = useState<string | null>(null);

  useEffect(() => {
    api.llmProfiles().then(setProxies).catch(() => setProxies([]));
    api.prompts().then(setPrompts).catch(() => setPrompts([]));
  }, []);

  async function pickProxy(id: number) {
    setAccountError(null);
    try {
      await api.activateLLMProfile(id);
      setProxies(await api.llmProfiles());
    } catch (e) {
      setAccountError((e as Error).message);
    }
  }

  async function pickPrompt(id: number | null) {
    setAccountError(null);
    try {
      await api.setActivePrompt(id);
      setPrompts(await api.prompts());
      setPreview(null);
    } catch (e) {
      setAccountError((e as Error).message);
    }
  }

  // The parent mounts this sheet only while it is open, so local state starts
  // fresh from the chat each time it opens.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [onClose]);

  async function save() {
    setSaving(true);
    const { temperature, max_tokens, context_size, top_p, top_k, repetition_penalty, frequency_penalty, author_note, reasoning } = local;
    await onPatch({ temperature, max_tokens, context_size, top_p, top_k, repetition_penalty, frequency_penalty, author_note, reasoning });
    await onSaveMemory(summary, facts);
    setSaving(false);
    onClose();
  }

  const row = (s: (typeof sliders)[number], compact = false) => {
    const v = Number(local[s.key]);
    return (
      <div key={s.key} className={compact ? "grid grid-cols-[104px_1fr_56px] items-center gap-3" : "flex flex-col gap-1.5"}>
        <div className={compact ? "contents" : "flex items-center justify-between"}>
          <Label id={`l-${s.key}`} className={compact ? "text-ink-soft" : ""}>{s.label}</Label>
          {!compact && <span className="rounded-md bg-surface-control px-2 py-0.5 font-mono text-xs text-ink-soft">{s.fmt ? s.fmt(v) : v}</span>}
        </div>
        <Slider aria-labelledby={`l-${s.key}`} min={s.min} max={s.max} step={s.step} value={[v]} onValueChange={([n]) => setLocal({ ...local, [s.key]: n })} />
        {compact ? <span className="text-right font-mono text-xs text-ink-soft">{s.fmt ? s.fmt(v) : v}</span> : <span className="text-xs text-ink-muted">{s.hint}</span>}
      </div>
    );
  };

  return (
    <div className="fixed inset-0 z-40">
      <button aria-label="Close settings" onClick={onClose} className="absolute inset-0 bg-black/60" />
      <section role="dialog" aria-modal="true" aria-label="Chat settings" className="absolute inset-x-0 bottom-0 mx-auto flex max-h-[88dvh] max-w-2xl flex-col rounded-t-[24px] border-t border-hairline-strong bg-surface-plan">
        <div className="flex items-center gap-2 px-5 pt-4">
          <h2 className="flex-1 text-lg font-medium">Chat settings</h2>
          <Button variant="ghost" size="icon-sm" aria-label="Close" onClick={onClose}><X /></Button>
        </div>
        <Tabs defaultValue="gen" className="min-h-0 flex-1 px-5 pt-3" onValueChange={(t) => t === "prompt" && api.promptPreview(chat.id).then(setPreview).catch(() => setPreview(null))}>
          <TabsList>
            <TabsTrigger value="gen">Generation</TabsTrigger>
            <TabsTrigger value="mem">Memory</TabsTrigger>
            <TabsTrigger value="prompt">Prompt preview</TabsTrigger>
          </TabsList>
          <div className="no-scrollbar -mx-5 min-h-0 overflow-y-auto px-5 pb-4">
            <TabsContent value="gen" className="flex flex-col gap-6">
              <div className="flex flex-col gap-3 rounded-[20px] bg-surface-plan p-4">
                <AccountPicker
                  id="proxy" label="Proxy" manage="/settings"
                  value={proxies?.find((p) => p.is_active)?.id ?? ""}
                  options={(proxies ?? []).map((p) => ({ value: p.id, label: `${p.name} · ${p.model}` }))}
                  empty={proxies === null ? "Loading…" : "No proxy yet"}
                  onChange={(v) => v !== "" && pickProxy(Number(v))}
                />
                <AccountPicker
                  id="prompt" label="Prompt" manage="/settings?tab=prompts"
                  value={prompts?.find((p) => p.is_active)?.id ?? ""}
                  options={[{ value: "", label: "Kepler default" }, ...(prompts ?? []).map((p) => ({ value: p.id, label: p.title }))]}
                  onChange={(v) => pickPrompt(v === "" ? null : Number(v))}
                />
                <span className="text-xs text-ink-muted">Proxy and prompt apply to all your chats and change right away.</span>
                {accountError && <span role="alert" className="text-xs text-accent-pink">{accountError}</span>}
              </div>
              <div className="flex flex-col gap-2">
                <span id="l-reasoning" className="text-sm font-medium">Thinking mode</span>
                <div role="radiogroup" aria-labelledby="l-reasoning" className="grid grid-cols-4 gap-1 rounded-full bg-surface-control p-1">
                  {reasoningLevels.map((l) => (
                    <button
                      key={l.value}
                      type="button"
                      role="radio"
                      aria-checked={local.reasoning === l.value}
                      onClick={() => setLocal({ ...local, reasoning: l.value })}
                      className={cn("h-9 rounded-full text-sm", local.reasoning === l.value ? "bg-primary text-on-primary" : "text-ink-muted hover:text-ink")}
                    >
                      {l.label}
                    </button>
                  ))}
                </div>
                <p className="text-xs text-ink-muted">
                  Reasoning models (DeepSeek R1, o-series, Claude, Gemini, Qwen3) think before they answer, and their thinking shows above the reply. Models that don’t support it may reject the request; turn it off if you see an error.
                </p>
              </div>
              {sliders.map((s) => row(s))}
              <div className="flex flex-col gap-2">
                <Label htmlFor="an">Author’s note</Label>
                <Textarea id="an" rows={3} value={local.author_note} onChange={(e) => setLocal({ ...local, author_note: e.target.value })} placeholder="Inserted near the end of the prompt, e.g. keep replies warm." />
              </div>
              <details className="rounded-[20px] bg-surface-control p-4">
                <summary className="cursor-pointer text-sm font-medium">Advanced</summary>
                <div className="mt-4 flex flex-col gap-3">{advanced.map((s) => row(s, true))}</div>
              </details>
            </TabsContent>
            <TabsContent value="mem" className="flex flex-col gap-4">
              <div className="flex flex-col gap-2">
                <Label htmlFor="sum">Chat summary</Label>
                <Textarea id="sum" rows={4} value={summary} onChange={(e) => setSummary(e.target.value)} />
                <span className="text-xs text-ink-muted">Always sent to the AI. Edit it if something is wrong.</span>
              </div>
              <span className="text-sm font-medium">Memory entries</span>
              {facts.map((f, i) => (
                <div key={i} className="flex gap-2">
                  <span className="w-16 pt-3 font-mono text-xs text-ink-muted">MEM-{String(i + 1).padStart(3, "0")}</span>
                  <Textarea rows={2} value={f} onChange={(e) => setFacts(facts.map((x, j) => (j === i ? e.target.value : x)))} className="min-h-0" />
                  <Button variant="ghost" size="icon-sm" aria-label={`Remove MEM-${i + 1}`} onClick={() => setFacts(facts.filter((_, j) => j !== i))}><X /></Button>
                </div>
              ))}
              <Button variant="outline" onClick={() => setFacts([...facts, ""])}>Add entry</Button>
            </TabsContent>
            <TabsContent value="prompt" className="flex flex-col gap-3">
              {!preview ? (
                <p className="text-sm text-ink-muted">Loading…</p>
              ) : (
                <>
                  <p className="text-sm">
                    <span className="text-ink-muted">Prompt: </span><span className="font-medium">{preview.prompt_title}</span>
                  </p>
                  <p className="font-mono text-xs text-ink-soft">
                    ~{preview.total_tokens.toLocaleString("en-US")} tokens · {preview.dropped_messages} old messages dropped
                    {preview.active_lore?.length ? ` · lore: ${preview.active_lore.join(", ")}` : ""}
                  </p>
                  <div className="flex flex-wrap gap-1.5">
                    {preview.sections.map((s) => (
                      <span key={s.name} className="rounded-full bg-surface-control px-2.5 py-1 font-mono text-xs text-ink-soft">{s.name} · {s.tokens}</span>
                    ))}
                  </div>
                  {(preview.scripts ?? []).length > 0 && (
                    <ul className="flex flex-col gap-1.5" aria-label="Scripts that ran">
                      {preview.scripts!.map((sc, i) => (
                        <li key={i} className="flex flex-col gap-1 rounded-xl bg-surface-control px-3 py-2 text-xs">
                          <span className="flex items-center gap-2">
                            <span className={sc.error ? "size-1.5 rounded-full bg-accent-pink" : "size-1.5 rounded-full bg-accent-green"} aria-hidden />
                            <span className="flex-1 font-medium text-ink">{sc.name}</span>
                            <span className="font-mono text-ink-muted">{sc.kind === "advanced" ? `${sc.duration_ms ?? 0} ms` : `${sc.active?.length ?? 0} active`}</span>
                          </span>
                          {sc.error && <span className="text-accent-pink">{sc.error}</span>}
                          {sc.active && sc.active.length > 0 && <span className="text-ink-muted">{sc.active.join(", ")}</span>}
                          {sc.logs && sc.logs.length > 0 && <pre className="overflow-x-auto font-mono text-ink-muted">{sc.logs.join("\n")}</pre>}
                        </li>
                      ))}
                    </ul>
                  )}
                  {preview.messages.map((m, i) => (
                    <div key={i} className="rounded-xl bg-canvas p-3">
                      <span className="font-mono text-xs text-ink-muted">{m.role}</span>
                      <pre className="mt-1 font-mono text-xs leading-relaxed whitespace-pre-wrap text-ink-soft">{m.content}</pre>
                    </div>
                  ))}
                </>
              )}
            </TabsContent>
          </div>
        </Tabs>
        <div className="border-t border-hairline-soft p-4">
          <Button size="md" className="w-full" onClick={save} disabled={saving}>{saving ? "Saving…" : "Save"}</Button>
        </div>
      </section>
    </div>
  );
}

function AccountPicker({ id, label, manage, value, options, empty, onChange }: {
  id: string;
  label: string;
  manage: string;
  value: number | "";
  options: { value: number | ""; label: string }[];
  empty?: string;
  onChange: (v: string) => void;
}) {
  return (
    <div className="grid grid-cols-[64px_1fr_auto] items-center gap-3">
      <Label htmlFor={`pick-${id}`}>{label}</Label>
      <label className="relative min-w-0">
        <select
          id={`pick-${id}`}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          disabled={options.length === 0}
          className="h-10 w-full appearance-none truncate rounded-full border border-hairline-soft bg-surface-control pr-9 pl-4 text-sm text-ink"
        >
          {options.length === 0 && <option value="">{empty}</option>}
          {options.map((o) => <option key={String(o.value)} value={o.value}>{o.label}</option>)}
        </select>
        <ChevronDown aria-hidden className="pointer-events-none absolute top-1/2 right-3 size-4 -translate-y-1/2 text-ink-muted" />
      </label>
      <Link href={manage} className="text-xs text-ink-soft underline underline-offset-4">Manage</Link>
    </div>
  );
}
