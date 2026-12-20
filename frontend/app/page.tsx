import Link from "next/link";
import { BookOpen, Braces, Eye, FileImage, KeyRound, MessagesSquare, Smartphone, SlidersHorizontal, UserRound } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Wordmark } from "@/components/layout/Wordmark";
import { OrbHero } from "@/components/landing/OrbHero";
import { HeaderActions, PrimaryCTA } from "@/components/landing/AuthAware";
import { Avatar } from "@/components/character/CharacterArt";

const providers = ["OpenRouter", "DeepSeek", "OpenAI", "Proxy pribadi", "Ollama lokal"];

const steps = [
  { n: "01", title: "Hubungkan modelmu", body: "Tempel base URL dan API key dari provider OpenAI-compatible mana pun. Key disimpan terenkripsi." },
  { n: "02", title: "Pilih atau impor karakter", body: "Jelajahi karakter komunitas, buat sendiri, atau impor kartu Tavern PNG lengkap dengan gambarnya." },
  { n: "03", title: "Bercerita tanpa batas", body: "Balasan mengalir langsung. Atur memori, persona, dan gaya balasan kapan saja di tengah cerita." },
];

const features = [
  { icon: MessagesSquare, title: "Banyak pesan pembuka", body: "Hingga 10 pembuka per karakter. Mulai cerita dari sudut yang berbeda setiap kali." },
  { icon: UserRound, title: "Persona dirimu", body: "Tentukan siapa kamu di dalam cerita, dengan avatar dan latar belakangnya sendiri." },
  { icon: BookOpen, title: "Memori yang bisa kamu pegang", body: "Ringkasan dan fakta penting tersimpan per chat. Lihat, koreksi, atau hapus." },
  { icon: SlidersHorizontal, title: "Kendali generasi penuh", body: "Temperatur, panjang balasan, konteks, sampai catatan penulis. Semua per chat." },
  { icon: FileImage, title: "Halaman karakter yang kaya", body: "Deskripsi markdown dengan gambar, sampul, tag, dan rating konten yang jelas." },
  { icon: Smartphone, title: "Dibuat untuk ponsel", body: "Setiap layar dirancang di 390 px lebih dulu. Nyaman dipakai sambil rebahan." },
];

const faqs = [
  { q: "Apakah Kepler gratis?", a: "Ya. Kepler tidak memungut biaya dan tidak membatasi jumlah pesan. Biaya model dibayar langsung ke provider yang kamu pilih, dan banyak provider punya model gratis." },
  { q: "Apakah API key-ku aman?", a: "Key disimpan terenkripsi AES-256-GCM di server dan tidak pernah dikirim kembali ke browser. Yang terlihat hanya petunjuk seperti sk-…a1b2." },
  { q: "Bisa pindahkan karakter dari platform lain?", a: "Bisa. Impor kartu Tavern PNG (format yang dipakai SillyTavern dan banyak platform roleplay): definisi, pesan pembuka, lorebook, dan gambarnya ikut masuk." },
  { q: "Bagaimana dengan konten dewasa?", a: "Setiap karakter punya rating Terbatas atau Tanpa batas. Akun wajib 18+, karakter di bawah umur tidak pernah diizinkan, dan konten Tanpa batas hanya tampil untuk pengguna yang sudah masuk." },
];

