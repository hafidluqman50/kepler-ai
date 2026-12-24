'use client';

import Link from 'next/link';
import { useParams, useRouter } from 'next/navigation';
import { useEffect, useEffectEvent, useRef, useState } from 'react';
import { ChevronLeft, ChevronRight, Copy, Pencil, RotateCcw, Split, StepForward, Trash2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Avatar } from '@/components/character/CharacterArt';
import { Markdown } from '@/components/character/Markdown';
import { readSummaryFailure, summaryPaused, writeSummaryFailure } from '@/lib/summary';
import { fillNames } from '@/lib/utils';
import { ChatSettingsSheet, type SettingsTab } from '@/components/chat/ChatSettingsSheet';
import { ChatMenu } from '@/components/chat/ChatMenu';
import { ChatListSheet } from '@/components/chat/ChatListSheet';
import { TypingDots } from '@/components/chat/TypingDots';
import { Thinking } from '@/components/chat/Thinking';
import { ToolActivity } from '@/components/chat/ToolActivity';
import { ImageAttachments } from '@/components/chat/ImageAttachments';

import { api, ApiError } from '@/http/client';
import type { Character, Chat, ChatMessage, ChatTotals, MemoryState, Persona, StoppedTurn, ToolActivity as ToolActivityData } from '@/http/types';
import { ContextUsage } from '@/components/chat/ContextUsage';
import { Composer } from '@/components/chat/Composer';
import { SceneStatus } from '@/components/chat/SceneStatus';
import { MessageEditor } from '@/components/chat/MessageEditor';
import { DeleteChatSheet } from '@/components/chat/DeleteChatSheet';
import { DeleteMessageSheet } from '@/components/chat/DeleteMessageSheet';
import { ForkSheet } from '@/components/chat/ForkSheet';
import { cva } from 'class-variance-authority';

