"use client";

// Owns: the create/edit form for a character (General + Definition), its
// live preview card and token counts. Used by /characters/new and
// /characters/[id]/edit. Does not own: fetching the character to edit.

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useRef, useState } from "react";
import {
  ArrowLeft, ArrowRight, Bold, FileUp, Heading2, ImagePlus, Italic, List, Minus, Plus, Quote, Trash2, X,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { CharacterArt } from "@/components/character/CharacterArt";
import { Markdown } from "@/components/character/Markdown";
import { api, ApiError } from "@/http/client";
import type { Character, Script } from "@/http/types";
import { ScriptPicker } from "@/components/script/ScriptPicker";
import { ImageField, uploadImage } from "@/components/media/ImageField";
import { readTavernCard } from "@/lib/tavern";
import { cn, estimateTokens } from "@/lib/utils";

const suggestedTags = ["Petualangan", "Misteri", "Slice of life", "Fantasi", "Romansa", "Belajar", "Komedi", "Horor"];
const tagPattern = /^[\p{L}\p{N} ]{3,21}$/u;

type Lore = { title: string; keys: string[]; content: string; always_active: boolean };
type Draft = {
  name: string; chat_name: string; tagline: string; description_md: string;
  avatar_url: string; cover_url: string; tags: string[];
  content_rating: "limited" | "limitless"; is_public: boolean; definition_visible: boolean;
  personality: string; scenario: string; example_dialogue: string;
  greetings: string[];
  /** attached scripts, in the order they run */
  scripts: Script[];
  /** lorebook from an imported Tavern card; becomes a new script on save */
  importedLore: Lore[];
};

function fromCharacter(c?: Character): Draft {
  return {
    name: c?.name ?? "", chat_name: c?.chat_name ?? "", tagline: c?.tagline ?? "",
    description_md: c?.description_md ?? "", avatar_url: c?.avatar_url ?? "", cover_url: c?.cover_url ?? "",
    tags: c?.tags ?? [], content_rating: c?.content_rating ?? "limited",
    is_public: c?.is_public ?? true, definition_visible: c?.definition_visible ?? true,
    personality: c?.personality ?? "", scenario: c?.scenario ?? "", example_dialogue: c?.example_dialogue ?? "",
    greetings: c?.greetings?.length ? c.greetings.map((g) => g.content) : [""],
    scripts: c?.scripts ?? [],
    importedLore: [],
  };
}

export function CharacterEditor({ character }: { character?: Character }) {
  const router = useRouter();
  const editing = Boolean(character);
  const [d, setD] = useState<Draft>(() => fromCharacter(character));
  const [section, setSection] = useState<"general" | "definition">("general");
  const [g, setG] = useState(0);
  const [greetPreview, setGreetPreview] = useState(false);
  const [tagText, setTagText] = useState("");
  const [notice, setNotice] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const fileRef = useRef<HTMLInputElement>(null);

  const set = <K extends keyof Draft>(k: K, v: Draft[K]) => setD((prev) => ({ ...prev, [k]: v }));
  const permanent = estimateTokens(d.personality) + estimateTokens(d.scenario);
  const total = permanent + d.greetings.reduce((a, x) => a + estimateTokens(x), 0) + estimateTokens(d.example_dialogue);

  function addTag(raw: string) {
    const t = raw.trim();
    if (!t) return;
    if (!tagPattern.test(t)) return setNotice("Tag hanya huruf, angka, dan spasi, 3–21 karakter.");
    if (d.tags.some((x) => x.toLowerCase() === t.toLowerCase())) return setTagText("");
    if (d.tags.length >= 10) return setNotice("Maksimal 10 tag.");
    set("tags", [...d.tags, t]);
    setTagText("");
    setNotice(null);
  }

  async function importCard(file: File) {
    const card = await readTavernCard(file);
    if (!card) return setNotice("File ini bukan kartu Tavern PNG yang valid.");
    setD((prev) => ({
      ...prev,
      name: card.name || prev.name,
      personality: card.personality || prev.personality,
      scenario: card.scenario || prev.scenario,
      example_dialogue: card.example || prev.example_dialogue,
      greetings: card.greetings.length ? card.greetings.slice(0, 10) : prev.greetings,
      description_md: card.notes || prev.description_md,
      tags: card.tags.filter((t) => tagPattern.test(t)).slice(0, 10),
      importedLore: card.lore.length ? card.lore : prev.importedLore,
    }));
    setG(0);
    setNotice(`Kartu "${card.name}" diimpor. Mengunggah gambarnya sebagai avatar…`);
    try {
      const url = await uploadImage(file, "avatar");
      setD((prev) => ({ ...prev, avatar_url: url }));
      setNotice(`Kartu "${card.name}" diimpor, gambarnya dipakai sebagai avatar.`);
    } catch (e) {
      setNotice(`Kartu "${card.name}" diimpor. ${(e as Error).message}`);
    }
  }

  function moveGreeting(dir: -1 | 1) {
    const j = g + dir;
    if (j < 0 || j >= d.greetings.length) return;
    const next = [...d.greetings];
    [next[g], next[j]] = [next[j], next[g]];
    set("greetings", next);
    setG(j);
  }

  async function save() {
    setBusy(true);
    setError(null);
    let scriptIds = d.scripts.map((x) => x.id);
    if (d.importedLore.length) {
      try {
        const sc = await api.saveScript({
          name: `${d.name || "Karakter"} · Lorebook`.slice(0, 100), kind: "lorebook", theme: "purple",
          description: "Diimpor dari kartu Tavern.", image_url: null, message_depth: 4, is_public: false, code: "",
          entries: d.importedLore.slice(0, 200).map((l) => ({ ...l, enabled: true, priority: 0 })),
        });
        scriptIds = [...scriptIds, sc.id];
        setD((prev) => ({ ...prev, importedLore: [], scripts: [...prev.scripts, sc] }));
      } catch (e) {
        if (e instanceof ApiError && e.status === 401) return router.push("/login");
        setError(`Lorebook dari kartu gagal dibuat: ${(e as Error).message}`);
        setBusy(false);
        return;
      }
    }
    const input = {
      name: d.name, chat_name: d.chat_name, tagline: d.tagline, description_md: d.description_md,
      personality: d.personality, scenario: d.scenario, example_dialogue: d.example_dialogue,
      avatar_url: d.avatar_url || null, cover_url: d.cover_url || null, tags: d.tags,
      content_rating: d.content_rating, is_public: d.is_public, definition_visible: d.definition_visible,
      greetings: d.greetings.filter((x) => x.trim()).map((content) => ({ content })),
      script_ids: scriptIds,
    };
    try {
      const saved = character ? await api.updateCharacter(character.id, input) : await api.createCharacter(input);
      router.push(`/characters/${saved.id}`);
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) return router.push("/login");
      setError(e instanceof Error ? e.message : "Could not save");
      setBusy(false);
    }
  }

  const preview = (
    <div className="overflow-hidden rounded-[24px] bg-surface-plan">
      <CharacterArt name={d.name || "?"} src={d.avatar_url} className="aspect-square w-full rounded-none" />
      <div className="flex flex-col gap-2 p-4">
        <span className="text-lg font-medium">{d.chat_name || d.name || "Nama karakter"}</span>
        <span className="line-clamp-2 text-sm text-ink-muted">{d.tagline || "Bio singkat muncul di sini."}</span>
        <div className="flex flex-wrap gap-1">
          <Badge variant={d.content_rating === "limitless" ? "pink" : "green"}>{d.content_rating === "limitless" ? "Tanpa batas" : "Terbatas"}</Badge>
          {d.tags.slice(0, 3).map((t) => <Badge key={t}>{t}</Badge>)}
        </div>
        <span className="font-mono text-xs text-ink-muted">{d.definition_visible ? `${total.toLocaleString("id-ID")} token` : "Token disembunyikan"}</span>
      </div>
    </div>
  );

  return (
    <main className="mx-auto min-h-dvh max-w-6xl">
      <header className="sticky top-0 z-20 border-b border-hairline-soft bg-canvas/90 backdrop-blur-md">
        <div className="flex h-14 items-center gap-2 px-2">
          <Button asChild variant="ghost" size="icon" aria-label="Tutup">
            <Link href={character ? `/characters/${character.id}` : "/explore"}><X /></Link>
          </Button>
          <h1 className="flex-1 font-medium">{editing ? "Edit karakter" : "Karakter baru"}</h1>
          <input ref={fileRef} type="file" accept="image/png" hidden onChange={(e) => e.target.files?.[0] && importCard(e.target.files[0])} />
          <Button variant="outline" size="sm" onClick={() => fileRef.current?.click()}><FileUp /> Impor Tavern PNG</Button>
        </div>
        <div role="tablist" aria-label="Bagian" className="flex gap-1 px-3 pb-2 md:hidden">
          {(["general", "definition"] as const).map((s) => (
            <button key={s} role="tab" aria-selected={section === s} onClick={() => setSection(s)}
              className={cn("h-10 rounded-full px-4 text-sm font-medium", section === s ? "bg-primary text-on-primary" : "text-ink-muted")}>
              {s === "general" ? "Umum" : "Definisi"}
            </button>
          ))}
        </div>
      </header>

      <div className="md:grid md:grid-cols-[260px_1fr] md:gap-10 md:px-6">
        <aside className="hidden flex-col gap-6 pt-6 md:flex">
          <nav aria-label="Bagian" className="flex flex-col gap-1">
            {(["general", "definition"] as const).map((s) => (
              <button key={s} onClick={() => setSection(s)} aria-current={section === s ? "page" : undefined}
                className={cn("h-11 rounded-full px-4 text-left text-sm font-medium", section === s ? "bg-primary text-on-primary" : "text-ink-soft hover:bg-surface-control")}>
                {s === "general" ? "Umum" : "Definisi"}
              </button>
            ))}
          </nav>
          <div className="sticky top-20 flex flex-col gap-2">
            <span className="text-xs font-medium text-ink-muted">Pratinjau</span>
            {preview}
          </div>
        </aside>

        <div className="flex flex-col gap-8 px-4 pt-5 pb-36 md:px-0">
          {notice && <p role="status" className="rounded-md bg-surface-control px-4 py-3 text-sm text-ink-soft">{notice}</p>}

          {section === "general" ? (
            <>
              <details className="rounded-[24px] md:hidden"><summary className="cursor-pointer text-sm text-ink-muted">Lihat pratinjau kartu</summary><div className="mt-3 max-w-60">{preview}</div></details>

              <Group title="Gambar" hint="Unggah avatar dan sampul. Impor kartu Tavern PNG juga langsung mengunggah gambarnya sebagai avatar.">
                <div className="grid gap-5 sm:grid-cols-2">
                  <ImageField id="avatar" label="Avatar" kind="avatar" value={d.avatar_url} onChange={(v) => set("avatar_url", v)} />
                  <ImageField id="cover" label="Sampul" kind="cover" shape="wide" value={d.cover_url} onChange={(v) => set("cover_url", v)} />
                </div>
              </Group>

              <Field id="name" label="Judul" required><Input id="name" value={d.name} maxLength={80} onChange={(e) => set("name", e.target.value)} placeholder="Ava" /></Field>
              <Field id="chatname" label="Nama di chat" hint="Opsional. Muncul di chat menggantikan judul, dan dipakai sebagai {{char}} di prompt.">
                <Input id="chatname" value={d.chat_name} maxLength={80} onChange={(e) => set("chat_name", e.target.value)} />
              </Field>
              <Field id="bio" label="Bio singkat" required hint="Satu baris di kartu karakter.">
                <Input id="bio" value={d.tagline} maxLength={160} onChange={(e) => set("tagline", e.target.value)} placeholder="Tunanganmu yang dingin tapi setia" />
              </Field>
              <MarkdownField label="Deskripsi halaman" value={d.description_md} onChange={(v) => set("description_md", v)} />

              <Group title="Tag" hint="Ketik lalu tekan Enter. Huruf, angka, dan spasi saja, 3–21 karakter. Maksimal 10 tag.">
                <div className="flex flex-wrap items-center gap-1.5 rounded-md border border-hairline-soft bg-surface-control p-2">
                  {d.tags.map((t) => (
                    <span key={t} className="inline-flex h-8 items-center gap-1 rounded-full bg-surface-raised pr-1 pl-3 text-sm">
                      {t}
                      <button aria-label={`Hapus tag ${t}`} onClick={() => set("tags", d.tags.filter((x) => x !== t))} className="grid size-6 place-items-center rounded-full hover:bg-surface"><X className="size-3.5" /></button>
                    </span>
                  ))}
                  <input aria-label="Tambah tag" value={tagText} onChange={(e) => setTagText(e.target.value)}
                    onKeyDown={(e) => { if (e.key === "Enter") { e.preventDefault(); addTag(tagText); } }}
                    placeholder={d.tags.length ? "" : "Tambah tag"} className="h-8 min-w-24 flex-1 bg-transparent px-2 text-sm outline-none" />
                </div>
                <div className="flex flex-wrap gap-1.5">
                  {suggestedTags.filter((t) => !d.tags.includes(t)).map((t) => (
                    <button key={t} onClick={() => addTag(t)} className="h-8 rounded-full border border-hairline-soft px-3 text-xs text-ink-soft hover:bg-surface-control">+ {t}</button>
                  ))}
                </div>
              </Group>

              <Group title="Rating konten">
                <div role="radiogroup" aria-label="Rating konten" className="grid gap-2 sm:grid-cols-2">
                  {([["limited", "Terbatas", "Aman untuk umum."], ["limitless", "Tanpa batas", "Tema dewasa. Hanya terlihat oleh akun yang sudah masuk."]] as const).map(([v, l, h]) => (
                    <button key={v} role="radio" aria-checked={d.content_rating === v} onClick={() => set("content_rating", v)}
                      className={cn("flex flex-col gap-1 rounded-[20px] border p-4 text-left", d.content_rating === v ? "border-ink bg-surface-control" : "border-hairline-soft")}>
                      <span className="font-medium">{l}</span><span className="text-sm text-ink-muted">{h}</span>
                    </button>
                  ))}
                </div>
                <ul className="list-disc space-y-1 pl-5 text-sm text-ink-muted">
                  <li><strong className="text-ink">Karakter di bawah 18 tahun tidak diizinkan, apa pun ratingnya.</strong></li>
                  <li>Karakter dengan tema atau dialog dewasa wajib memakai rating Tanpa batas.</li>
                  <li>Pastikan karakter mengikuti pedoman komunitas Kepler.</li>
                </ul>
              </Group>

              <div className="divide-y divide-hairline-soft rounded-[24px] bg-surface-plan">
                <Toggle id="pub" title="Publik" hint="Muncul di direktori dan bisa diajak chat siapa saja." checked={d.is_public} onChange={(v) => set("is_public", v)} />
                <Toggle id="defv" title="Tampilkan definisi" hint="Orang lain bisa membaca kepribadian, skenario, dan contoh dialog. Isi script mengikuti pengaturan publik tiap script." checked={d.definition_visible} onChange={(v) => set("definition_visible", v)} />
              </div>
            </>
          ) : (
            <>
              <div className="flex flex-col gap-1">
                <h2 className="display text-4xl">Definisi</h2>
                <p className="text-ink-muted">Inti karakter: cara bicara, bertindak, dan apa yang diketahui. Bisa pakai {"{{char}}"} dan {"{{user}}"}.</p>
              </div>
              <Field id="pers" label="Kepribadian" required hint={`${estimateTokens(d.personality)} token · permanen`}>
                <Textarea id="pers" rows={8} value={d.personality} onChange={(e) => set("personality", e.target.value)} className="font-mono text-sm"
                  placeholder={'[Personality= "dingin", "setia", "jujur"]\n[Appearance= "rambut putih panjang", "mata biru"]\n[Likes= "{{user}}", "kerajaan"]'} />
              </Field>
              <Field id="scen" label="Skenario" hint={`${estimateTokens(d.scenario)} token · permanen`}>
                <Textarea id="scen" rows={4} value={d.scenario} onChange={(e) => set("scenario", e.target.value)} placeholder="Konteks dan latar percakapan." />
              </Field>

              <Group title={`Pesan pembuka (${d.greetings.length}/10)`} hint="Pesan pembuka yang panjang mendorong balasan yang panjang. Buat beberapa supaya user bisa memilih.">
                <div className="flex flex-wrap items-center gap-1.5">
                  {d.greetings.map((x, i) => (
                    <button key={i} aria-pressed={g === i} onClick={() => setG(i)}
                      className={cn("h-10 max-w-44 truncate rounded-full px-4 text-sm", g === i ? "bg-primary text-on-primary" : "border border-hairline-soft text-ink-soft")}>
                      {x.trim() ? x.slice(0, 24) : `Pesan ${i + 1}`}
                    </button>
                  ))}
                  {d.greetings.length < 10 && <Button variant="outline" size="icon" aria-label="Tambah pesan pembuka" onClick={() => { set("greetings", [...d.greetings, ""]); setG(d.greetings.length); }}><Plus /></Button>}
                </div>
                <div className="flex items-center gap-1">
                  {[["Tulis", false], ["Pratinjau", true]].map(([l, v]) => (
                    <button key={String(l)} onClick={() => setGreetPreview(v as boolean)} className={cn("h-8 rounded-full px-3 text-xs font-medium", greetPreview === v ? "bg-surface-raised text-ink" : "text-ink-muted")}>{l}</button>
                  ))}
                  <span className="flex-1" />
                  <Button variant="ghost" size="icon-sm" aria-label="Geser ke kiri" onClick={() => moveGreeting(-1)} disabled={g === 0}><ArrowLeft /></Button>
                  <Button variant="ghost" size="icon-sm" aria-label="Geser ke kanan" onClick={() => moveGreeting(1)} disabled={g === d.greetings.length - 1}><ArrowRight /></Button>
                  {d.greetings.length > 1 && <Button variant="ghost" size="icon-sm" aria-label="Hapus pesan ini" onClick={() => { set("greetings", d.greetings.filter((_, j) => j !== g)); setG(Math.max(0, g - 1)); }}><Trash2 /></Button>}
                </div>
                {greetPreview ? (
                  <div className="min-h-40 rounded-md bg-surface-control p-4"><Markdown>{d.greetings[g] || "_Kosong_"}</Markdown></div>
                ) : (
                  <Textarea aria-label={`Isi pesan pembuka ${g + 1}`} rows={8} value={d.greetings[g]} onChange={(e) => set("greetings", d.greetings.map((x, i) => (i === g ? e.target.value : x)))}
                    placeholder={"*Ava duduk di aula besar, matanya mencari {{user}}.*\n— Salam, sayang."} />
                )}
                <span className="font-mono text-xs text-ink-muted">{estimateTokens(d.greetings[g] ?? "")} token · Markdown: *miring*, **tebal**</span>
              </Group>

              <Field id="ex" label="Contoh dialog" hint={`${estimateTokens(d.example_dialogue)} token`}>
                <Textarea id="ex" rows={8} value={d.example_dialogue} onChange={(e) => set("example_dialogue", e.target.value)} className="font-mono text-sm"
                  placeholder={"{{user}}: Halo.\n{{char}}: *menunduk sopan* Selamat datang.\nEND_OF_DIALOG"} />
                <span className="text-xs text-ink-muted">Mengajari gaya bicara karakter. Pisahkan tiap contoh dengan baris END_OF_DIALOG.</span>
              </Field>

              <Group title={`Script (${d.scripts.length}/20)`} hint="Lorebook dan script advanced yang memperluas dunia karakter ini. Dijalankan berurutan dari atas.">
                <ScriptPicker
                  attached={d.scripts}
                  onChange={(list) => set("scripts", list)}
                  imported={d.importedLore.length}
                  onDropImported={() => set("importedLore", [])}
                />
              </Group>
            </>
          )}
        </div>
      </div>

      <footer className="fixed inset-x-0 bottom-0 z-20 border-t border-hairline-soft bg-canvas/90 backdrop-blur-md">
        <div className="mx-auto flex max-w-6xl flex-col gap-2 p-4 pb-[max(1rem,env(safe-area-inset-bottom))] md:flex-row md:items-center md:px-6">
          {error && <p role="alert" className="rounded-md bg-tag-pink px-4 py-2 text-sm text-accent-pink md:order-2">{error}</p>}
          <span className="font-mono text-xs text-ink-muted md:flex-1">Total {total.toLocaleString("id-ID")} token · Permanen {permanent.toLocaleString("id-ID")} token</span>
          <Button size="md" onClick={save} disabled={busy} className="md:order-3">{busy ? "Menyimpan…" : editing ? "Simpan perubahan" : "Terbitkan karakter"}</Button>
        </div>
      </footer>
    </main>
  );
}