export default function Landing() {
  return (
    <div className="overflow-x-clip">
      <div aria-hidden className="scroll-progress fixed inset-x-0 top-0 z-50 hidden h-0.5 origin-left bg-gradient-to-r from-aura-pink to-aura-orange" />

      <header className="mx-auto flex h-20 max-w-[1240px] items-center gap-6 px-5">
        <Wordmark />
        <nav aria-label="Utama" className="hidden flex-1 justify-center gap-1 md:flex">
          {[["#kenapa", "Kenapa Kepler"], ["#cara", "Cara kerja"], ["/explore", "Karakter"], ["#faq", "FAQ"]].map(([href, label]) => (
            <Link key={href} href={href} className="rounded-full px-3 py-1.5 text-[15px] font-medium text-ink hover:bg-surface-control">
              {label}
            </Link>
          ))}
        </nav>
        <HeaderActions />
      </header>

      <section className="aura hero-out mx-auto grid max-w-[1240px] items-center gap-8 px-5 pt-10 pb-16 md:grid-cols-[1.2fr_1fr] md:pt-20">
        <div className="flex flex-col gap-7">
          <Badge variant="outline" className="self-start">Bawa model AI-mu sendiri · tanpa batas pesan</Badge>
          <h1 className="display text-[clamp(3rem,8vw,6rem)] text-ink">Ciptakan dunia. Karakternya ingat semuanya.</h1>
          <p className="max-w-lg text-lg leading-7 text-ink-soft">
            Chat dan roleplay dengan karakter buatan komunitas, atau ciptakan sendiri. Lorebook dan script membuat dunia ceritamu
            hidup, dan kamu bebas memakai model AI apa pun.
          </p>
          <PrimaryCTA />
          <ul className="flex flex-wrap gap-x-5 gap-y-2 text-sm text-ink-muted">
            <li>Impor kartu Tavern PNG</li>
            <li>Lorebook &amp; script JavaScript</li>
            <li>Prompt yang bisa kamu lihat</li>
          </ul>
        </div>
        <OrbHero className="h-[340px] md:h-[460px]" />
      </section>

      <section aria-label="Tampilan aplikasi" className="mx-auto max-w-[1240px] px-5 pb-24">
        <div className="tilt-in overflow-hidden rounded-[36px] border border-white/[0.06] bg-surface-black p-3 shadow-[0_25px_50px_-12px_rgba(0,0,0,0.25)] md:p-5">
          <div className="grid min-h-[460px] overflow-hidden rounded-[24px] bg-canvas md:grid-cols-[248px_1fr_280px]">
            <aside className="hidden flex-col gap-1 border-r border-hairline-soft p-3 md:flex">
              {["Mira", "Detektif Arsa", "Kapten Raka"].map((n, i) => (
                <div key={n} className={`flex h-12 items-center gap-3 rounded-full px-3 text-sm font-medium ${i === 0 ? "bg-primary text-on-primary" : "text-ink-muted"}`}>
                  <Avatar name={n} size={28} />
                  {n}
                </div>
              ))}
            </aside>
            <div className="flex flex-col gap-5 p-5">
              <p className="text-[17px] leading-relaxed text-ink-soft">
                <em className="text-ink-muted">mengelap meja sambil tersenyum.</em> Basah kuyup, ya? Duduk dulu. Kopi pertama gratis.
              </p>
              <p className="self-end rounded-[20px] bg-surface px-4 py-3 text-[17px]">Masih ingat resep yang kuceritakan minggu lalu?</p>
              <div className="flex flex-col gap-2">
                <p className="text-[17px] leading-relaxed text-ink-soft">Kue lumpur ibumu, yang gosong di pinggir. Aku coba bikin semalam.</p>
                <Badge variant="pink" className="self-start font-mono">mengingat MEM-031</Badge>
              </div>
              <div className="mt-auto flex h-14 items-center rounded-[20px] border border-hairline-soft bg-surface-control px-4 text-ink-muted">
                Balas Mira…
              </div>
            </div>
            <aside className="hidden flex-col gap-3 border-l border-hairline-soft p-5 md:flex">
              <span className="text-xs font-medium text-ink-muted">Memori · Mira</span>
              {["Resep kue lumpur dari ibunya.", "Baru pindah kerja, sering pulang larut.", "Lebih suka cokelat panas."].map((m, i) => (
                <div key={m} className="border-b border-hairline-soft pb-3">
                  <span className="font-mono text-xs text-ink-muted">MEM-0{31 - i * 3}</span>
                  <p className="text-sm text-ink-soft">{m}</p>
                </div>
              ))}
            </aside>
          </div>
        </div>
      </section>

      <section id="kenapa" className="mx-auto max-w-[1240px] px-5 pb-24">
        <h2 className="reveal display mb-4 max-w-3xl text-[clamp(2.5rem,5vw,4.1rem)]">Bukan sekadar chat dengan bot.</h2>
        <p className="reveal mb-12 max-w-2xl text-lg text-ink-soft">Tiga hal yang membuat cerita di Kepler terasa lebih hidup, dan sepenuhnya milikmu.</p>
        <div className="stagger grid gap-4 lg:grid-cols-3">
          <article className="reveal flex flex-col gap-5 rounded-[24px] bg-surface p-6">
            <span className="grid size-11 place-items-center rounded-[12px] bg-surface-control"><KeyRound className="size-5" aria-hidden /></span>
            <div className="flex flex-col gap-2">
              <h3 className="text-2xl font-medium">Model pilihanmu, tanpa batas</h3>
              <p className="text-ink-muted">Hubungkan endpoint OpenAI-compatible mana pun. Ganti model kapan saja, simpan beberapa profil, dan tidak ada kuota pesan dari Kepler.</p>
            </div>
            <div className="mt-auto flex flex-wrap gap-2">
              {providers.map((p) => <span key={p} className="rounded-full bg-surface-control px-3 py-1 text-xs text-ink-soft">{p}</span>)}
            </div>
          </article>
          <article className="reveal flex flex-col gap-5 rounded-[24px] bg-surface p-6">
            <span className="grid size-11 place-items-center rounded-[12px] bg-surface-control"><Braces className="size-5" aria-hidden /></span>
            <div className="flex flex-col gap-2">
              <h3 className="text-2xl font-medium">Dunia yang bereaksi</h3>
              <p className="text-ink-muted">Lorebook memunculkan pengetahuan dunia tepat saat disebut. Script JavaScript mengubah suasana cerita dari apa yang baru terjadi. Pakai ulang di banyak karakter.</p>
            </div>
            <pre className="mt-auto overflow-x-auto rounded-[16px] bg-canvas p-4 font-mono text-[12px] leading-5 text-ink-soft">{`if (context.chat.last_message.includes("petir")) {
  context.character.scenario +=
    " Petir menyambar, lampu berkedip.";
}`}</pre>
          </article>
          <article className="reveal flex flex-col gap-5 rounded-[24px] bg-surface p-6">
            <span className="grid size-11 place-items-center rounded-[12px] bg-surface-control"><Eye className="size-5" aria-hidden /></span>
            <div className="flex flex-col gap-2">
              <h3 className="text-2xl font-medium">Tanpa kotak hitam</h3>
              <p className="text-ink-muted">Pratinjau prompt menunjukkan persis apa yang diterima AI, berapa token tiap bagian, entri lore mana yang aktif, dan apa yang dilakukan tiap script.</p>
            </div>
            <div className="mt-auto flex flex-wrap gap-2 font-mono text-xs">
              {[["kepribadian", "412"], ["skenario", "186"], ["lore · Gunung Senja", "64"], ["riwayat", "2.840"]].map(([k, v]) => (
                <span key={k} className="rounded-full bg-surface-control px-3 py-1 text-ink-soft">{k} · {v}</span>
              ))}
            </div>
          </article>
        </div>
      </section>

      <section id="cara" className="mx-auto max-w-[1240px] px-5 pb-24">
        <h2 className="reveal display mb-12 text-[clamp(2.5rem,5vw,4.1rem)]">Mulai dalam tiga langkah.</h2>
        <ol className="stagger grid gap-4 md:grid-cols-3">
          {steps.map((s) => (
            <li key={s.n} className="reveal flex flex-col gap-3 border-t border-hairline-strong pt-6">
              <span className="font-mono text-sm text-aura-pink">{s.n}</span>
              <h3 className="text-xl font-medium">{s.title}</h3>
              <p className="text-ink-muted">{s.body}</p>
            </li>
          ))}
        </ol>
      </section>

      <section id="fitur" className="mx-auto max-w-[1240px] px-5 pb-24">
        <h2 className="reveal display mb-12 max-w-3xl text-[clamp(2.5rem,5vw,4.1rem)]">Semua yang dibutuhkan cerita panjang.</h2>
        <div className="stagger grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {features.map((f) => (
            <div key={f.title} className="reveal flex flex-col gap-3 rounded-[24px] bg-surface p-6">
              <f.icon className="size-5 text-ink-soft" aria-hidden />
              <h3 className="text-xl font-medium">{f.title}</h3>
              <p className="text-base leading-6 text-ink-muted">{f.body}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="mx-auto max-w-[1240px] px-5 pb-24">
        <div className="reveal grid items-center gap-8 rounded-[36px] bg-surface p-6 md:grid-cols-[1fr_1.1fr] md:p-10">
          <div className="flex flex-col gap-5">
            <Badge variant="outline" className="self-start">Untuk kreator</Badge>
            <h2 className="display text-[clamp(2.2rem,4.5vw,3.6rem)]">Karaktermu, siap dalam lima menit.</h2>
            <p className="text-ink-soft">Editor bergaya Janitor dengan hitungan token per bagian, pesan pembuka bertingkat, tag, dan rating. Sudah punya kartu Tavern? Impor saja, gambarnya ikut terunggah.</p>
            <Button asChild size="md" variant="outline" className="self-start"><Link href="/characters/new">Buat karakter</Link></Button>
          </div>
          <div className="flex flex-col gap-3 rounded-[24px] bg-canvas p-5">
            <div className="flex items-center gap-3">
              <Avatar name="Mira" size={48} />
              <div className="flex flex-col">
                <span className="font-medium">Mira</span>
                <span className="text-sm text-ink-muted">Barista penyihir di kedai saat hujan</span>
              </div>
            </div>
            <div className="flex flex-wrap gap-1.5">
              <Badge variant="green">Terbatas</Badge>
              {["Slice of life", "Fantasi", "Lorebook · 12"].map((t) => <span key={t} className="rounded-full bg-surface-control px-2.5 py-0.5 text-xs text-ink-soft">{t}</span>)}
            </div>
            <div className="grid grid-cols-3 gap-2 font-mono text-xs text-ink-muted">
              {[["Permanen", "1.334"], ["Pembuka", "3/10"], ["Script", "2"]].map(([k, v]) => (
                <div key={k} className="rounded-[12px] bg-surface-control p-3"><div>{k}</div><div className="mt-1 text-base text-ink">{v}</div></div>
              ))}
            </div>
          </div>
        </div>
      </section>

      <section id="faq" className="mx-auto max-w-3xl px-5 pb-24">
        <h2 className="reveal display mb-8 text-[clamp(2.2rem,4.5vw,3.6rem)]">Pertanyaan yang sering muncul</h2>
        <div className="flex flex-col gap-2">
          {faqs.map((f) => (
            <details key={f.q} className="reveal group rounded-[20px] bg-surface p-5">
              <summary className="flex cursor-pointer list-none items-center justify-between gap-4 text-lg font-medium">
                {f.q}
                <span aria-hidden className="text-ink-muted transition-transform group-open:rotate-45">+</span>
              </summary>
              <p className="mt-3 text-ink-soft">{f.a}</p>
            </details>
          ))}
        </div>
      </section>

      <section className="aura px-5 py-[120px] text-center">
        <div className="reveal mx-auto flex max-w-2xl flex-col items-center gap-6">
          <h2 className="display text-[clamp(2.5rem,6vw,5.5rem)]">Cerita berikutnya dimulai dari satu pesan.</h2>
          <PrimaryCTA size="lg" />
        </div>
      </section>

      <footer className="border-t border-hairline-strong">
        <div className="mx-auto flex max-w-[1240px] flex-wrap items-center gap-6 px-5 py-8 text-sm text-ink-soft">
          <Wordmark />
          <span className="flex-1 text-xs">© 2026 Kepler</span>
          <Link href="/explore">Karakter</Link>
          <Link href="/scripts">Script</Link>
          <Link href="#faq">FAQ</Link>
        </div>
      </footer>
    </div>
  );
}
