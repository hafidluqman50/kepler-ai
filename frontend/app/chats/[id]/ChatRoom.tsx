'use client';

import Link from 'next/link';
import { useParams, useRouter } from 'next/navigation';
import { useEffect, useEffectEvent, useRef, useState } from 'react';
import {
    ArrowUp,
    ChevronLeft,
    ChevronRight,
    Copy,
    Globe,
    Lightbulb,
    Loader2,
    Paperclip,
    Pencil,
    RotateCcw,
    Split,
    Square,
    StepForward,
    Trash2,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Avatar } from '@/components/character/CharacterArt';
import { Markdown } from '@/components/character/Markdown';
import { fillNames } from '@/lib/utils';
import { ChatSettingsSheet, type SettingsTab } from '@/components/chat/ChatSettingsSheet';
import { ChatMenu } from '@/components/chat/ChatMenu';
import { ChatListSheet } from '@/components/chat/ChatListSheet';
import { TypingDots } from '@/components/chat/TypingDots';
import { Thinking } from '@/components/chat/Thinking';
import { ToolActivity } from '@/components/chat/ToolActivity';
import { ImageAttachments } from '@/components/chat/ImageAttachments';
import { prepareImage } from '@/lib/image';

import { api, ApiError } from '@/http/client';
import type { Character, Chat, ChatMessage, ChatTotals, MemoryState, Persona, ReplyLength, StoppedTurn, ToolActivity as ToolActivityData } from '@/http/types';
import { ContextUsage } from '@/components/chat/ContextUsage';
import { MessageEditor } from '@/components/chat/MessageEditor';
import { ImageDropZone } from '@/components/chat/ImageDropZone';
import { DeleteChatSheet } from '@/components/chat/DeleteChatSheet';
import { DeleteMessageSheet } from '@/components/chat/DeleteMessageSheet';
import { ForkSheet } from '@/components/chat/ForkSheet';
import { cva } from 'class-variance-authority';

const thinkToggleStyle = cva('flex h-9 shrink-0 items-center gap-1.5 rounded-full px-3 text-sm', {
    variants: { active: { true: 'bg-tag-green text-accent-green', false: 'text-ink-muted hover:bg-surface-raised' } },
});

const maxImages = 4;

const imageTypes = ['image/png', 'image/jpeg', 'image/webp', 'image/gif'];

type PickedImage = { file: File; preview: string };

const lengths: { value: ReplyLength; label: string }[] = [
    { value: 'short', label: 'Short' },
    { value: 'medium', label: 'Medium' },
    { value: 'long', label: 'Long' },
];

