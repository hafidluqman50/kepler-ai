"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { Eye, EyeOff } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Wordmark } from "@/components/layout/Wordmark";
import { api, token } from "@/http/client";
import { rememberUser, useSession } from "@/lib/session";

export function AuthForm({ mode }: { mode: "login" | "register" }) {
  const router = useRouter();
  const signUp = mode === "register";
  const [show, setShow] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const session = useSession();
  // Set once this form signs the user in, so the redirect below does not
  // override the form's own destination (sign-up goes to persona onboarding).
  const submitted = useRef(false);

  // Already signed in when the page opened: nothing to do here.
  useEffect(() => {
    if (session.status === "user" && !submitted.current) router.replace("/explore");
  }, [session.status, router]);

  async function submit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    setBusy(true);
    setError(null);
    try {
      const session = signUp
        ? await api.register({
            username: String(f.get("username")),
            email: String(f.get("email")),
            password: String(f.get("password")),
            is_adult: f.get("adult") === "on",
          })
        : await api.login(String(f.get("email")), String(f.get("password")));
      submitted.current = true;
      rememberUser(session.token, session.user);
      token.set(session.token);
      // New accounts set up their persona first, then land on the home feed.
      router.push(signUp ? "/personas?welcome=1" : "/explore");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong");
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="aura mx-auto flex min-h-dvh max-w-md flex-col px-6">
      <header className="flex h-20 items-center justify-between">
        <Wordmark />
        <Button asChild variant="ghost" size="sm">
          <Link href={signUp ? "/login" : "/register"}>{signUp ? "Have an account? Sign in" : "Sign up"}</Link>
        </Button>
      </header>

      <div className="flex flex-1 flex-col gap-8 pt-6 pb-10">
        <div className="flex flex-col gap-3">
          <h1 className="display text-5xl">{signUp ? "Create your account" : "Welcome back"}</h1>
          <p className="text-ink-soft">{signUp ? "One account for all your characters and memories." : "Sign in to pick up where your story left off."}</p>
        </div>

        <form onSubmit={submit} className="flex flex-col gap-5">
          {signUp && (
            <div className="flex flex-col gap-2">
              <Label htmlFor="username">Username</Label>
              <Input id="username" name="username" autoComplete="username" required minLength={3} maxLength={32} placeholder="luqman" />
            </div>
          )}
          <div className="flex flex-col gap-2">
            <Label htmlFor="email">Email</Label>
            <Input id="email" name="email" type="email" autoComplete="email" required placeholder="you@example.com" />
          </div>
          <div className="flex flex-col gap-2">
            <div className="flex items-baseline justify-between">
              <Label htmlFor="password">Password</Label>
              {!signUp && <Link href="#" className="text-sm text-ink-muted hover:text-ink">Forgot password?</Link>}
            </div>
            <div className="relative">
              <Input
                id="password"
                name="password"
                type={show ? "text" : "password"}
                autoComplete={signUp ? "new-password" : "current-password"}
                required
                minLength={8}
                placeholder="At least 8 characters"
                className="pr-12"
              />
              <button
                type="button"
                onClick={() => setShow(!show)}
                aria-label={show ? "Hide password" : "Show password"}
                className="absolute inset-y-0 right-0 grid w-12 place-items-center text-ink-muted hover:text-ink"
              >
                {show ? <EyeOff className="size-4" aria-hidden /> : <Eye className="size-4" aria-hidden />}
              </button>
            </div>
          </div>
          {signUp && (
            <label className="flex items-start gap-3 text-sm leading-6 text-ink-soft">
              <input name="adult" type="checkbox" required className="mt-1 size-4 accent-[var(--primary)]" />
              I am 18 or older and agree to the Terms and Privacy Policy.
            </label>
          )}
          {error && (
            <p role="alert" className="rounded-md bg-tag-pink px-4 py-3 text-sm text-accent-pink">
              {error}
            </p>
          )}
          <Button type="submit" size="md" disabled={busy} className="mt-2">
            {busy ? "Working…" : signUp ? "Create account" : "Sign in"}
          </Button>
        </form>
      </div>
    </main>
  );
}
