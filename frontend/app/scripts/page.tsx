"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { Plus, Search } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { BottomNav } from "@/components/layout/BottomNav";
import { ScriptCard } from "@/components/script/ScriptCard";
import { api, ApiError, token } from "@/http/client";
import type { Script, ScriptKind } from "@/http/types";
import { cn } from "@/lib/utils";

export default function ScriptsPage() {
  const router = useRouter();
  const [tab, setTab] = useState<"mine" | "explore">("mine");
  const [mine, setMine] = useState<Script[] | null>(null);
  const [found, setFound] = useState<Script[] | null>(null);
  const [q, setQ] = useState("");
  const [kind, setKind] = useState<ScriptKind | "">("");
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!token.get()) {
      router.push("/login");
      return;
    }
    api.myScripts().then(setMine).catch((e) => {
      if (e instanceof ApiError && e.status === 401) router.push("/login");
      else setError(e.message);
    });
  }, [router]);

  useEffect(() => {
    if (tab !== "explore") return;
    const t = setTimeout(() => {
      api.scripts({ q, kind: kind || undefined }).then(setFound).catch((e) => setError(e.message));
    }, 250);
    return () => clearTimeout(t);
  }, [tab, q, kind]);

  const list = tab === "mine" ? mine : found;
  return (
    <main className="mx-auto flex max-w-2xl flex-col gap-6 px-4 pt-5 pb-32">
      <header className="flex items-center justify-between gap-3">
        <h1 className="display text-5xl">Script</h1>
        <Button asChild size="sm"><Link href="/scripts/new"><Plus /> Buat script</Link></Button>
      </header>
      <p className="text-ink-soft">Lorebook dan script advanced yang bisa dipasang ke karakter mana pun untuk memperluas dunianya.</p>

      <div role="tablist" aria-label="Daftar script" className="flex gap-1 self-start rounded-full bg-surface-control p-1">
        {([["mine", "Milikku"], ["explore", "Jelajahi"]] as const).map(([v, l]) => (
          <button key={v} role="tab" aria-selected={tab === v} onClick={() => setTab(v)}
            className={cn("h-9 rounded-full px-4 text-sm font-medium", tab === v ? "bg-primary text-on-primary" : "text-ink-muted")}>{l}</button>
        ))}
      </div>

      {tab === "explore" && (
        <div className="flex flex-col gap-3">
          <div className="relative">
            <Search className="pointer-events-none absolute top-1/2 left-4 size-4 -translate-y-1/2 text-ink-muted" aria-hidden />
            <Input aria-label="Cari script" value={q} onChange={(e) => setQ(e.target.value)} placeholder="Cari script publik" className="pl-11" />
          </div>
          <div className="flex gap-2">
            {([["", "Semua"], ["lorebook", "Lorebook"], ["advanced", "Advanced"]] as const).map(([v, l]) => (
              <button key={v} aria-pressed={kind === v} onClick={() => setKind(v)}
                className={cn("h-8 rounded-full px-3 text-xs", kind === v ? "bg-ink-bright text-on-primary" : "bg-surface-control text-ink-soft")}>{l}</button>
            ))}
          </div>
        </div>
      )}

      {error && <p role="alert" className="text-sm text-accent-pink">{error}</p>}
      {list === null ? (
        <div className="flex flex-col gap-3">{[0, 1, 2].map((i) => <div key={i} className="h-20 animate-pulse rounded-[20px] bg-surface-plan" />)}</div>
      ) : list.length === 0 ? (
        <div className="flex flex-col items-start gap-3 rounded-[24px] bg-surface-plan p-6">
          <p className="text-ink-soft">{tab === "mine" ? "Kamu belum punya script. Mulai dari lorebook untuk dunia karaktermu." : "Belum ada script publik yang cocok."}</p>
          {tab === "mine" && <Button asChild size="sm"><Link href="/scripts/new"><Plus /> Buat script</Link></Button>}
        </div>
      ) : (
        <div className="flex flex-col gap-2">{list.map((s) => <ScriptCard key={s.id} script={s} />)}</div>
      )}
      <BottomNav />
    </main>
  );
}
