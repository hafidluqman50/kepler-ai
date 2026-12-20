"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState, useSyncExternalStore } from "react";
import { Braces, LogOut, Plus, Settings } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { BottomNav } from "@/components/layout/BottomNav";
import { Avatar } from "@/components/character/CharacterArt";
import { ImageField } from "@/components/media/ImageField";
import { signOut } from "@/lib/session";
import { api, ApiError } from "@/http/client";
import type { Persona } from "@/http/types";
import { cn, estimateTokens } from "@/lib/utils";

type Draft = Omit<Persona, "id"> & { id?: number };
const blank: Draft = { name: "Persona baru", description: "", avatar_url: null, is_default: false };

/** True on the onboarding visit right after sign-up (/personas?welcome=1). */
function isWelcome() {
  return typeof window !== "undefined" && new URLSearchParams(window.location.search).has("welcome");
}

export default function PersonasPage() {
  const router = useRouter();
  const [list, setList] = useState<Persona[]>([]);
  const [draft, setDraft] = useState<Draft | null>(null);
  const [status, setStatus] = useState<string | null>(null);
  // Read from the URL without a hydration mismatch (false on the server).
  const welcome = useSyncExternalStore(() => () => {}, isWelcome, () => false);

  function load(selectId?: number) {
    api
      .personas()
      .then((ps) => {
        setList(ps);
        const pick = ps.find((p) => p.id === selectId) ?? ps.find((p) => p.is_default) ?? ps[0];
        setDraft(pick ? { ...pick } : { ...blank });
      })
      .catch((e) => {
        if (e instanceof ApiError && e.status === 401) router.push("/login");
        else setStatus(e.message);
      });
  }
  useEffect(load, []); // eslint-disable-line react-hooks/exhaustive-deps

  async function save() {
    if (!draft) return;
    try {
      const saved = await api.savePersona(
        { name: draft.name, description: draft.description, avatar_url: draft.avatar_url, is_default: draft.is_default },
        draft.id,
      );
      setStatus("Tersimpan");
      // First run after sign-up: the persona is done, go to the home feed.
      if (isWelcome()) return router.push("/explore");
      load(saved.id);
    } catch (e) {
      setStatus(e instanceof Error ? e.message : "Could not save");
    }
  }

  async function remove() {
    if (!draft?.id) return setDraft(null);
    await api.deletePersona(draft.id).catch(() => undefined);
    load();
  }

  return (
    <main className="mx-auto flex max-w-2xl flex-col gap-6 px-4 pt-5 pb-48">
      <header className="flex items-center justify-between">
        <h1 className="display text-5xl">Persona kamu</h1>
        <div className="flex gap-2">
          <Button asChild variant="ghost" size="icon" aria-label="Script saya"><Link href="/scripts"><Braces /></Link></Button>
          <Button asChild variant="ghost" size="icon" aria-label="Pengaturan LLM"><Link href="/settings"><Settings /></Link></Button>
          <Button variant="ghost" size="icon" aria-label="Keluar" onClick={() => { signOut(); router.replace("/"); }}><LogOut /></Button>
          <Button variant="outline" size="sm" onClick={() => setDraft({ ...blank })}><Plus /> Baru</Button>
        </div>
      </header>
      {welcome && (
        <div className="flex items-center gap-3 rounded-[20px] bg-surface-plan p-4">
          <p className="flex-1 text-sm text-ink-soft">Akunmu sudah jadi. Atur personamu dulu, atau lewati dan atur nanti dari Profil.</p>
          <Button asChild variant="ghost" size="sm"><Link href="/explore">Lewati</Link></Button>
        </div>
      )}
      <p className="text-ink-soft">Persona adalah dirimu di dalam cerita. Karakter membaca deskripsi ini untuk tahu siapa yang mereka ajak bicara.</p>

      <div role="radiogroup" aria-label="Pilih persona" className="flex flex-col gap-1">
        {list.map((p) => {
          const on = draft?.id === p.id;
          return (
            <button key={p.id} role="radio" aria-checked={on} onClick={() => setDraft({ ...p })}
              className={cn("flex h-16 items-center gap-3 rounded-full px-3 text-left", on ? "bg-primary text-on-primary" : "hover:bg-surface-control")}>
              <Avatar name={p.name} src={p.avatar_url} size={40} />
              <span className="flex min-w-0 flex-1 flex-col">
                <span className="font-medium">{p.name}</span>
                <span className={cn("truncate text-sm", on ? "text-on-primary/70" : "text-ink-muted")}>{p.description || "Belum ada deskripsi"}</span>
              </span>
              {p.is_default && <Badge variant={on ? "default" : "outline"}>Default</Badge>}
            </button>
          );
        })}
      </div>

      {draft && (
        <section className="flex flex-col gap-5 rounded-[24px] bg-surface-plan p-5">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-medium text-ink-muted">{draft.id ? "Edit persona" : "Persona baru"}</h2>
            <span className="font-mono text-xs text-ink-muted">{estimateTokens(draft.name + draft.description)} token</span>
          </div>
          <div className="flex flex-col gap-2">
            <Label htmlFor="pn">Nama</Label>
            <Input id="pn" value={draft.name} onChange={(e) => setDraft({ ...draft, name: e.target.value })} maxLength={60} />
          </div>
          <ImageField id="pa" label="Avatar" kind="persona" shape="round" value={draft.avatar_url ?? ""}
            onChange={(v) => setDraft({ ...draft, avatar_url: v || null })} />
          <div className="flex flex-col gap-2">
            <Label htmlFor="pd">Tentang kamu</Label>
            <Textarea id="pd" rows={6} value={draft.description} onChange={(e) => setDraft({ ...draft, description: e.target.value })}
              placeholder="Penampilan, sifat, latar belakang, dan hal yang perlu diketahui karakter." />
            <span className="text-xs text-ink-muted">Ditulis ke prompt sebagai bagian “About {draft.name || "kamu"}”. Nama ini menggantikan {"{{user}}"}.</span>
          </div>
          <div className="flex items-center gap-4">
            <div className="flex flex-1 flex-col">
              <Label htmlFor="def">Jadikan default</Label>
              <span className="text-xs text-ink-muted">Dipakai otomatis saat memulai chat baru.</span>
            </div>
            <Switch id="def" checked={draft.is_default} onCheckedChange={(v) => setDraft({ ...draft, is_default: v })} />
          </div>
        </section>
      )}
      {status && <p role="status" className="text-sm text-ink-soft">{status}</p>}

      <div className="fixed inset-x-0 bottom-16 z-20 border-t border-hairline-soft bg-canvas/90 p-4 backdrop-blur-md md:bottom-0">
        <div className="mx-auto flex max-w-2xl gap-2">
          <Button variant="secondary" size="md" onClick={remove}>Hapus</Button>
          <Button size="md" className="flex-1" onClick={save}>Simpan</Button>
        </div>
      </div>
      <BottomNav />
    </main>
  );
}
