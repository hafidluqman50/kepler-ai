"use client";

// Owns: the create/edit form for a script (lorebook entries or advanced
// JavaScript with a test run). Used by /scripts/new and /scripts/[id].
// Does not own: loading the script, or attaching it to characters
// (that happens in the character editor).

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useRef, useState } from "react";
import { ArrowLeft, BookOpen, Braces, Check, ChevronDown, Loader2, Play, Plus, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { api, ApiError } from "@/http/client";
import type { Script, ScriptEntry, ScriptInput, ScriptKind, ScriptMessage, ScriptRunOutput } from "@/http/types";
import { scriptStarter, scriptThemes, themeGradient, themeOf } from "@/lib/scripts";
import { cn, estimateTokens } from "@/lib/utils";

type Entry = ScriptEntry & { keyText: string; open: boolean };

function toEntry(e: ScriptEntry, open = false): Entry {
  return { ...e, keys: e.keys ?? [], keyText: (e.keys ?? []).join(", "), open };
}

const blankEntry = (): Entry => toEntry({ title: "", keys: [], content: "", always_active: false, enabled: true, priority: 0 }, true);

const sampleChat = `char: *Mira mengelap cangkir.* Selamat datang di Kedai Senja.
user: Di luar hujan deras sekali.`;

function parseSample(text: string): ScriptMessage[] {
  return text.split("\n").map((l) => l.trim()).filter(Boolean).map((l) => {
    const m = /^(user|char)\s*:\s*(.*)$/i.exec(l);
    return m ? { role: m[1].toLowerCase() as ScriptMessage["role"], text: m[2] } : { role: "user", text: l };
  });
}

export function ScriptEditor({ script }: { script?: Script }) {
  const router = useRouter();
  const [name, setName] = useState(script?.name ?? "");
  const [kind, setKind] = useState<ScriptKind>(script?.kind ?? "lorebook");
  const [theme, setTheme] = useState(script?.theme ?? "purple");
  const [description, setDescription] = useState(script?.description ?? "");
  const [imageUrl, setImageUrl] = useState(script?.image_url ?? "");
  const [depth, setDepth] = useState(script?.message_depth ?? 3);
  const [isPublic, setIsPublic] = useState(script?.is_public ?? false);
  const [entries, setEntries] = useState<Entry[]>(() => (script?.entries ?? []).map((e) => toEntry(e)));
  const [code, setCode] = useState(script?.code || scriptStarter);
  const [busy, setBusy] = useState<"save" | "delete" | null>(null);
  const [error, setError] = useState<string | null>(null);

  const canSave = name.trim().length > 0 && busy === null;
  const tokens = entries.reduce((a, e) => a + estimateTokens(e.content), 0);

  function updateEntry(i: number, patch: Partial<Entry>) {
    setEntries((list) => list.map((e, j) => (j === i ? { ...e, ...patch } : e)));
  }

  async function save() {
    setBusy("save");
    setError(null);
    const input: ScriptInput = {
      name, kind, theme, description, image_url: imageUrl.trim() || null, message_depth: depth, is_public: isPublic,
      code: kind === "advanced" ? code : "",
      entries: kind === "lorebook"
        ? entries.map((e) => ({
          title: e.title, content: e.content, always_active: e.always_active, enabled: e.enabled, priority: e.priority,
          keys: e.keyText.split(",").map((k) => k.trim()).filter(Boolean),
        }))
        : [],
    };
    try {
      await api.saveScript(input, script?.id);
      router.push("/scripts");
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) return router.push("/login");
      setError((e as Error).message);
      setBusy(null);
    }
  }

  async function remove() {
    if (!script) return;
    setBusy("delete");
    try {
      await api.deleteScript(script.id);
      router.push("/scripts");
    } catch (e) {
      setError((e as Error).message);
      setBusy(null);
    }
  }

  return (
    <main className="mx-auto min-h-dvh max-w-6xl px-4 pt-5 pb-36 md:grid md:grid-cols-[220px_1fr] md:gap-12 md:px-6 md:pt-10">
      <aside className="mb-6 flex flex-col gap-6 md:mb-0">
        <h1 className="display hidden text-5xl md:block">{script ? "Edit script" : "Script baru"}</h1>
        <nav aria-label="Script" className="flex gap-1 md:flex-col">
          <Button asChild variant="ghost" className="justify-start"><Link href="/scripts"><ArrowLeft /> Script</Link></Button>
          {kind === "advanced" && <Button asChild variant="ghost" className="justify-start"><a href="#referensi"><BookOpen /> Dokumentasi</a></Button>}
        </nav>
      </aside>

      <div className="flex max-w-3xl flex-col gap-8">
        <header className="flex flex-col gap-2">
          <h2 className="display text-4xl">{script ? script.name || "Script" : "Buat script"}</h2>
          <p className="text-ink-soft">Perluas dunia karakter dengan entri lorebook, atau JavaScript untuk kendali penuh. Satu script bisa dipakai banyak karakter.</p>
        </header>

        <Field id="sn" label="Nama script" required count={`${name.length}/100`}>
          <Input id="sn" value={name} maxLength={100} onChange={(e) => setName(e.target.value)} placeholder="Beri nama script ini" />
        </Field>

        <div className="flex flex-col gap-2">
          <span className="text-sm font-medium">Tipe script</span>
          <div role="radiogroup" aria-label="Tipe script" className="grid gap-3 sm:grid-cols-2">
            {([
              ["lorebook", "Lorebook", "Entri dunia yang muncul saat kata kuncinya disebut", BookOpen],
              ["advanced", "Advanced", "JavaScript untuk kendali penuh atas prompt", Braces],
            ] as const).map(([v, label, hint, Icon]) => {
              const on = kind === v;
              return (
                <button key={v} role="radio" aria-checked={on} onClick={() => setKind(v)}
                  className={cn("flex items-center gap-4 rounded-[20px] border p-4 text-left", on ? "border-ink bg-surface-control" : "border-hairline-soft hover:bg-surface-plan")}>
                  <span className="grid size-11 shrink-0 place-items-center rounded-[12px] text-white" style={{ background: on ? themeGradient(theme) : "#252529" }}><Icon className="size-5" /></span>
                  <span className="flex flex-1 flex-col gap-0.5"><span className="font-medium">{label}</span><span className="text-sm text-ink-muted">{hint}</span></span>
                  <span className={cn("grid size-5 place-items-center rounded-full border", on ? "border-ink bg-ink" : "border-hairline-strong")}>{on && <span className="size-2 rounded-full bg-canvas" />}</span>
                </button>
              );
            })}
          </div>
          {script && script.kind !== kind && <p className="text-xs text-accent-pink">Mengganti tipe akan menghapus {script.kind === "lorebook" ? "entri lorebook" : "kode"} script ini saat disimpan.</p>}
        </div>

        <div className="flex flex-col gap-3">
          <div className="flex items-center justify-between"><span className="text-sm font-medium">Tema</span><span className="text-sm text-ink-muted">{themeOf(theme).label}</span></div>
          <div role="radiogroup" aria-label="Tema" className="flex flex-wrap gap-2.5">
            {scriptThemes.map((t) => (
              <button key={t.id} role="radio" aria-checked={theme === t.id} aria-label={t.label} onClick={() => setTheme(t.id)}
                className={cn("grid size-10 place-items-center rounded-full ring-offset-2 ring-offset-canvas", theme === t.id && "ring-2 ring-ink")}
                style={{ background: themeGradient(t.id) }}>
                {theme === t.id && <Check className="size-4 text-white" />}
              </button>
            ))}
          </div>
        </div>

        <Field id="sd" label="Deskripsi" optional count={`${description.length}/500`}>
          <Textarea id="sd" rows={4} maxLength={500} value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Jelaskan apa yang dilakukan script ini…" />
        </Field>

        <Field id="si" label="Gambar" optional hint="Tempel URL gambar. Unggah langsung belum tersedia.">
          <div className="flex gap-3">
            {imageUrl.trim() ? (
              // eslint-disable-next-line @next/next/no-img-element
              <img src={imageUrl} alt="" className="size-12 shrink-0 rounded-[12px] object-cover" />
            ) : (
              <span className="size-12 shrink-0 rounded-[12px]" style={{ background: themeGradient(theme) }} aria-hidden />
            )}
            <Input id="si" inputMode="url" value={imageUrl} onChange={(e) => setImageUrl(e.target.value)} placeholder="https://…" />
          </div>
        </Field>

        <div className="flex items-center gap-4">
          <div className="flex flex-1 flex-col gap-1">
            <Label htmlFor="depth">Message depth <span className="text-accent-pink">*</span></Label>
            <span className="text-sm text-ink-muted">
              {kind === "lorebook"
                ? "Berapa pesan terakhir yang dicek kata kuncinya, dari yang terbaru. Pilih 1 sampai 10."
                : "Berapa pesan terakhir yang bisa dibaca script lewat context.chat.last_messages. Pilih 1 sampai 10."}
            </span>
          </div>
          <Input id="depth" type="number" min={1} max={10} value={depth} className="h-12 w-20 text-center text-lg"
            onChange={(e) => setDepth(Math.min(10, Math.max(1, Number(e.target.value) || 1)))} />
        </div>

        <div className="flex items-center gap-4 rounded-[20px] bg-surface-plan p-4">
          <div className="flex flex-1 flex-col gap-0.5">
            <Label htmlFor="spub">Publik</Label>
            <span className="text-xs text-ink-muted">Pembuat lain bisa melihat isinya dan memasangnya di karakter mereka.</span>
          </div>
          <Switch id="spub" checked={isPublic} onCheckedChange={setIsPublic} />
        </div>

        {kind === "lorebook" ? (
          <section className="flex flex-col gap-3">
            <div className="flex items-end justify-between">
              <div className="flex flex-col gap-1">
                <h3 className="text-lg font-medium">Entri ({entries.length})</h3>
                <p className="text-sm text-ink-muted">Entri hanya dikirim ke AI saat kata kuncinya muncul, jadi hemat token. Prioritas lebih tinggi ditaruh lebih dulu.</p>
              </div>
              <span className="shrink-0 font-mono text-xs text-ink-muted">{tokens} token</span>
            </div>
            {entries.map((e, i) => (
              <div key={i} className="overflow-hidden rounded-[20px] bg-surface-plan">
                <button className="flex w-full items-center gap-3 p-4 text-left" aria-expanded={e.open} onClick={() => updateEntry(i, { open: !e.open })}>
                  <span className={cn("size-2 shrink-0 rounded-full", e.enabled ? "bg-accent-green" : "bg-ink-muted")} aria-hidden />
                  <span className={cn("flex-1 truncate font-medium", !e.title && "text-ink-muted")}>{e.title || `Entri ${i + 1}`}</span>
                  {e.always_active && <Badge variant="ivory">Selalu aktif</Badge>}
                  {e.priority !== 0 && <span className="font-mono text-xs text-ink-muted">P{e.priority}</span>}
                  <ChevronDown className={cn("size-4 text-ink-muted transition-transform", e.open && "rotate-180")} />
                </button>
                {e.open && (
                  <div className="flex flex-col gap-3 border-t border-hairline-soft p-4">
                    <Input aria-label="Judul entri" value={e.title} maxLength={120} onChange={(ev) => updateEntry(i, { title: ev.target.value })} placeholder="Judul entri, mis. Gunung Senja" />
                    <Input aria-label="Kata kunci" value={e.keyText} onChange={(ev) => updateEntry(i, { keyText: ev.target.value })} placeholder="kata kunci, pisahkan dengan koma" className="font-mono text-sm" disabled={e.always_active} />
                    <Textarea aria-label="Isi entri" rows={4} value={e.content} maxLength={8000} onChange={(ev) => updateEntry(i, { content: ev.target.value })} placeholder="Apa yang perlu diketahui AI saat topik ini muncul." />
                    <div className="flex flex-wrap items-center gap-x-5 gap-y-3 text-sm">
                      <label className="flex items-center gap-2"><Switch checked={e.always_active} onCheckedChange={(v) => updateEntry(i, { always_active: v })} /> Selalu aktif</label>
                      <label className="flex items-center gap-2"><Switch checked={e.enabled} onCheckedChange={(v) => updateEntry(i, { enabled: v })} /> Aktif</label>
                      <label className="flex items-center gap-2">Prioritas
                        <Input type="number" min={-100} max={100} value={e.priority} className="h-9 w-20"
                          onChange={(ev) => updateEntry(i, { priority: Math.max(-100, Math.min(100, Number(ev.target.value) || 0)) })} />
                      </label>
                      <span className="flex-1" />
                      <span className="font-mono text-xs text-ink-muted">{estimateTokens(e.content)} token</span>
                      <Button variant="ghost" size="icon-sm" aria-label="Hapus entri" onClick={() => setEntries((l) => l.filter((_, j) => j !== i))}><Trash2 /></Button>
                    </div>
                  </div>
                )}
              </div>
            ))}
            <Button variant="outline" size="md" onClick={() => setEntries((l) => [...l.map((x) => ({ ...x, open: false })), blankEntry()])}><Plus /> Tambah entri</Button>
          </section>
        ) : (
          <AdvancedSection code={code} setCode={setCode} depth={depth} />
        )}

        {error && <p role="alert" className="rounded-md bg-tag-pink px-4 py-3 text-sm text-accent-pink">{error}</p>}
      </div>

      <footer className="fixed inset-x-0 bottom-0 z-20 border-t border-hairline-soft bg-canvas/90 backdrop-blur-md">
        <div className="mx-auto flex max-w-6xl justify-end gap-2 p-4 pb-[max(1rem,env(safe-area-inset-bottom))] md:px-6">
          {script && <Button variant="secondary" size="md" onClick={remove} disabled={busy !== null}>{busy === "delete" ? "Menghapus…" : "Hapus"}</Button>}
          <Button size="md" onClick={save} disabled={!canSave} className="flex-1 md:flex-none">
            {busy === "save" && <Loader2 className="animate-spin" />} {script ? "Simpan perubahan" : "Buat script"}
          </Button>
        </div>
      </footer>
    </main>
  );
}

