import { Suspense } from 'react';
import { ChatRoom } from './ChatRoom';

export default function ChatPage() {
    return (
        <Suspense>
            <ChatRoom />
        </Suspense>
    );
}
