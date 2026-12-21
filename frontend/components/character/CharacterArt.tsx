import type { CSSProperties } from 'react';
import { initials } from '@/lib/utils';
import { twMerge } from 'tailwind-merge';

interface CharacterArtProps {
    name: string;
    src?: string | null;
    className?: string;
    style?: CSSProperties;
}

const CharacterArt = ({ name, src, className, style }: CharacterArtProps) => {
    if (src) {
        // eslint-disable-next-line @next/next/no-img-element
        return <img src={src} alt="" style={style} className={twMerge('rounded-xl object-cover', className)} />;
    }

    return (
        <div aria-hidden style={style} className={twMerge('grid place-items-center overflow-hidden rounded-xl bg-surface', className)}>
            <span className="display text-[3.5em] text-ink/20">{initials(name)}</span>
        </div>
    );
};

const Avatar = ({ name, src, size = 40 }: { name: string; src?: string | null; size?: number }) => {
    return (
        <CharacterArt
            name={name}
            src={src}
            className="shrink-0 rounded-full border border-hairline-strong [&_span]:text-[1em] [&_span]:text-ink-soft"
            style={{ width: size, height: size, fontSize: size * 0.42 }}
        />
    );
};

export { CharacterArt, Avatar };