const maxSummaryRounds = 40;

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
    const [liveTools, setLiveTools] = useState<ToolActivityData[]>([]);
    const summarizingRef = useRef(false);
    const summarizeOnLoad = useEffectEvent((messageCount: number) => void summarize(messageCount));

    useEffect(() => {
        api.chat(chatId)
            .then(async (detail) => {
                setChat(detail.chat);
                setMessages(detail.messages);
                setMemory(detail.memory);
                setTotals(detail.totals);
                if (detail.memory.memory_due) summarizeOnLoad(detail.messages.length);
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
        list.current?.scrollTo({ top: list.current.scrollHeight });
    }, [messages, streaming, liveTools]);

    const newestMessage = messages.at(-1);
    const sceneComplete = !!newestMessage?.scene && (!chat?.off_screen || !!newestMessage.scene.story);
    const needsScene = !!chat?.scene_status && streaming === null && newestMessage?.role === 'assistant' && newestMessage.id > 0 && !sceneComplete;
    const sceneKey = `${newestMessage?.id}:${newestMessage?.swipe_index ?? 0}`;
    const [written, setWritten] = useState(false);
    const [settledScene, setSettledScene] = useState<string | null>(null);
    useEffect(() => {
        if (!needsScene) return;
        api.refreshScene(chatId)
            .then((described) =>
                setMessages((current) =>
                    current.map((message) =>
                        message.id === described.id && message.content === described.content && message.swipe_index === described.swipe_index
                            ? described
                            : message,
                    ),
                ),
            )
            .catch((failure) => console.warn('scene status failed', failure))
            .finally(() => setSettledScene(sceneKey));
    }, [needsScene, chatId, sceneKey]);

    const persona = personas.find((candidate) => candidate.id === chat?.persona_id);

    async function summarize(messageCount: number) {
        if (summarizingRef.current || summaryPaused(chatId, messageCount)) return;
        summarizingRef.current = true;
        setSummarizing(true);
        try {
            for (let round = 0; round < maxSummaryRounds; round++) {
                const state = await api.compactMemory(chatId);
                setMemory(state);
                writeSummaryFailure(chatId, null);
                if (!state.memory_due) break;
            }

            const detail = await api.chat(chatId);
            setMemory(detail.memory);
            setTotals(detail.totals);
        } catch (failure) {
            writeSummaryFailure(chatId, { messageCount, error: failure instanceof Error ? failure.message : 'unknown error' });
        } finally {
            summarizingRef.current = false;
            setSummarizing(false);
        }
    }

    async function run(kind: 'send' | 'regenerate' | 'continue', content = '', images: string[] = []) {
        setError(null);
        setNeedsLLM(false);
        setSettledScene(null);
        setStreaming('');
        setThinking('');
        setLiveTools([]);
        setWritten(false);
        setMode(kind);
        const ctrl = new AbortController();
        abort.current = ctrl;
        const sentMessage = kind === 'send' && (content !== '' || images.length > 0);
        if (sentMessage) {
            setMessages((current) => [...current, { id: -Date.now(), role: 'user', content, images, created_at: new Date().toISOString() }]);
        }

        const replaceLast = kind !== 'send';
        const base = replaceLast ? messages.at(-1) : undefined;
        const draft = { text: '', reasoning: '' };
        const handlers = {
            onDelta: (text: string) => {
                draft.text += text;
                setStreaming(draft.text);
            },
            onReasoning: (text: string) => {
                draft.reasoning += text;
                setThinking(draft.reasoning);
            },
            onTool: (activity: ToolActivityData) =>
                setLiveTools((current) =>
                    current.some((item) => item.id === activity.id)
                        ? current.map((item) => (item.id === activity.id ? activity : item))
                        : [...current, activity],
                ),
            onWritten: () => setWritten(true),
            onDone: (message: ChatMessage, memoryDue: boolean, nextTotals: ChatTotals | null) => {
                setMessages((current) => {
                    const last = current[current.length - 1];
                    if (replaceLast && last?.role === 'assistant' && last.id === message.id) return [...current.slice(0, -1), message];
                    return [...current, message];
                });
                if (nextTotals) setTotals(nextTotals);
                if (memoryDue) void summarize(messages.length + (kind === 'send' ? 1 : 0) + (sentMessage ? 1 : 0));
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
            else if (draft.text.trim()) await keepStopped({ kind, message_id: base?.id ?? 0, base: base?.content ?? '', ...draft });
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

    async function clearOffScreen() {
        const cleared = await api.clearOffScreen(chatId);
        setSettledScene(null);
        setMessages((current) => current.map((message) => (message.id === cleared.id ? cleared : message)));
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
    const busy = streaming !== null;
    const memoryCount = memory?.entries.length ?? 0;
    const scene = chat?.scene_status ? messages.findLast((message) => message.scene)?.scene : null;
    const updatingScene = busy || (needsScene && settledScene !== sceneKey);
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
                    <span className="text-xs text-ink-muted">
                        {busy ? (written ? 'updating the scene…' : thinking && !streaming ? 'thinking…' : 'typing…') : `As ${persona?.name ?? 'you'}`}
                    </span>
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
            {chat?.scene_status && (scene || updatingScene) && <SceneStatus scene={scene ?? null} updating={updatingScene} onClearOffScreen={clearOffScreen} />}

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
            <Composer
                chat={chat}
                characterName={name}
                personas={personas}
                busy={busy}
                suggestions={chat?.scene_status && !busy ? (newestMessage?.scene?.suggestions ?? []) : []}
                onSend={(text, images) => run('send', text, images)}
                onStop={() => abort.current?.abort()}
                onPatch={patch}
                onError={setError}
            />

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
                    summaryError={readSummaryFailure(chat.id)?.error ?? null}
                    onPatch={patch}
                    onSaveMemory={async (input) => setMemory(await api.saveMemory(chat.id, input))}
                    onSummarize={async () => {
                        const state = await api.compactMemory(chat.id, true);
                        writeSummaryFailure(chat.id, null);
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
