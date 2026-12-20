"use client";

// Owns: the browser's view of "who is signed in" for every page.
// State tier: client. The token lives in localStorage (http/client.ts); the
// user record is fetched from /me once per token and kept in memory for the
// life of the tab.

import { useEffect, useState, useSyncExternalStore } from "react";
import { api, AUTH_EVENT, token } from "@/http/client";
import type { User } from "@/http/types";

function subscribe(onChange: () => void) {
  window.addEventListener(AUTH_EVENT, onChange);
  window.addEventListener("storage", onChange); // sign-in or sign-out in another tab
  return () => {
    window.removeEventListener(AUTH_EVENT, onChange);
    window.removeEventListener("storage", onChange);
  };
}

/** The token, or undefined while rendering on the server (not known yet). */
export function useToken(): string | null | undefined {
  return useSyncExternalStore(subscribe, () => token.get(), () => undefined);
}

// Per-tab cache: one /me request per token.
const users = new Map<string, Promise<User>>();

/** Remember the user returned by login/register so no /me round trip is needed. */
export function rememberUser(t: string, user: User) {
  users.set(t, Promise.resolve(user));
}

export type SessionState =
  | { status: "loading"; user: null }
  | { status: "guest"; user: null }
  | { status: "user"; user: User };

export function useSession(): SessionState {
  const t = useToken();
  const [loaded, setLoaded] = useState<{ token: string; user: User } | null>(null);

  useEffect(() => {
    if (!t) return;
    let alive = true;
    if (!users.has(t)) users.set(t, api.me());
    users.get(t)!.then(
      (user) => alive && setLoaded({ token: t, user }),
      () => {
        users.delete(t); // a 401 already cleared the token in http/client.ts
      },
    );
    return () => {
      alive = false;
    };
  }, [t]);

  if (t === undefined) return { status: "loading", user: null };
  if (t === null) return { status: "guest", user: null };
  if (loaded?.token === t) return { status: "user", user: loaded.user };
  return { status: "loading", user: null };
}

export function signOut() {
  users.clear();
  token.set(null);
}
