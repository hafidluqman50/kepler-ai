'use client';

import { useEffect, useState, useSyncExternalStore } from 'react';
import { api, AUTH_EVENT, token } from '@/http/client';
import type { User } from '@/http/types';

const subscribe = (onChange: () => void) => {
    window.addEventListener(AUTH_EVENT, onChange);
    window.addEventListener('storage', onChange);
    return () => {
        window.removeEventListener(AUTH_EVENT, onChange);
        window.removeEventListener('storage', onChange);
    };
};

const useToken = (): string | null | undefined => {
    return useSyncExternalStore(
        subscribe,
        () => token.get(),
        () => undefined,
    );
};

const users = new Map<string, Promise<User>>();

const rememberUser = (text: string, user: User) => {
    users.set(text, Promise.resolve(user));
};

export type SessionState = { status: 'loading'; user: null } | { status: 'guest'; user: null } | { status: 'user'; user: User };

const useSession = (): SessionState => {
    const text = useToken();
    const [loaded, setLoaded] = useState<{ token: string; user: User } | null>(null);

    useEffect(() => {
        if (!text) return;
        let alive = true;
        if (!users.has(text)) users.set(text, api.me());
        users.get(text)!.then(
            (user) => alive && setLoaded({ token: text, user }),
            () => {
                users.delete(text);
            },
        );
        return () => {
            alive = false;
        };
    }, [text]);

    if (text === undefined) return { status: 'loading', user: null };
    if (text === null) return { status: 'guest', user: null };
    if (loaded?.token === text) return { status: 'user', user: loaded.user };
    return { status: 'loading', user: null };
};

const signOut = () => {
    users.clear();
    token.set(null);
};

export { useToken, rememberUser, useSession, signOut };
