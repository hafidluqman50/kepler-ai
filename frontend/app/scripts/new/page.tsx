'use client';

import { useRouter } from 'next/navigation';
import { useEffect } from 'react';
import { ScriptEditor } from '@/components/script/ScriptEditor';
import { token } from '@/http/client';

export default function NewScriptPage() {
    const router = useRouter();
    useEffect(() => {
        if (!token.get()) router.push('/login');
    }, [router]);

    return <ScriptEditor />;
}