function AdvancedSection({ code, setCode, depth }: { code: string; setCode: (v: string) => void; depth: number }) {
  const ref = useRef<HTMLTextAreaElement>(null);
  const [sample, setSample] = useState(sampleChat);
  const [personality, setPersonality] = useState("Hangat, sedikit usil.");
  const [scenario, setScenario] = useState("Kedai kopi yang hanya muncul saat hujan.");
  const [running, setRunning] = useState(false);
  const [out, setOut] = useState<ScriptRunOutput | null>(null);
  const [runError, setRunError] = useState<string | null>(null);

  function onKeyDown(e: React.KeyboardEvent<HTMLTextAreaElement>) {
    if (e.key !== "Tab") return;
    e.preventDefault();
    const el = e.currentTarget;
    const { selectionStart: s, selectionEnd: end } = el;
    setCode(code.slice(0, s) + "  " + code.slice(end));
    requestAnimationFrame(() => el.setSelectionRange(s + 2, s + 2));
  }

  async function run() {
    setRunning(true);
    setRunError(null);
    try {
      setOut(await api.runScript({ code, message_depth: depth, char_name: "Mira", user_name: "Raka", personality, scenario, messages: parseSample(sample) }));
    } catch (e) {
      setRunError((e as Error).message);
      setOut(null);
    } finally {
      setRunning(false);
    }
  }

  const lines = code.split("\n").length;
  return (
    <section className="flex flex-col gap-6">
      <div className="flex flex-col gap-2">
        <div className="flex items-center justify-between">
          <Label htmlFor="code">Kode</Label>
          <span className="font-mono text-xs text-ink-muted">{new Blob([code]).size.toLocaleString("id-ID")} / 20.000 byte</span>
        </div>
        <div className="flex overflow-hidden rounded-[20px] border border-hairline-soft bg-surface-plan">
          <pre aria-hidden className="select-none border-r border-hairline-soft px-3 py-4 text-right font-mono text-xs leading-6 text-ink-muted">
            {Array.from({ length: lines }, (_, i) => i + 1).join("\n")}
          </pre>
          <textarea id="code" ref={ref} value={code} onChange={(e) => setCode(e.target.value)} onKeyDown={onKeyDown}
            spellCheck={false} autoCapitalize="off" autoComplete="off" rows={Math.max(14, lines + 1)} wrap="off"
            className="block w-full resize-none overflow-x-auto bg-transparent p-4 font-mono text-[13px] leading-6 outline-none" />
        </div>
        <span className="text-xs text-ink-muted">Berjalan di server sebelum tiap balasan, dalam sandbox tanpa jaringan dan file, dengan batas waktu 150 ms. Kalau script error, balasan tetap dikirim tanpa perubahan dari script ini.</span>
      </div>

      <div className="flex flex-col gap-4 rounded-[24px] bg-surface-plan p-5">
        <div className="flex items-center justify-between">
          <h3 className="font-medium">Uji coba</h3>
          <Button size="sm" onClick={run} disabled={running}>{running ? <Loader2 className="animate-spin" /> : <Play />} Jalankan</Button>
        </div>
        <div className="flex flex-col gap-2">
          <Label htmlFor="sample">Contoh chat</Label>
          <Textarea id="sample" rows={3} value={sample} onChange={(e) => setSample(e.target.value)} className="font-mono text-sm" />
          <span className="text-xs text-ink-muted">Satu pesan per baris, diawali <code className="font-mono">user:</code> atau <code className="font-mono">char:</code>. Hanya {depth} pesan terakhir yang dikirim ke script.</span>
        </div>
        <div className="grid gap-3 sm:grid-cols-2">
          <div className="flex flex-col gap-2"><Label htmlFor="sp">Kepribadian</Label><Input id="sp" value={personality} onChange={(e) => setPersonality(e.target.value)} /></div>
          <div className="flex flex-col gap-2"><Label htmlFor="ss">Skenario</Label><Input id="ss" value={scenario} onChange={(e) => setScenario(e.target.value)} /></div>
        </div>
        {runError && <p role="alert" className="rounded-md bg-tag-pink px-4 py-3 text-sm text-accent-pink">{runError}</p>}
        {out && (
          <div role="status" className="flex flex-col gap-3 border-t border-hairline-soft pt-4 text-sm">
            {out.error ? (
              <p className="rounded-md bg-tag-pink px-4 py-3 text-accent-pink">{out.error}</p>
            ) : (
              <p className="text-accent-green">Berhasil · {out.duration_ms} ms</p>
            )}
            {!out.error && <Result label="Kepribadian" value={out.personality} changed={out.personality !== personality} />}
            {!out.error && <Result label="Skenario" value={out.scenario} changed={out.scenario !== scenario} />}
            {(out.world_info ?? []).length > 0 && (
              <div className="flex flex-col gap-1"><span className="text-ink-muted">World info ditambahkan</span>
                {out.world_info!.map((w, i) => <p key={i} className="rounded-md bg-surface-control px-3 py-2">{w}</p>)}
              </div>
            )}
            {(out.logs ?? []).length > 0 && (
              <div className="flex flex-col gap-1"><span className="text-ink-muted">console.log</span>
                <pre className="overflow-x-auto rounded-md bg-surface-control px-3 py-2 font-mono text-xs">{out.logs!.join("\n")}</pre>
              </div>
            )}
          </div>
        )}
      </div>

      <details id="referensi" className="rounded-[24px] bg-surface-plan p-5" open>
        <summary className="cursor-pointer font-medium">Referensi API</summary>
        <dl className="mt-4 grid gap-3 text-sm">
          {[
            ["context.chat.last_message", "Teks pesan terbaru (biasanya pesan user)."],
            ["context.chat.last_messages", "Array pesan terakhir sesuai message depth, yang lama dulu: { role: \"user\" | \"char\", text }."],
            ["context.chat.message_count", "Jumlah semua pesan di chat ini."],
            ["context.character.name", "Nama karakter ({{char}})."],
            ["context.character.personality", "Kepribadian. Ubah untuk balasan ini saja."],
            ["context.character.scenario", "Skenario. Ubah untuk balasan ini saja."],
            ["context.user.name", "Nama persona user ({{user}})."],
            ["context.world_info.push(teks)", "Tambah world info (maks. 20 item, 4.000 karakter per item)."],
            ["console.log(...)", "Catatan untuk uji coba dan prompt preview."],
          ].map(([k, v]) => (
            <div key={k} className="grid gap-1 sm:grid-cols-[260px_1fr]">
              <dt className="font-mono text-xs text-ink">{k}</dt><dd className="text-ink-muted">{v}</dd>
            </div>
          ))}
        </dl>
        <p className="mt-4 text-xs text-ink-muted">Script berjalan berurutan sesuai urutan di karakter; script berikutnya melihat perubahan dari script sebelumnya. Tidak ada fetch, require, setTimeout, atau akses file.</p>
      </details>
    </section>
  );
}

function Result({ label, value, changed }: { label: string; value: string; changed: boolean }) {
  return (
    <div className="flex flex-col gap-1">
      <span className="flex items-center gap-2 text-ink-muted">{label} {changed ? <Badge variant="green">berubah</Badge> : <span className="text-xs">tidak berubah</span>}</span>
      {changed && <p className="whitespace-pre-line rounded-md bg-surface-control px-3 py-2">{value}</p>}
    </div>
  );
}

function Field({ id, label, required, optional, count, hint, children }: {
  id: string; label: string; required?: boolean; optional?: boolean; count?: string; hint?: string; children: React.ReactNode;
}) {
  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center justify-between">
        <Label htmlFor={id}>{label}{required && <span className="text-accent-pink"> *</span>}{optional && <span className="font-normal text-ink-muted"> (opsional)</span>}</Label>
        {count && <span className="font-mono text-xs text-ink-muted">{count}</span>}
      </div>
      {children}
      {hint && <span className="text-xs text-ink-muted">{hint}</span>}
    </div>
  );
}
