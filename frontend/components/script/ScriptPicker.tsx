"use client";

// Owns: choosing and ordering the scripts a character uses (character editor).

import Link from "next/link";
import { useEffect, useState } from "react";
import { ArrowDown, ArrowUp, ExternalLink, Plus, RefreshCw, Search, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { ScriptTile, scriptMeta } from "@/components/script/ScriptCard";
import { api } from "@/http/client";
import type { Script } from "@/http/types";
import { cn } from "@/lib/utils";

export function ScriptPicker({ attached, onChange, imported, onDropImported }: {
  attached: Script[];
  onChange: (list: Script[]) => void;
  /** entries waiting from an imported Tavern card */
  imported: number;
  onDropImported: () => void;
}) {
  const [open, setOpen] = useState(false);
  const [tab, setTab] = useState<"mine" | "public">("mine");
  const [mine, setMine] = useState<Script[] | null>(null);
  const [pub, setPub] = useState<Script[] | null>(null);
  const [q, setQ] = useState("");

  function loadMine() {
    api.myScripts().then(setMine).catch(() => setMine([]));
  }
  function openPicker() {
    setOpen(true);
    if (mine === null) loadMine();
  }
  useEffect(() => {
    if (!open || tab !== "public") return;
    const t = setTimeout(() => api.scripts({ q }).then(setPub).catch(() => setPub([])), 250);
    return () => clearTimeout(t);
  }, [open, tab, q]);

  const ids = new Set(attached.map((s) => s.id));
  const source = (tab === "mine" ? mine : pub)?.filter((s) => !q || tab === "public" || s.name.toLowerCase().includes(q.toLowerCase()));

  function move(i: number, dir: -1 | 1) {
    const j = i + dir;
    if (j < 0 || j >= attached.length) return;
    const next = [...attached];
    [next[i], next[j]] = [next[j], next[i]];
    onChange(next);
  }

  return (
    <div className="flex flex-col gap-2">
      {attached.map((s, i) => (
        <div key={s.id} className="flex items-center gap-3 rounded-[20px] bg-surface-plan p-3">
          <ScriptTile script={s} />
          <div className="flex min-w-0 flex-1 flex-col">
            <span className="truncate font-medium">{s.name}</span>
            <span className="truncate font-mono text-xs text-ink-muted">{scriptMeta({ ...s, used_by: 0 })}</span>
          </div>
          <Button variant="ghost" size="icon-sm" aria-label={`Move ${s.name} up`} onClick={() => move(i, -1)} disabled={i === 0}><ArrowUp /></Button>
          <Button variant="ghost" size="icon-sm" aria-label={`Move ${s.name} down`} onClick={() => move(i, 1)} disabled={i === attached.length - 1}><ArrowDown /></Button>
          <Button variant="ghost" size="icon-sm" aria-label={`Detach ${s.name}`} onClick={() => onChange(attached.filter((x) => x.id !== s.id))}><X /></Button>
        </div>
      ))}

      {imported > 0 && (
        <div className="flex items-center gap-3 rounded-[20px] border border-dashed border-hairline-strong p-3">
          <ScriptTile script={{ kind: "lorebook", theme: "purple", image_url: null }} />
          <div className="flex flex-1 flex-col">
            <span className="font-medium">Lorebook from the Tavern card</span>
            <span className="text-xs text-ink-muted">{imported} {imported === 1 ? "entry" : "entries"} · saved as a private script when you save the character</span>
          </div>
          <Button variant="ghost" size="icon-sm" aria-label="Discard imported lorebook" onClick={onDropImported}><X /></Button>
        </div>
      )}

      {open ? (
        <div className="flex flex-col gap-3 rounded-[24px] border border-hairline-soft p-4">
          <div className="flex items-center gap-2">
            <div role="tablist" aria-label="Sumber script" className="flex flex-1 gap-1">
              {([["mine", "Mine"], ["public", "Public"]] as const).map(([v, l]) => (
                <button key={v} role="tab" aria-selected={tab === v} onClick={() => setTab(v)}
                  className={cn("h-9 rounded-full px-4 text-sm font-medium", tab === v ? "bg-primary text-on-primary" : "text-ink-muted")}>{l}</button>
              ))}
            </div>
            {tab === "mine" && <Button variant="ghost" size="icon-sm" aria-label="Reload" onClick={() => { setMine(null); loadMine(); }}><RefreshCw /></Button>}
            <Button variant="ghost" size="icon-sm" aria-label="Close" onClick={() => setOpen(false)}><X /></Button>
          </div>
          <div className="relative">
            <Search className="pointer-events-none absolute top-1/2 left-4 size-4 -translate-y-1/2 text-ink-muted" aria-hidden />
            <Input aria-label="Search scripts" value={q} onChange={(e) => setQ(e.target.value)} placeholder="Search scripts" className="h-10 pl-11" />
          </div>
          <div className="flex max-h-80 flex-col gap-1 overflow-y-auto">
            {source === undefined || source === null ? (
              <span className="p-3 text-sm text-ink-muted">Loading…</span>
            ) : source.length === 0 ? (
              <span className="p-3 text-sm text-ink-muted">{tab === "mine" ? "No scripts yet. Create one, then reload this list." : "No public scripts match."}</span>
            ) : source.map((s) => {
              const on = ids.has(s.id);
              return (
                <button key={s.id} disabled={on || attached.length >= 20} onClick={() => onChange([...attached, s])}
                  className="flex items-center gap-3 rounded-[16px] p-2 text-left hover:bg-surface-control disabled:opacity-50">
                  <ScriptTile script={s} className="size-9 rounded-[10px]" />
                  <span className="flex min-w-0 flex-1 flex-col">
                    <span className="truncate text-sm font-medium">{s.name}</span>
                    <span className="truncate font-mono text-xs text-ink-muted">{scriptMeta(s)}{s.owner_name && tab === "public" ? ` · @${s.owner_name}` : ""}</span>
                  </span>
                  <span className="text-xs text-ink-muted">{on ? "Attached" : "Add"}</span>
                </button>
              );
            })}
          </div>
          <Button asChild variant="outline" size="sm" className="self-start">
            <Link href="/scripts/new" target="_blank"><ExternalLink /> New script</Link>
          </Button>
        </div>
      ) : (
        <Button variant="outline" size="md" onClick={openPicker} disabled={attached.length >= 20}><Plus /> Add script</Button>
      )}
    </div>
  );
}