const ChatRoom = () => {
    const { id } = useParams<{ id: string }>();
    const chatId = id;
    const router = useRouter();
    const list = useRef<HTMLDivElement>(null);
    const abort = useRef<AbortController | null>(null);

    const [chat, setChat] = useState<Chat | null>(null);
    const [character, setCharacter] = useState<Character | null>(null);
    const [messages, setMessages] = useState<ChatMessage[]>([]);
    const [memory, setMemory] = useState<MemoryState | null>(null);
    const [totals, setTotals] = useState<ChatTotals | null>(null);
    const [estimate, setEstimate] = useState<number | null>(null);
    const [summarizing, setSummarizing] = useState(false);
    const [personas, setPersonas] = useState<Persona[]>([]);
    const [draft, setDraft] = useState('');
    const [streaming, setStreaming] = useState<string | null>(null);
    const [thinking, setThinking] = useState('');
    const [mode, setMode] = useState<'send' | 'regenerate' | 'continue' | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [needsLLM, setNeedsLLM] = useState(false);
    const [settingsOpen, setSettingsOpen] = useState<SettingsTab | null>(null);
    const [editingIndex, setEditingIndex] = useState<number | null>(null);
    const [deletingIndex, setDeletingIndex] = useState<number | null>(null);
    const [deletingChat, setDeletingChat] = useState(false);
    const [forkingIndex, setForkingIndex] = useState<number | null>(null);
    const [chatListOpen, setChatListOpen] = useState(false);
    const [starting, setStarting] = useState(false);
    const [picked, setPicked] = useState<PickedImage[]>([]);
    const [uploading, setUploading] = useState(false);
    const [liveTools, setLiveTools] = useState<ToolActivityData[]>([]);
    const [hasSearchKey, setHasSearchKey] = useState(false);
    const fileInput = useRef<HTMLInputElement>(null);
    const pickedRef = useRef<PickedImage[]>([]);
    const summarizingRef = useRef(false);
    const summarizeOnLoad = useEffectEvent(() => void summarize());

    useEffect(() => {
        api.chat(chatId)
            .then(async (detail) => {
                setChat(detail.chat);
                setMessages(detail.messages);
                setMemory(detail.memory);
                setTotals(detail.totals);
                if (detail.memory.memory_due) summarizeOnLoad();
                setCharacter(await api.character(detail.chat.character_id));
                setPersonas(await api.personas());
            })
            .catch((failure) => {
                if (failure instanceof ApiError && failure.status === 401) router.push('/login');
                else if (failure instanceof ApiError && (failure.status === 400 || failure.status === 404)) setError('Chat not found.');
                else setError(failure.message);
            });
    }, [chatId, router]);

    const refreshWhenVisible = useEffectEvent(async () => {
        if (document.visibilityState !== 'visible' || !chat || mode || editingIndex !== null || deletingIndex !== null || forkingIndex !== null) return;
        const detail = await api.chat(chatId).catch(() => null);
        if (!detail || abort.current || detail.messages.at(-1)?.id === messages.at(-1)?.id) return;
        setMessages(detail.messages);
        setMemory(detail.memory);
        setTotals(detail.totals);
    });

    useEffect(() => {
        const refresh = () => void refreshWhenVisible();
        document.addEventListener('visibilitychange', refresh);
        return () => document.removeEventListener('visibilitychange', refresh);
    }, []);

    const lastUsage = [...messages].reverse().find((message) => message.role === 'assistant')?.usage ?? null;
    const needsEstimate = !!chat && !lastUsage?.context;
    useEffect(() => {
        if (!needsEstimate) return;
        api.promptPreview(chatId)
            .then((preview) => setEstimate(preview.total_tokens))
            .catch(() => setEstimate(null));
    }, [needsEstimate, chatId]);

    useEffect(() => {
        api.webSearch()
            .then((status) => setHasSearchKey(status.has_key))
            .catch(() => setHasSearchKey(false));
    }, []);

    useEffect(() => {
        pickedRef.current = picked;
    }, [picked]);

    useEffect(() => {
        return () => pickedRef.current.forEach((image) => URL.revokeObjectURL(image.preview));
    }, []);

    useEffect(() => {
        list.current?.scrollTo({ top: list.current.scrollHeight });
    }, [messages, streaming, liveTools]);

    const persona = personas.find((candidate) => candidate.id === chat?.persona_id);

    async function summarize() {
        if (summarizingRef.current) return;
        summarizingRef.current = true;
        setSummarizing(true);
        try {
            for (let round = 0; round < 6; round++) {
                const state = await api.compactMemory(chatId);
                setMemory(state);
                if (!state.memory_due) break;
            }

            const detail = await api.chat(chatId);
            setMemory(detail.memory);
            setTotals(detail.totals);
        } catch {
            // The next reply asks again; a failed summary never blocks the chat.
        } finally {
            summarizingRef.current = false;
            setSummarizing(false);
        }
    }

    async function run(kind: 'send' | 'regenerate' | 'continue', content = '', images: string[] = []) {
        setError(null);
        setNeedsLLM(false);
        setStreaming('');
        setThinking('');
        setLiveTools([]);
        setMode(kind);
        const ctrl = new AbortController();
        abort.current = ctrl;
        if (kind === 'send' && (content || images.length > 0)) {
            setMessages((current) => [...current, { id: -Date.now(), role: 'user', content, images, created_at: new Date().toISOString() }]);
        }

        const replaceLast = kind !== 'send';
        const base = replaceLast ? messages.at(-1) : undefined;
        const written = { text: '', reasoning: '' };
        const handlers = {
            onDelta: (text: string) => {
                written.text += text;
                setStreaming(written.text);
            },
            onReasoning: (text: string) => {
                written.reasoning += text;
                setThinking(written.reasoning);
            },
            onTool: (activity: ToolActivityData) =>
                setLiveTools((current) =>
                    current.some((item) => item.id === activity.id)
                        ? current.map((item) => (item.id === activity.id ? activity : item))
                        : [...current, activity],
                ),
            onDone: (message: ChatMessage, memoryDue: boolean, nextTotals: ChatTotals | null) => {
                setMessages((current) => {
                    const last = current[current.length - 1];
                    if (replaceLast && last?.role === 'assistant' && last.id === message.id) return [...current.slice(0, -1), message];
                    return [...current, message];
                });
                if (nextTotals) setTotals(nextTotals);
                if (memoryDue) void summarize();
            },
            onError: (message: string, code: string) => {
                if (code === 'llm_not_configured') setNeedsLLM(true);
                else setError(message);
            },
        };

        try {
            if (kind === 'send') await api.sendMessage(chatId, content, images, handlers, ctrl.signal);
            else if (kind === 'regenerate') await api.regenerate(chatId, handlers, ctrl.signal);
            else await api.continueReply(chatId, handlers, ctrl.signal);
        } catch (failure) {
            if ((failure as Error).name !== 'AbortError') setError((failure as Error).message);
            else if (written.text.trim()) await keepStopped({ kind, message_id: base?.id ?? 0, base: base?.content ?? '', ...written });
        } finally {
            setStreaming(null);
            setThinking('');
            setLiveTools([]);
            setMode(null);
            abort.current = null;
        }
    }

    async function keepStopped(turn: StoppedTurn) {
        try {
            const detail = await api.stopReply(chatId, turn);
            setMessages(detail.messages);
            setMemory(detail.memory);
            setTotals(detail.totals);
        } catch (failure) {
            setError(failure instanceof Error ? failure.message : 'Could not keep the reply.');
        }
    }

    async function forkFrom(index: number) {
        const target = await savedMessage(index);
        const fork = await api.forkChat(chatId, target.id);
        router.push(`/chats/${fork.id}`);
    }

    async function savedMessage(index: number) {
        if (messages[index].id > 0) return messages[index];
        const detail = await api.chat(chatId);
        setMessages(detail.messages);
        const target = detail.messages[index];
        if (!target || target.role !== messages[index].role) throw new Error('This message is still being saved. Try again.');
        return target;
    }

    async function deleteFrom(index: number, following: boolean) {
        const target = await savedMessage(index);
        const detail = await api.deleteMessage(chatId, target.id, following);
        setMessages(detail.messages);
        setMemory(detail.memory);
        setTotals(detail.totals);
        setEditingIndex(null);
        setDeletingIndex(null);
        setError(null);
    }

    async function saveEdit(index: number, content: string, regenerate: boolean) {
        const target = await savedMessage(index);
        const saved = await api.editMessage(chatId, target.id, content);
        setMessages((current) => current.map((message, otherIndex) => (otherIndex === index ? saved : message)));
        setEditingIndex(null);
        if (!regenerate) return;
        if (index === messages.length - 1) await run('send');
        else await run('regenerate');
    }

    function chapterOf(message: ChatMessage) {
        if (!memory || message.id <= 0 || message.id > memory.covered_until) return { summarized: false };
        const chapter = memory.entries.find(
            (entry) =>
                entry.kind === 'chapter' &&
                entry.from_id !== undefined &&
                entry.to_id !== undefined &&
                message.id >= entry.from_id &&
                message.id <= entry.to_id,
        );
        return { summarized: true, range: chapter?.range };
    }

    function editorFor(message: ChatMessage, index: number) {
        const { summarized, range } = chapterOf(message);
        return (
            <MessageEditor
                initial={message.content}
                summarized={summarized}
                summarizedIn={range}
                allowEmpty={message.role === 'user' && (message.images?.length ?? 0) > 0}
                canRegenerate={index === lastUserIndex}
                onCancel={() => setEditingIndex(null)}
                onSave={(content, regenerate) => saveEdit(index, content, regenerate)}
                onOpenMemory={() => setSettingsOpen('mem')}
            />
        );
    }

    async function swipe(message: ChatMessage, dir: -1 | 1) {
        const count = Math.max(1, message.swipes?.length ?? 0);
        const position = message.swipe_index ?? 0;
        if (dir === 1 && position >= count - 1) return run('regenerate');
        const next = position + dir;
        if (next < 0) return;
        setMessages((current) =>
            current.map((messageItem) =>
                messageItem.id === message.id && messageItem.swipes ? { ...messageItem, swipe_index: next, ...messageItem.swipes[next] } : messageItem,
            ),
        );
        try {
            const saved = await api.selectSwipe(chatId, message.id, next);
            setMessages((current) => current.map((messageItem) => (messageItem.id === message.id ? saved : messageItem)));
        } catch (failure) {
            setError((failure as Error).message);
            setMessages((current) => current.map((messageItem) => (messageItem.id === message.id ? message : messageItem)));
        }
    }

    function pick(files: FileList | null) {
        if (!files) return;
        const room = maxImages - picked.length;
        const images = Array.from(files).filter((file) => imageTypes.includes(file.type));
        const chosen = images.slice(0, room).map((file) => ({ file, preview: URL.createObjectURL(file) }));
        if (images.length < files.length) setError('Only PNG, JPG, WebP and GIF images can be attached.');
        else if (images.length > room) setError(`You can attach up to ${maxImages} images.`);
        else setError(null);
        setPicked((current) => [...current, ...chosen]);
        if (fileInput.current) fileInput.current.value = '';
    }

    function unpick(index: number) {
        setPicked((current) => {
            URL.revokeObjectURL(current[index].preview);
            return current.filter((_, position) => position !== index);
        });
    }

    async function submit(event?: React.FormEvent) {
        event?.preventDefault();
        const text = draft.trim();
        if ((!text && picked.length === 0) || streaming !== null || uploading) return;
        let urls: string[] = [];
        if (picked.length > 0) {
            setUploading(true);
            setError(null);
            try {
                for (const image of picked) {
                    const prepared = await prepareImage(image.file, 'chat');
                    urls = [...urls, (await api.uploadImage(prepared, 'chat')).url];
                }
            } catch (failure) {
                setError(`Could not upload the image: ${(failure as Error).message}`);
                return;
            } finally {
                setUploading(false);
            }

            picked.forEach((image) => URL.revokeObjectURL(image.preview));
            setPicked([]);
        }

        setDraft('');
        run('send', text, urls);
    }

    async function newChat() {
        if (!character || starting) return;
        setStarting(true);
        setError(null);
        try {
            const started = await api.startChat(character.id, 0, chat?.persona_id ?? undefined);
            setChatListOpen(false);
            router.push(`/chats/${started.id}`);
        } catch (failure) {
            setError((failure as Error).message);
        } finally {
            setStarting(false);
        }
    }

    async function patch(changes: Partial<Chat>) {
        if (!chat) return;
        setChat({ ...chat, ...changes });
        setChat(await api.updateChatSettings(chat.id, changes));
    }

    const name = character?.chat_name || character?.name || chat?.title || '';
    const show = (text: string) => fillNames(text, name, persona?.name ?? 'you');
    const lengthIdx = Math.max(
        0,
        lengths.findIndex((option) => option.value === chat?.reply_length),
    );
    const thinkOn = !!chat && chat.reasoning !== 'off';
    const webOn = !!chat?.web_tools && hasSearchKey;
    const busy = streaming !== null;
    const memoryCount = memory?.entries.length ?? 0;
    const lastUserIndex = messages.findLastIndex((message) => message.role === 'user');

    return (
        <main className="mx-auto flex h-dvh max-w-2xl flex-col">
            <header className="flex h-14 shrink-0 items-center gap-2 border-b border-hairline-soft px-2">
                <Button asChild variant="ghost" size="icon" aria-label="Back">
                    <Link href={character ? `/characters/${character.id}` : '/chats'}>
                        <ChevronLeft />
                    </Link>
                </Button>
                <Avatar name={name || '?'} src={character?.avatar_url} size={32} />
                <div className="flex min-w-0 flex-1 flex-col">
                    <h1 className="truncate text-[15px] font-medium leading-5">{name}</h1>
                    <span className="text-xs text-ink-muted">{busy ? (thinking && !streaming ? 'thinking…' : 'typing…') : `As ${persona?.name ?? 'you'}`}</span>
                </div>
                <button
                    onClick={() => setSettingsOpen('mem')}
                    className="flex h-8 items-center gap-1.5 rounded-full bg-tag-green px-3 text-xs font-medium text-accent-green"
                >
                    {summarizing ? 'summarizing…' : `${memoryCount} ${memoryCount === 1 ? 'memory' : 'memories'}`}
                </button>
                <ChatMenu
                    onSettings={() => setSettingsOpen('gen')}
                    onMemory={() => setSettingsOpen('mem')}
                    onNewChat={newChat}
                    onAllChats={() => setChatListOpen(true)}
                    onDelete={() => setDeletingChat(true)}
                    busy={busy}
                    starting={starting}
                />
            </header>
            {chat && <ContextUsage usage={lastUsage} estimate={estimate} contextSize={chat.context_size} totals={totals} />}

            <div ref={list} aria-live="polite" className="no-scrollbar flex flex-1 flex-col gap-6 overflow-y-auto px-4 py-6">
                {messages.map((message, index) => {
                    const newest = index === messages.length - 1;
                    const editing = editingIndex === index;
                    if (message.role === 'user') {
                        return (
                            <div key={message.id} className={userWrapStyle({ editing })}>
                                <ImageAttachments images={message.images ?? []} />
                                {editing
                                    ? editorFor(message, index)
                                    : message.content && (
                                          <div className="rounded-[20px] bg-surface px-4 py-3">
                                              <Markdown variant="story">{message.content}</Markdown>
                                          </div>
                                      )}
                                {!editing && !busy && (
                                    <div className="-mr-1 -mt-1 flex items-center gap-1 text-ink-muted">
                                        <Button variant="ghost" size="icon-sm" aria-label="Edit message" onClick={() => setEditingIndex(index)}>
                                            <Pencil />
                                        </Button>
                                        <Button variant="ghost" size="icon-sm" aria-label="Fork from here" onClick={() => setForkingIndex(index)}>
                                            <Split />
                                        </Button>
                                        <Button variant="ghost" size="icon-sm" aria-label="Delete message" onClick={() => setDeletingIndex(index)}>
                                            <Trash2 />
                                        </Button>
                                    </div>
                                )}
                            </div>
                        );
                    }

                    if (newest && busy && mode === 'regenerate') return null;
                    const live = newest && busy && mode === 'continue';
                    const swipes = Math.max(1, message.swipes?.length ?? 0);
                    const position = (message.swipe_index ?? 0) + 1;
                    return (
                        <div key={message.id} className="flex flex-col gap-2">
                            <span className="text-xs font-medium text-ink-muted">
                                {name}
                                {!!message.silence_hours && <span className="font-normal"> · While you were away</span>}
                            </span>
                            {(message.reasoning || (live && thinking)) && (
                                <Thinking
                                    text={live && thinking ? `${message.reasoning ?? ''}${message.reasoning ? '\n\n' : ''}${thinking}` : message.reasoning!}
                                    live={live && !streaming}
                                />
                            )}
                            {(message.tools ?? []).map((activity) => (
                                <ToolActivity key={activity.id} activity={activity} characterName={name} />
                            ))}
                            {live && liveTools.map((activity) => <ToolActivity key={`live-${activity.id}`} activity={activity} characterName={name} />)}
                            {editing ? (
                                editorFor(message, index)
                            ) : (
                                <Markdown variant="story">{show(live ? joinLive(message.content, streaming ?? '') : message.content)}</Markdown>
                            )}
                            {live && !streaming && !thinking && <TypingDots />}
                            {!newest && !busy && !editing && (
                                <div className="-ml-2 flex items-center gap-1 text-ink-muted">
                                    <Button variant="ghost" size="icon-sm" aria-label="Edit reply" onClick={() => setEditingIndex(index)}>
                                        <Pencil />
                                    </Button>
                                    <Button
                                        variant="ghost"
                                        size="icon-sm"
                                        aria-label="Copy"
                                        onClick={() => navigator.clipboard?.writeText(show(message.content))}
                                    >
                                        <Copy />
                                    </Button>
                                    <Button variant="ghost" size="icon-sm" aria-label="Fork from here" onClick={() => setForkingIndex(index)}>
                                        <Split />
                                    </Button>
                                    <Button variant="ghost" size="icon-sm" aria-label="Delete reply" onClick={() => setDeletingIndex(index)}>
                                        <Trash2 />
                                    </Button>
                                </div>
                            )}
                            {newest && !busy && !editing && (
                                <div className="-ml-2 flex flex-wrap items-center gap-1">
                                    <Button variant="ghost" size="icon-sm" aria-label="Write another version" onClick={() => run('regenerate')}>
                                        <RotateCcw />
                                    </Button>
                                    <Button variant="ghost" size="icon-sm" aria-label="Edit reply" onClick={() => setEditingIndex(index)}>
                                        <Pencil />
                                    </Button>
                                    <Button
                                        variant="ghost"
                                        size="icon-sm"
                                        aria-label="Copy"
                                        onClick={() => navigator.clipboard?.writeText(show(message.content))}
                                    >
                                        <Copy />
                                    </Button>
                                    <Button variant="ghost" size="icon-sm" aria-label="Fork from here" onClick={() => setForkingIndex(index)}>
                                        <Split />
                                    </Button>
                                    <Button variant="ghost" size="icon-sm" aria-label="Delete reply" onClick={() => setDeletingIndex(index)}>
                                        <Trash2 />
                                    </Button>
                                    <span className="flex items-center" aria-label={`Version ${position} of ${swipes}`}>
                                        <Button
                                            variant="ghost"
                                            size="icon-sm"
                                            aria-label="Previous version"
                                            disabled={position <= 1}
                                            onClick={() => swipe(message, -1)}
                                        >
                                            <ChevronLeft />
                                        </Button>
                                        <span className="min-w-9 text-center font-mono text-xs text-ink-muted">
                                            {position}/{swipes}
                                        </span>
                                        <Button
                                            variant="ghost"
                                            size="icon-sm"
                                            aria-label={position >= swipes ? 'Write a new version' : 'Next version'}
                                            onClick={() => swipe(message, 1)}
                                        >
                                            <ChevronRight />
                                        </Button>
                                    </span>
                                    {message.truncated && (
                                        <>
                                            <span className="ml-1 rounded-full bg-tag-pink px-2 py-0.5 text-xs text-accent-pink">Cut off</span>
                                            <Button variant="secondary" size="sm" className="ml-1 h-8" onClick={() => run('continue')}>
                                                <StepForward /> Continue
                                            </Button>
                                        </>
                                    )}
                                </div>
                            )}
                        </div>
                    );
                })}
                {!busy && !needsLLM && editingIndex === null && messages.at(-1)?.role === 'user' && (
                    <Button variant="secondary" size="sm" className="self-end" onClick={() => run('send')}>
                        <RotateCcw /> Get a reply
                    </Button>
                )}
                {busy && mode !== 'continue' && (
                    <div className="flex flex-col gap-2">
                        <span className="text-xs font-medium text-ink-muted">{name}</span>
                        {thinking && <Thinking text={thinking} live={!streaming && liveTools.length === 0} />}
                        {liveTools.map((activity) => (
                            <ToolActivity key={activity.id} activity={activity} characterName={name} />
                        ))}
                        {streaming ? <Markdown variant="story">{show(streaming)}</Markdown> : !thinking && liveTools.length === 0 && <TypingDots />}
                    </div>
                )}
                {needsLLM && (
                    <div role="alert" className="flex flex-col gap-3 rounded-[20px] bg-surface-plan p-4">
                        <p className="text-sm text-ink-soft">No proxy connected yet. Add your OpenAI-compatible endpoint, then send the message again.</p>
                        <Button asChild size="sm" className="self-start">
                            <Link href="/settings">Open proxy settings</Link>
                        </Button>
                    </div>
                )}
                {error && (
                    <p role="alert" className="rounded-md bg-tag-pink px-4 py-3 text-sm text-accent-pink">
                        {error}
                    </p>
                )}
            </div>

            {deletingChat && (
                <DeleteChatSheet
                    chatId={chatId}
                    messageCount={messages.length}
                    onDeleted={() => router.replace('/chats')}
                    onClose={() => setDeletingChat(false)}
                />
            )}
            {forkingIndex !== null && messages[forkingIndex] && (
                <ForkSheet messageCount={forkingIndex + 1} onFork={() => forkFrom(forkingIndex)} onClose={() => setForkingIndex(null)} />
            )}
            {deletingIndex !== null && messages[deletingIndex] && (
                <DeleteMessageSheet
                    following={messages.length - deletingIndex - 1}
                    summarized={chapterOf(messages[deletingIndex]).summarized}
                    summarizedIn={chapterOf(messages[deletingIndex]).range}
                    onDelete={(following) => deleteFrom(deletingIndex, following)}
                    onOpenMemory={() => {
                        setDeletingIndex(null);
                        setSettingsOpen('mem');
                    }}
                    onClose={() => setDeletingIndex(null)}
                />
            )}
            <ImageDropZone
                disabled={uploading}
                onFiles={(files) => {
                    pick(files);
                    document.getElementById('composer')?.focus();
                }}
            />
            <form onSubmit={submit} className="shrink-0 border-t border-hairline-soft p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]">
                <div className="flex flex-col gap-2 rounded-[20px] border border-hairline-soft bg-surface-control p-2">
                    {picked.length > 0 && (
                        <div className="px-1 pt-1">
                            <ImageAttachments images={picked.map((image) => image.preview)} onRemove={uploading ? undefined : unpick} size="composer" />
                        </div>
                    )}
                    <label className="sr-only" htmlFor="composer">
                        Message to {name}
                    </label>
                    <textarea
                        id="composer"
                        rows={1}
                        value={draft}
                        onChange={(event) => setDraft(event.target.value)}
                        onPaste={(event) => {
                            if (event.clipboardData.files.length === 0 || uploading) return;
                            if (event.clipboardData.types.includes('text/plain')) return;
                            event.preventDefault();
                            pick(event.clipboardData.files);
                        }}
                        onKeyDown={(event) => {
                            if (event.key === 'Enter' && !event.shiftKey) {
                                event.preventDefault();
                                submit();
                            }
                        }}
                        placeholder={`Reply to ${name}…`}
                        className="max-h-40 min-h-11 w-full resize-none bg-transparent px-2 py-2.5 text-base outline-none placeholder:text-ink-muted/70"
                    />
                    <div className="flex min-w-0 items-center gap-1">
                        <label className="relative min-w-0 shrink">
                            <span className="sr-only">Persona</span>
                            <select
                                value={chat?.persona_id ?? ''}
                                onChange={(event) => patch({ persona_id: Number(event.target.value) })}
                                className="h-9 w-full max-w-40 appearance-none truncate rounded-full border border-hairline-soft bg-canvas pr-3 pl-3 text-sm text-ink-soft"
                            >
                                {personas.map((candidate) => (
                                    <option key={candidate.id} value={candidate.id}>
                                        As {candidate.name}
                                    </option>
                                ))}
                            </select>
                        </label>
                        <button
                            type="button"
                            onClick={() => patch({ reasoning: thinkOn ? 'off' : 'medium' })}
                            aria-pressed={thinkOn}
                            title="Ask the model to think before it answers. Set the level in chat settings."
                            className={thinkToggleStyle({ active: thinkOn })}
                        >
                            <Lightbulb className="size-4" aria-hidden /> <span className="max-[400px]:sr-only">Think</span>
                        </button>
                        {hasSearchKey ? (
                            <button
                                type="button"
                                onClick={() => patch({ web_tools: !webOn })}
                                aria-pressed={webOn}
                                title="Let the character search the web and read pages while it answers."
                                className={thinkToggleStyle({ active: webOn })}
                            >
                                <Globe className="size-4" aria-hidden /> <span className="max-[400px]:sr-only">Web</span>
                            </button>
                        ) : (
                            <Link
                                href="/settings?tab=tools"
                                title="Add a Tavily API key in Settings → Tools to turn on web search."
                                className={thinkToggleStyle({ active: false })}
                            >
                                <Globe className="size-4" aria-hidden /> <span className="max-[400px]:sr-only">Web</span>
                            </Link>
                        )}
                        <button
                            type="button"
                            onClick={() => patch({ reply_length: lengths[(lengthIdx + 1) % 3].value })}
                            className="h-9 shrink-0 rounded-full px-2.5 text-sm text-ink-muted hover:bg-surface-raised"
                            aria-label={`Reply length: ${lengths[lengthIdx].label}`}
                        >
                            {lengths[lengthIdx].label}
                        </button>
                        <span className="min-w-0 flex-1" />
                        <input ref={fileInput} type="file" accept={imageTypes.join(',')} multiple hidden onChange={(event) => pick(event.target.files)} />
                        <Button
                            type="button"
                            variant="ghost"
                            size="icon"
                            className="shrink-0"
                            aria-label="Attach images"
                            disabled={busy || uploading || picked.length >= maxImages}
                            onClick={() => fileInput.current?.click()}
                        >
                            <Paperclip />
                        </Button>
                        {streaming !== null ? (
                            <Button type="button" size="icon" variant="secondary" className="shrink-0" aria-label="Stop" onClick={() => abort.current?.abort()}>
                                <Square />
                            </Button>
                        ) : (
                            <Button
                                type="submit"
                                size="icon"
                                className="shrink-0"
                                aria-label="Send"
                                disabled={uploading || (!draft.trim() && picked.length === 0)}
                            >
                                {uploading ? <Loader2 className="animate-spin" /> : <ArrowUp />}
                            </Button>
                        )}
                    </div>
                </div>
            </form>

            {character && chatListOpen && (
                <ChatListSheet
                    characterId={character.id}
                    characterName={name}
                    currentChatId={chatId}
                    onClose={() => setChatListOpen(false)}
                    onNewChat={newChat}
                />
            )}
            {chat && settingsOpen && (
                <ChatSettingsSheet
                    onClose={() => setSettingsOpen(null)}
                    initialTab={settingsOpen}
                    chat={chat}
                    memory={memory}
                    onPatch={patch}
                    onSaveMemory={async (input) => setMemory(await api.saveMemory(chat.id, input))}
                    onSummarize={async () => {
                        const state = await api.compactMemory(chat.id, true);
                        setMemory(state);
                        return state;
                    }}
                />
            )}
        </main>
    );
};

const joinLive = (previous: string, next: string) => {
    if (!next) return previous;
    if (!previous || /\s$/.test(previous) || /^[\s\p{P}]/u.test(next)) return previous + next;
    return `${previous} ${next}`;
};

export { ChatRoom };

const userWrapStyle = cva('flex flex-col items-end gap-2 self-end', {
    variants: { editing: { true: 'w-full max-w-2xl', false: 'max-w-[85%]' } },
});
