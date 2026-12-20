import Link from "next/link";

export function Wordmark({ href = "/" }: { href?: string }) {
  return (
    <Link href={href} className="flex items-center gap-2 text-ink-bright" aria-label="Kepler, beranda">
      <svg width="20" height="20" viewBox="0 0 24 24" aria-hidden="true">
        <circle cx="12" cy="12" r="10.5" fill="none" stroke="currentColor" strokeWidth="1.5" />
        <circle cx="12" cy="12" r="4" fill="currentColor" />
        <circle cx="19.5" cy="6" r="1.8" fill="var(--aura-pink)" />
      </svg>
      <span className="text-[17px] font-medium tracking-tight">Kepler</span>
    </Link>
  );
}
