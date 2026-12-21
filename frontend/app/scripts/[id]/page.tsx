import { Suspense } from 'react';
import { ScriptDetail } from './ScriptDetail';

export default function ScriptPage() {
    return (
        <Suspense>
            <ScriptDetail />
        </Suspense>
    );
}
