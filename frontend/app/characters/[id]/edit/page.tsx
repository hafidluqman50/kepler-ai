import { Suspense } from 'react';
import { EditCharacter } from './EditCharacter';

export default function EditCharacterPage() {
    return (
        <Suspense>
            <EditCharacter />
        </Suspense>
    );
}
