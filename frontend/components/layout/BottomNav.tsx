"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Compass, MessageCircle, Plus, UserRound } from "lucide-react";
import { cn } from "@/lib/utils";

const items = [
  { href: "/explore", label: "Jelajahi", icon: Compass },
  { href: "/chats", label: "Chat", icon: MessageCircle },
  { href: "/characters/new", label: "Buat", icon: Plus },
  { href: "/personas", label: "Profil", icon: UserRound, also: ["/settings", "/scripts"] },
];

export function BottomNav() {
  const path = usePathname();
  return (
    <nav
      aria-label="Navigasi aplikasi"
      className="fixed inset-x-0 bottom-0 z-30 border-t border-hairline-soft bg-canvas/90 pb-[env(safe-area-inset-bottom)] backdrop-blur-md md:hidden"
    >
      <ul className="mx-auto grid h-16 max-w-md grid-cols-4">
        {items.map(({ href, label, icon: Icon, ...rest }) => {
          const also = "also" in rest ? rest.also : undefined;
          const active = path === href || (href !== "/explore" && path.startsWith(href)) || (!!also && also.some((a) => path.startsWith(a)));
          return (
            <li key={href}>
              <Link
                href={href}
                aria-current={active ? "page" : undefined}
                className={cn(
                  "flex h-full flex-col items-center justify-center gap-1 text-xs",
                  active ? "text-ink-bright" : "text-ink-muted",
                )}
              >
                <Icon className="size-5" strokeWidth={1.75} aria-hidden />
                {label}
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
