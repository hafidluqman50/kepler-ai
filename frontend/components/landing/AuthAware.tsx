"use client";

// Owns: the landing page's sign-in aware buttons (header and calls to action).
// Signed-in visitors get "continue" links instead of "sign up".

import Link from "next/link";
import { ArrowRight } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Avatar } from "@/components/character/CharacterArt";
import { useSession } from "@/lib/session";

export function HeaderActions() {
  const s = useSession();
  if (s.status === "user") {
    return (
      <div className="ml-auto flex items-center gap-2">
        <Button asChild variant="ghost" className="hidden sm:inline-flex"><Link href="/chats">Chat saya</Link></Button>
        <Link href="/explore" className="flex items-center gap-2 rounded-full bg-surface-control py-1 pr-4 pl-1 text-sm font-medium hover:bg-surface" aria-label={`Buka Kepler sebagai @${s.user.username}`}>
          <Avatar name={s.user.username} size={32} />
          Buka Kepler
        </Link>
      </div>
    );
  }
  return (
    <div className={`ml-auto flex items-center gap-2 ${s.status === "loading" ? "invisible" : ""}`}>
      <Button asChild variant="ghost" className="hidden sm:inline-flex"><Link href="/login">Masuk</Link></Button>
      <Button asChild><Link href="/register">Mulai gratis</Link></Button>
    </div>
  );
}

export function PrimaryCTA({ size = "md" }: { size?: "md" | "lg" }) {
  const s = useSession();
  return (
    <div className="flex flex-wrap gap-3">
      {s.status === "user" ? (
        <Button asChild size={size}><Link href="/chats">Lanjutkan cerita <ArrowRight aria-hidden /></Link></Button>
      ) : (
        <Button asChild size={size}><Link href="/register">Mulai gratis <ArrowRight aria-hidden /></Link></Button>
      )}
      <Button asChild size={size} variant="outline"><Link href="/explore">Jelajahi karakter</Link></Button>
    </div>
  );
}
