'use client';

import { useParams, useRouter } from 'next/navigation';
import { useEffect, useState } from 'react';
import { CharacterEditor } from '@/components/character/CharacterEditor';
import { api, token } from '@/http/client';
import type { Character } from '@/http/types';
import { PageSkeleton } from '@/components/layout/PageSkeleton';

const EditCharacter = () => {
    const { id } = useParams<{ id: string }>();
    const router = useRouter();
    const [character, setCharacter] = useState<Character | null>(null);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        if (!token.get()) {
            router.push('/login');
            return;
        }

        Promise.all([api.character(id), api.me()])
            .then(([loaded, currentUser]) => {
                if (loaded.creator_id !== currentUser.id) setError('Only the creator can edit this character.');
                else setCharacter(loaded);
            })
            .catch((failure: Error) => setError(failure.message));
    }, [id, router]);

    if (error)
        return (
            <p role="alert" className="p-6 text-ink-soft">
                {error}
            </p>
        );
    if (!character) return <PageSkeleton />;
    return <CharacterEditor character={character} />;
};

export { EditCharacter };