function MarkdownField({ label, value, onChange }: { label: string; value: string; onChange: (v: string) => void }) {
  const ref = useRef<HTMLTextAreaElement>(null);
  const [preview, setPreview] = useState(false);
  const [imageUrl, setImageUrl] = useState<string | null>(null);

  function wrap(before: string, after = "", fallback = "") {
    const el = ref.current;
    if (!el) return;
    const { selectionStart: s, selectionEnd: e } = el;
    const picked = value.slice(s, e) || fallback;
    onChange(value.slice(0, s) + before + picked + after + value.slice(e));
    requestAnimationFrame(() => { el.focus(); el.setSelectionRange(s + before.length, s + before.length + picked.length); });
  }
  const tools = [
    { id: "b", label: "Tebal", icon: Bold }, { id: "i", label: "Miring", icon: Italic }, { id: "h", label: "Judul", icon: Heading2 },
    { id: "ul", label: "Daftar", icon: List }, { id: "q", label: "Kutipan", icon: Quote }, { id: "hr", label: "Garis pemisah", icon: Minus },
    { id: "img", label: "Sisipkan foto", icon: ImagePlus },
  ] as const;
  function run(id: (typeof tools)[number]["id"]) {
    if (id === "b") wrap("**", "**", "teks tebal");
    else if (id === "i") wrap("*", "*", "teks miring");
    else if (id === "h") wrap("\n## ", "", "Judul");
    else if (id === "ul") wrap("\n- ", "", "Poin");
    else if (id === "q") wrap("\n> ", "", "Kutipan");
    else if (id === "hr") wrap("\n---\n");
    else setImageUrl("");
  }

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center justify-between">
        <span className="text-sm font-medium">{label}</span>
        <div role="tablist" aria-label="Mode" className="flex rounded-full bg-surface-control p-1">
          {[["Tulis", false], ["Pratinjau", true]].map(([l, v]) => (
            <button key={String(l)} role="tab" aria-selected={preview === v} onClick={() => setPreview(v as boolean)}
              className={cn("h-8 rounded-full px-3 text-xs font-medium", preview === v ? "bg-primary text-on-primary" : "text-ink-muted")}>{l}</button>
          ))}
        </div>
      </div>
      <div className="overflow-hidden rounded-[20px] border border-hairline-soft bg-surface-control">
        {preview ? (
          <div className="min-h-56 p-4"><Markdown>{value || "_Kosong_"}</Markdown></div>
        ) : (
          <>
            <div role="toolbar" aria-label="Format markdown" className="flex flex-wrap gap-0.5 border-b border-hairline-soft p-1.5">
              {tools.map(({ id, label: l, icon: Icon }) => <Button key={id} type="button" variant="ghost" size="icon-sm" aria-label={l} onClick={() => run(id)}><Icon /></Button>)}
            </div>
            {imageUrl !== null && (
              <form className="flex gap-2 border-b border-hairline-soft p-2" onSubmit={(e) => { e.preventDefault(); if (imageUrl.trim()) wrap(`\n![Foto](${imageUrl.trim()})\n`); setImageUrl(null); }}>
                <Input autoFocus aria-label="URL foto" value={imageUrl} onChange={(e) => setImageUrl(e.target.value)} placeholder="Tempel URL foto" className="h-10" />
                <Button type="submit" size="sm">Sisipkan</Button>
              </form>
            )}
            <textarea aria-label={label} ref={ref} value={value} onChange={(e) => onChange(e.target.value)} rows={10}
              className="block w-full resize-none bg-transparent p-4 font-mono text-sm leading-relaxed outline-none" />
          </>
        )}
      </div>
    </div>
  );
}

function Group({ title, hint, children }: { title: string; hint?: string; children: React.ReactNode }) {
  return (
    <section className="flex flex-col gap-3">
      <div className="flex flex-col gap-1">
        <h3 className="text-sm font-medium">{title}</h3>
        {hint && <p className="text-xs text-ink-muted">{hint}</p>}
      </div>
      {children}
    </section>
  );
}

function Field({ id, label, hint, required, children }: { id: string; label: string; hint?: string; required?: boolean; children: React.ReactNode }) {
  return (
    <div className="flex flex-col gap-2">
      <Label htmlFor={id}>{label}{required && <span className="text-accent-pink"> *</span>}</Label>
      {children}
      {hint && <span className="text-xs text-ink-muted">{hint}</span>}
    </div>
  );
}

function Toggle({ id, title, hint, checked, onChange }: { id: string; title: string; hint: string; checked: boolean; onChange: (v: boolean) => void }) {
  return (
    <div className="flex items-center gap-4 p-4">
      <div className="flex flex-1 flex-col gap-0.5">
        <Label htmlFor={id}>{title}</Label>
        <span className="text-xs text-ink-muted">{hint}</span>
      </div>
      <Switch id={id} checked={checked} onCheckedChange={onChange} />
    </div>
  );
}
