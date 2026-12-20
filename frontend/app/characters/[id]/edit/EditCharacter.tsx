"use client";

import { useParams, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { CharacterEditor } from "@/components/character/CharacterEditor";
import { api, token } from "@/http/client";
import type { Character } from "@/http/types";

export function EditCharacter() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const [character, setCharacter] = useState<Character | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!token.get()) {
      router.push("/login");
      return;
    }
    Promise.all([api.character(Number(id)), api.me()])
      .then(([c, me]) => {
        if (c.creator_id !== me.id) setError("Only the creator can edit this character.");
        else setCharacter(c);
      })
      .catch((e: Error) => setError(e.message));
  }, [id, router]);

  if (error) return <p role="alert" className="p-6 text-ink-soft">{error}</p>;
  if (!character) return <div className="h-dvh animate-pulse bg-surface-plan" aria-busy />;
  return <CharacterEditor character={character} />;
}
