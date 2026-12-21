import { Suspense } from 'react';
import { CharacterProfile } from './CharacterProfile';

export default function CharacterPage() {
    return (
        <Suspense>
            <CharacterProfile />
        </Suspense>
    );
}
