import Link from "next/link";
import { ArrowRight } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Wordmark } from "@/components/layout/Wordmark";
import { OrbHero } from "@/components/landing/OrbHero";
import { Avatar } from "@/components/character/CharacterArt";

const features = [
  { title: "Memori yang bisa kamu pegang", body: "Hal penting tercatat sebagai entri memori. Lihat, koreksi, atau hapus kapan saja." },
  { title: "Lorebook untuk dunia ceritamu", body: "Pengetahuan dunia hanya masuk ke prompt saat kata kuncinya muncul, jadi hemat token." },
  { title: "Persona dirimu sendiri", body: "Tentukan siapa kamu di dalam cerita. Ganti persona per chat dalam satu ketukan." },
  { title: "Pengaturan generasi penuh", body: "Temperatur, panjang balasan, panjang konteks, sampai catatan penulis. Semua per chat." },
];

export default function Landing() {
  return (
    <div className="overflow-x-clip">
      <div aria-hidden className="scroll-progress fixed inset-x-0 top-0 z-50 hidden h-0.5 origin-left bg-gradient-to-r from-aura-pink to-aura-orange" />

      <header className="mx-auto flex h-20 max-w-[1240px] items-center gap-6 px-5">
        <Wordmark />
        <nav aria-label="Utama" className="hidden flex-1 justify-center gap-1 md:flex">
          {[["#fitur", "Fitur"], ["/explore", "Karakter"], ["/characters/new", "Kreator"]].map(([href, label]) => (
            <Link key={href} href={href} className="rounded-full px-3 py-1.5 text-[15px] font-medium text-ink hover:bg-surface-control">
              {label}
            </Link>
          ))}
        </nav>
        <div className="ml-auto flex items-center gap-2">
          <Button asChild variant="ghost" className="hidden sm:inline-flex">
            <Link href="/login">Masuk</Link>
          </Button>
          <Button asChild>
            <Link href="/register">Mulai</Link>
          </Button>
        </div>
      </header>

      <section className="aura hero-out mx-auto grid max-w-[1240px] items-center gap-8 px-5 pt-10 pb-16 md:grid-cols-[1.2fr_1fr] md:pt-20">
        <div className="flex flex-col gap-7">
          <Badge variant="outline" className="self-start">Memori jangka panjang untuk setiap karakter</Badge>
          <h1 className="display text-[clamp(3rem,8vw,6rem)] text-ink">Karakter yang ingat ceritamu.</h1>
          <p className="max-w-md text-lg leading-7 text-ink-soft">
            Ngobrol dan bercerita dengan persona buatan komunitas, atau ciptakan sendiri. Dibuat untuk layar ponsel.
          </p>
          <div className="flex flex-wrap gap-3">
            <Button asChild size="md">
              <Link href="/explore">
                Jelajahi karakter <ArrowRight aria-hidden />
              </Link>
            </Button>
            <Button asChild size="md" variant="outline">
              <Link href="/characters/new">Buat karakter</Link>
            </Button>
          </div>
        </div>
        <OrbHero className="h-[340px] md:h-[460px]" />
      </section>

      <section aria-label="Tampilan aplikasi" className="mx-auto max-w-[1240px] px-5 pb-[120px]">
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

      <section id="fitur" className="mx-auto max-w-[1240px] px-5 pb-[120px]">
        <h2 className="reveal display mb-12 max-w-3xl text-[clamp(2.5rem,5vw,4.1rem)]">Semua yang dibutuhkan cerita yang hidup.</h2>
        <div className="stagger grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {features.map((f) => (
            <div key={f.title} className="reveal flex min-h-48 flex-col gap-3 rounded-[24px] bg-surface p-6">
              <h3 className="text-xl font-medium">{f.title}</h3>
              <p className="text-base leading-6 text-ink-muted">{f.body}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="aura px-5 py-[120px] text-center">
        <div className="reveal mx-auto flex max-w-2xl flex-col items-center gap-6">
          <h2 className="display text-[clamp(2.5rem,6vw,5.5rem)]">Cerita berikutnya dimulai dari satu pesan.</h2>
          <Button asChild size="lg">
            <Link href="/register">Mulai gratis</Link>
          </Button>
        </div>
      </section>

      <footer className="border-t border-hairline-strong">
        <div className="mx-auto flex max-w-[1240px] flex-wrap items-center gap-6 px-5 py-8 text-sm text-ink-soft">
          <Wordmark />
          <span className="flex-1 text-xs">© 2026 Kepler</span>
          <Link href="#">Privasi</Link>
          <Link href="#">Ketentuan</Link>
          <Link href="#">Pedoman komunitas</Link>
        </div>
      </footer>
    </div>
  );
}
