'use client';

// Owns: the desktop navigation bar (768 px and up).
// Does not own: mobile navigation (BottomNav), the landing header (HeaderActions).

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { Plus, Settings } from 'lucide-react';
import { cva } from 'class-variance-authority';
import { Avatar } from '@/components/character/CharacterArt';
import { Wordmark } from '@/components/layout/Wordmark';
import { Button } from '@/components/ui/button';
import { useSession } from '@/lib/session';

const sectionStyle = cva(
    'flex h-10 shrink-0 items-center gap-2 rounded-full px-3 text-[15px] whitespace-nowrap transition-colors hover:text-ink-bright lg:px-4',
    {
        variants: {
            active: { true: 'bg-surface-control font-medium text-ink-bright', false: 'text-ink-soft' },
            withAvatar: { true: 'pl-1.5 lg:pl-1.5', false: '' },
        },
        defaultVariants: { withAvatar: false },
    },
);

const publicSections = [{ href: '/explore', label: 'Explore', paths: ['/explore', '/characters'] }];
const memberSections = [
    { href: '/chats', label: 'My chats', paths: ['/chats'] },
    { href: '/scripts', label: 'Scripts', paths: ['/scripts'] },
];

const TopNav = () => {
    const path = usePathname();
    const session = useSession();
    const isGuest = session.status === 'guest';
    const isIn = (paths: string[]) => paths.some((section) => path === section || path.startsWith(`${section}/`));
    const current = (paths: string[]) => (isIn(paths) ? 'page' : undefined);

    return (
        <header className="sticky top-0 z-30 hidden border-b border-hairline-soft bg-canvas/90 backdrop-blur-md md:block">
            <nav aria-label="Main" className="flex h-16 items-center gap-1 px-8 xl:px-12 2xl:px-16">
                <div className="mr-2 lg:mr-5">
                    <Wordmark href="/explore" />
                </div>
                {[...publicSections, ...(isGuest ? [] : memberSections)].map(({ href, label, paths }) => (
                    <Link key={href} href={href} aria-current={current(paths)} className={sectionStyle({ active: isIn(paths) })}>
                        {label}
                    </Link>
                ))}
                {isGuest ? (
                    <div className="ml-auto flex items-center gap-2">
                        <Button asChild variant="ghost">
                            <Link href="/login">Sign in</Link>
                        </Button>
                        <Button asChild>
                            <Link href="/register">Start free</Link>
                        </Button>
                    </div>
                ) : (
                    <div className="ml-auto flex items-center gap-1">
                        <Button asChild variant="create" size="sm" className="mr-2">
                            <Link href="/characters/new">
                                <Plus aria-hidden /> Create
                            </Link>
                        </Button>
                        <Link href="/settings" aria-current={current(['/settings'])} className={sectionStyle({ active: isIn(['/settings']) })}>
                            <Settings aria-hidden className="size-4" /> Settings
                        </Link>
                        <Link
                            href="/personas"
                            aria-current={current(['/personas'])}
                            className={sectionStyle({ active: isIn(['/personas']), withAvatar: true })}
                        >
                            <Avatar name={session.user?.username ?? ''} size={28} /> Profile
                        </Link>
                    </div>
                )}
            </nav>
        </header>
    );
};

export { TopNav };
