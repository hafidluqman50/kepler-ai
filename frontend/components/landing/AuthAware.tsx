'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useEffect } from 'react';
import { ArrowRight } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Avatar } from '@/components/character/CharacterArt';
import { useSession } from '@/lib/session';
import { cva } from 'class-variance-authority';

const headerActionsStyle = cva('ml-auto flex items-center gap-2', { variants: { hidden: { true: 'invisible', false: '' } } });

const HeaderActions = () => {
    const session = useSession();
    const router = useRouter();
    useEffect(() => {
        if (session.status === 'user') router.replace('/explore');
    }, [session.status, router]);
    if (session.status === 'user') {
        return (
            <div className="ml-auto flex items-center gap-2">
                <Button asChild variant="ghost" className="hidden sm:inline-flex">
                    <Link href="/chats">My chats</Link>
                </Button>
                <Link
                    href="/explore"
                    className="flex items-center gap-2 rounded-full bg-surface-control py-1 pr-4 pl-1 text-sm font-medium hover:bg-surface"
                    aria-label={`Open Kepler as @${session.user.username}`}
                >
                    <Avatar name={session.user.username} size={32} />
                    Open Kepler
                </Link>
            </div>
        );
    }

    return (
        <div className={headerActionsStyle({ hidden: session.status === 'loading' })}>
            <Button asChild variant="ghost" className="px-3 sm:px-4">
                <Link href="/login">Sign in</Link>
            </Button>
            <Button asChild>
                <Link href="/register">Start free</Link>
            </Button>
        </div>
    );
};

const PrimaryCTA = ({ size = 'md' }: { size?: 'md' | 'lg' }) => {
    const session = useSession();
    return (
        <div className="flex flex-wrap gap-3">
            {session.status === 'user' ? (
                <Button asChild size={size}>
                    <Link href="/chats">
                        Continue your story <ArrowRight aria-hidden />
                    </Link>
                </Button>
            ) : (
                <Button asChild size={size}>
                    <Link href="/register">
                        Start free <ArrowRight aria-hidden />
                    </Link>
                </Button>
            )}
            <Button asChild size={size} variant="outline">
                <Link href="/explore">Explore characters</Link>
            </Button>
        </div>
    );
};

export { HeaderActions, PrimaryCTA };
