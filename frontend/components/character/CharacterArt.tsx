import type { CSSProperties } from "react";
import { cn, initials } from "@/lib/utils";

// Cover art supplies the colour in Suno's system. Without art we fall back to
// a graphite tile with the initial, never an invented colour.
export function CharacterArt({
  name,
  src,
  className,
  style,
}: {
  name: string;
  src?: string | null;
  className?: string;
  style?: CSSProperties;
}) {
  if (src) {
    // eslint-disable-next-line @next/next/no-img-element
    return <img src={src} alt="" style={style} className={cn("rounded-xl object-cover", className)} />;
  }
  return (
    <div aria-hidden style={style} className={cn("grid place-items-center overflow-hidden rounded-xl bg-surface", className)}>
      <span className="display text-[3.5em] text-ink/20">{initials(name)}</span>
    </div>
  );
}

export function Avatar({ name, src, size = 40 }: { name: string; src?: string | null; size?: number }) {
  return (
    <CharacterArt
      name={name}
      src={src}
      className="shrink-0 rounded-full border border-hairline-strong [&_span]:text-[1em] [&_span]:text-ink-soft"
      style={{ width: size, height: size, fontSize: size * 0.42 }}
    />
  );
}
