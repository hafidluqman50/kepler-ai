import Link from 'next/link';

const Wordmark = ({ href = '/' }: { href?: string }) => {
    return (
        <Link href={href} className="flex items-center gap-2 text-ink-bright" aria-label="Kepler, home">
            <svg width="22" height="22" viewBox="0 0 64 64" aria-hidden="true">
                <ellipse cx="32" cy="33" rx="25" ry="10" fill="none" stroke="currentColor" strokeOpacity=".55" strokeWidth="4" transform="rotate(-24 32 33)" />
                <circle cx="32" cy="33" r="12" fill="currentColor" />
                <path d="M7 33 A25 10 0 0 0 57 33" fill="none" stroke="currentColor" strokeWidth="4" strokeLinecap="round" transform="rotate(-24 32 33)" />
                <circle cx="54" cy="20.5" r="5.5" fill="var(--aura-pink)" />
            </svg>
            <span className="text-[17px] font-medium tracking-tight">Kepler</span>
        </Link>
    );
};

export { Wordmark };
