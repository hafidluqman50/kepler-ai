"use client";

// The owner gets the editor; anyone else sees a public script read-only.

import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { ChevronLeft } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { ScriptEditor } from "@/components/script/ScriptEditor";
import { ScriptTile, scriptMeta } from "@/components/script/ScriptCard";
import { api, token } from "@/http/client";
import type { Script } from "@/http/types";

export function ScriptDetail() {
  const { id } = useParams<{ id: string }>();
  const [script, setScript] = useState<Script | null>(null);
  const [meId, setMeId] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    api.script(Number(id)).then(setScript).catch((e: Error) => setError(e.message));
    (token.get() ? api.me().then((u) => u.id) : Promise.resolve(0)).then(setMeId).catch(() => setMeId(0));
  }, [id]);

  if (error) return <p role="alert" className="p-6 text-ink-soft">{error}</p>;
  if (!script || meId === null) return <div className="h-dvh animate-pulse bg-surface-plan" aria-busy />;
  if (script.owner_id === meId) return <ScriptEditor script={script} />;

  return (
    <main className="mx-auto flex max-w-2xl flex-col gap-6 px-4 pt-5 pb-24">
      <Button asChild variant="ghost" className="self-start"><Link href="/scripts"><ChevronLeft /> Script</Link></Button>
      <header className="flex items-center gap-4">
        <ScriptTile script={script} className="size-16 rounded-[16px]" />
        <div className="flex flex-col gap-1">
          <h1 className="display text-4xl">{script.name}</h1>
          <span className="font-mono text-xs text-ink-muted">{scriptMeta(script)}{script.owner_name ? ` · @${script.owner_name}` : ""}</span>
        </div>
      </header>
      {script.description && <p className="text-ink-soft">{script.description}</p>}
      <p className="rounded-[20px] bg-surface-plan p-4 text-sm text-ink-soft">Untuk memakainya, buka editor karaktermu, lalu pilih script ini di bagian Definisi → Script.</p>
      {script.kind === "lorebook" ? (
        <div className="flex flex-col gap-2">
          {(script.entries ?? []).map((e, i) => (
            <details key={e.id ?? i} className="rounded-[20px] bg-surface-plan p-5">
              <summary className="flex cursor-pointer list-none items-center gap-2 font-medium">
                <span className="flex-1">{e.title}</span>
                {e.always_active && <Badge variant="ivory">Selalu aktif</Badge>}
              </summary>
              <div className="mt-3 flex flex-wrap gap-1">{e.keys.map((k) => <span key={k} className="rounded-[6px] border border-hairline-soft px-1.5 font-mono text-xs text-ink-muted">{k}</span>)}</div>
              <p className="mt-3 whitespace-pre-line text-sm text-ink-soft">{e.content}</p>
            </details>
          ))}
        </div>
      ) : (
        <pre className="overflow-x-auto rounded-[20px] bg-surface-plan p-5 font-mono text-[13px] leading-6">{script.code}</pre>
      )}
    </main>
  );
}
