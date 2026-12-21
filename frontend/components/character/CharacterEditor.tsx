'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useRef, useState } from 'react';
import { ArrowLeft, ArrowRight, Bold, FileUp, Heading2, ImagePlus, Italic, List, Minus, Plus, Quote, Trash2, X } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Textarea } from '@/components/ui/textarea';
import { CharacterArt } from '@/components/character/CharacterArt';
import { Markdown } from '@/components/character/Markdown';
import { api, ApiError } from '@/http/client';
import type { Character, Script } from '@/http/types';
import { ScriptPicker } from '@/components/script/ScriptPicker';
import { ImageField, uploadImage } from '@/components/media/ImageField';
import { readTavernCard } from '@/lib/tavern';
import { estimateTokens } from '@/lib/utils';
import { cva } from 'class-variance-authority';

const sectionTabStyle = cva('h-10 rounded-full px-4 text-sm font-medium', {
    variants: { active: { true: 'bg-primary text-on-primary', false: 'text-ink-muted' } },
});
const sectionLinkStyle = cva('h-11 rounded-full px-4 text-left text-sm font-medium', {
    variants: { active: { true: 'bg-primary text-on-primary', false: 'text-ink-soft hover:bg-surface-control' } },
});
const ratingOptionStyle = cva('flex flex-col gap-1 rounded-[20px] border p-4 text-left', {
    variants: { active: { true: 'border-ink bg-surface-control', false: 'border-hairline-soft' } },
});
const greetingTabStyle = cva('h-10 max-w-44 truncate rounded-full px-4 text-sm', {
    variants: { active: { true: 'bg-primary text-on-primary', false: 'border border-hairline-soft text-ink-soft' } },
});
const previewToggleStyle = cva('h-8 rounded-full px-3 text-xs font-medium', {
    variants: { active: { true: 'bg-surface-raised text-ink', false: 'text-ink-muted' } },
});
const previewTabStyle = cva('h-8 rounded-full px-3 text-xs font-medium', {
    variants: { active: { true: 'bg-primary text-on-primary', false: 'text-ink-muted' } },
});

const suggestedTags = ['Adventure', 'Mystery', 'Slice of life', 'Fantasy', 'Romance', 'Learning', 'Comedy', 'Horror'];
const tagPattern = /^[\p{L}\p{N} ]{3,21}$/u;

type Lore = { title: string; keys: string[]; content: string; always_active: boolean };
type Draft = {
    name: string;
    chat_name: string;
    tagline: string;
    description_md: string;
    avatar_url: string;
    cover_url: string;
    tags: string[];
    content_rating: 'limited' | 'limitless';
    is_public: boolean;
    definition_visible: boolean;
    personality: string;
    scenario: string;
    example_dialogue: string;
    greetings: string[];
    scripts: Script[];
    importedLore: Lore[];
};

const fromCharacter = (character?: Character): Draft => {
    return {
        name: character?.name ?? '',
        chat_name: character?.chat_name ?? '',
        tagline: character?.tagline ?? '',
        description_md: character?.description_md ?? '',
        avatar_url: character?.avatar_url ?? '',
        cover_url: character?.cover_url ?? '',
        tags: character?.tags ?? [],
        content_rating: character?.content_rating ?? 'limited',
        is_public: character?.is_public ?? true,
        definition_visible: character?.definition_visible ?? true,
        personality: character?.personality ?? '',
        scenario: character?.scenario ?? '',
        example_dialogue: character?.example_dialogue ?? '',
        greetings: character?.greetings?.length ? character.greetings.map((greeting) => greeting.content) : [''],
        scripts: character?.scripts ?? [],
        importedLore: [],
    };
};

const CharacterEditor = ({ character }: { character?: Character }) => {
    const router = useRouter();
    const editing = Boolean(character);
    const [draft, setD] = useState<Draft>(() => fromCharacter(character));
    const [section, setSection] = useState<'general' | 'definition'>('general');
    const [greeting, setG] = useState(0);
    const [greetPreview, setGreetPreview] = useState(false);
    const [tagText, setTagText] = useState('');
    const [notice, setNotice] = useState<string | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [busy, setBusy] = useState(false);
    const fileRef = useRef<HTMLInputElement>(null);

    const set = <K extends keyof Draft>(key: K, value: Draft[K]) => setD((previous) => ({ ...previous, [key]: value }));
    const permanent = estimateTokens(draft.personality) + estimateTokens(draft.scenario);
    const total = permanent + draft.greetings.reduce((left, item) => left + estimateTokens(item), 0) + estimateTokens(draft.example_dialogue);

    function addTag(raw: string) {
        const text = raw.trim();
        if (!text) return;
        if (!tagPattern.test(text)) return setNotice('Tags use letters, numbers and spaces only, 3–21 characters.');
        if (draft.tags.some((item) => item.toLowerCase() === text.toLowerCase())) return setTagText('');
        if (draft.tags.length >= 10) return setNotice('Up to 10 tags.');
        set('tags', [...draft.tags, text]);
        setTagText('');
        setNotice(null);
    }

    async function importCard(file: File) {
        const card = await readTavernCard(file);
        if (!card) return setNotice('This file is not a valid Tavern PNG card.');
        setD((previous) => ({
            ...previous,
            name: card.name || previous.name,
            personality: card.personality || previous.personality,
            scenario: card.scenario || previous.scenario,
            example_dialogue: card.example || previous.example_dialogue,
            greetings: card.greetings.length ? card.greetings.slice(0, 10) : previous.greetings,
            description_md: card.notes || previous.description_md,
            tags: card.tags.filter((text) => tagPattern.test(text)).slice(0, 10),
            importedLore: card.lore.length ? card.lore : previous.importedLore,
        }));
        setG(0);
        setNotice(`Imported card "${card.name}". Uploading its image as the avatar…`);
        try {
            const address = await uploadImage(file, 'avatar');
            setD((previous) => ({ ...previous, avatar_url: address }));
            setNotice(`Imported card "${card.name}"; its image is now the avatar.`);
        } catch (failure) {
            setNotice(`Imported card "${card.name}". ${(failure as Error).message}`);
        }
    }

    function moveGreeting(dir: -1 | 1) {
        const otherIndex = greeting + dir;
        if (otherIndex < 0 || otherIndex >= draft.greetings.length) return;
        const next = [...draft.greetings];
        [next[greeting], next[otherIndex]] = [next[otherIndex], next[greeting]];
        set('greetings', next);
        setG(otherIndex);
    }

    async function save() {
        setBusy(true);
        setError(null);
        let scriptIds = draft.scripts.map((script) => script.id);
        if (draft.importedLore.length) {
            try {
                const script = await api.saveScript({
                    name: `${draft.name || 'Character'} · Lorebook`.slice(0, 100),
                    kind: 'lorebook',
                    theme: 'purple',
                    description: 'Imported from a Tavern card.',
                    image_url: null,
                    message_depth: 4,
                    lore_placement: 'world',
                    insert_depth: 2,
                    is_public: false,
                    code: '',
                    entries: draft.importedLore.slice(0, 200).map((label) => ({ ...label, enabled: true, priority: 0 })),
                });

                scriptIds = [...scriptIds, script.id];
                setD((previous) => ({ ...previous, importedLore: [], scripts: [...previous.scripts, script] }));
            } catch (failure) {
                if (failure instanceof ApiError && failure.status === 401) return router.push('/login');
                setError(`Could not create the lorebook from the card: ${(failure as Error).message}`);
                setBusy(false);
                return;
            }
        }

        const input = {
            name: draft.name,
            chat_name: draft.chat_name,
            tagline: draft.tagline,
            description_md: draft.description_md,
            personality: draft.personality,
            scenario: draft.scenario,
            example_dialogue: draft.example_dialogue,
            avatar_url: draft.avatar_url || null,
            cover_url: draft.cover_url || null,
            tags: draft.tags,
            content_rating: draft.content_rating,
            is_public: draft.is_public,
            definition_visible: draft.definition_visible,
            greetings: draft.greetings.filter((item) => item.trim()).map((content) => ({ content })),
            script_ids: scriptIds,
        };

        try {
            const saved = character ? await api.updateCharacter(character.id, input) : await api.createCharacter(input);
            router.push(`/characters/${saved.id}`);
        } catch (failure) {
            if (failure instanceof ApiError && failure.status === 401) return router.push('/login');
            setError(failure instanceof Error ? failure.message : 'Could not save');
            setBusy(false);
        }
    }

    const preview = (
        <div className="overflow-hidden rounded-[24px] bg-surface-plan">
            <CharacterArt name={draft.name || '?'} src={draft.avatar_url} className="aspect-square w-full rounded-none" />
            <div className="flex flex-col gap-2 p-4">
                <span className="text-lg font-medium">{draft.chat_name || draft.name || 'Character name'}</span>
                <span className="line-clamp-2 text-sm text-ink-muted">{draft.tagline || 'Your short bio shows here.'}</span>
                <div className="flex flex-wrap gap-1">
                    <Badge variant={draft.content_rating === 'limitless' ? 'pink' : 'green'}>
                        {draft.content_rating === 'limitless' ? 'Unrestricted' : 'Limited'}
                    </Badge>
                    {draft.tags.slice(0, 3).map((text) => (
                        <Badge key={text}>{text}</Badge>
                    ))}
                </div>
                <span className="font-mono text-xs text-ink-muted">
                    {draft.definition_visible ? `${total.toLocaleString('en-US')} tokens` : 'Tokens hidden'}
                </span>
            </div>
        </div>
    );

    return (
        <main className="mx-auto min-h-dvh max-w-6xl">
            <header className="sticky top-0 z-20 border-b border-hairline-soft bg-canvas/90 backdrop-blur-md">
                <div className="flex h-14 items-center gap-2 px-2">
                    <Button asChild variant="ghost" size="icon" aria-label="Close">
                        <Link href={character ? `/characters/${character.id}` : '/explore'}>
                            <X />
                        </Link>
                    </Button>
                    <h1 className="flex-1 font-medium">{editing ? 'Edit character' : 'New character'}</h1>
                    <input
                        ref={fileRef}
                        type="file"
                        accept="image/png"
                        hidden
                        onChange={(event) => event.target.files?.[0] && importCard(event.target.files[0])}
                    />
                    <Button variant="outline" size="sm" onClick={() => fileRef.current?.click()}>
                        <FileUp /> Import Tavern PNG
                    </Button>
                </div>
                <div role="tablist" aria-label="Sections" className="flex gap-1 px-3 pb-2 md:hidden">
                    {(['general', 'definition'] as const).map((sectionName) => (
                        <button
                            key={sectionName}
                            role="tab"
                            aria-selected={section === sectionName}
                            onClick={() => setSection(sectionName)}
                            className={sectionTabStyle({ active: section === sectionName })}
                        >
                            {sectionName === 'general' ? 'General' : 'Definition'}
                        </button>
                    ))}
                </div>
            </header>

            <div className="md:grid md:grid-cols-[260px_1fr] md:gap-10 md:px-6">
                <aside className="hidden flex-col gap-6 pt-6 md:flex">
                    <nav aria-label="Sections" className="flex flex-col gap-1">
                        {(['general', 'definition'] as const).map((sectionName) => (
                            <button
                                key={sectionName}
                                onClick={() => setSection(sectionName)}
                                aria-current={section === sectionName ? 'page' : undefined}
                                className={sectionLinkStyle({ active: section === sectionName })}
                            >
                                {sectionName === 'general' ? 'General' : 'Definition'}
                            </button>
                        ))}
                    </nav>
                    <div className="sticky top-20 flex flex-col gap-2">
                        <span className="text-xs font-medium text-ink-muted">Preview</span>
                        {preview}
                    </div>
                </aside>

                <div className="flex flex-col gap-8 px-4 pt-5 pb-36 md:px-0">
                    {notice && (
                        <p role="status" className="rounded-md bg-surface-control px-4 py-3 text-sm text-ink-soft">
                            {notice}
                        </p>
                    )}

                    {section === 'general' ? (
                        <>
                            <details className="rounded-[24px] md:hidden">
                                <summary className="cursor-pointer text-sm text-ink-muted">Show card preview</summary>
                                <div className="mt-3 max-w-60">{preview}</div>
                            </details>

                            <Group title="Images" hint="Upload an avatar and a cover. Importing a Tavern PNG card uploads its image as the avatar.">
                                <div className="grid gap-5 sm:grid-cols-2">
                                    <ImageField
                                        id="avatar"
                                        label="Avatar"
                                        kind="avatar"
                                        value={draft.avatar_url}
                                        onChange={(value) => set('avatar_url', value)}
                                    />
                                    <ImageField
                                        id="cover"
                                        label="Cover"
                                        kind="cover"
                                        shape="wide"
                                        value={draft.cover_url}
                                        onChange={(value) => set('cover_url', value)}
                                    />
                                </div>
                            </Group>

                            <Field id="name" label="Title" required>
                                <Input id="name" value={draft.name} maxLength={80} onChange={(event) => set('name', event.target.value)} />
                            </Field>
                            <Field id="chatname" label="Chat name" hint="Optional. Shown in chats instead of the title, and used as {{char}} in the prompt.">
                                <Input id="chatname" value={draft.chat_name} maxLength={80} onChange={(event) => set('chat_name', event.target.value)} />
                            </Field>
                            <Field id="bio" label="Short bio" required hint="One line on the character card.">
                                <Input id="bio" value={draft.tagline} maxLength={160} onChange={(event) => set('tagline', event.target.value)} />
                            </Field>
                            <MarkdownField label="Page description" value={draft.description_md} onChange={(value) => set('description_md', value)} />

                            <Group title="Tags" hint="Type and press Enter. Letters, numbers and spaces only, 3–21 characters. Up to 10 tags.">
                                <div className="flex flex-wrap items-center gap-1.5 rounded-md border border-hairline-soft bg-surface-control p-2">
                                    {draft.tags.map((text) => (
                                        <span key={text} className="inline-flex h-8 items-center gap-1 rounded-full bg-surface-raised pr-1 pl-3 text-sm">
                                            {text}
                                            <button
                                                aria-label={`Remove tag ${text}`}
                                                onClick={() =>
                                                    set(
                                                        'tags',
                                                        draft.tags.filter((item) => item !== text),
                                                    )
                                                }

                                                className="grid size-6 place-items-center rounded-full hover:bg-surface"
                                            >
                                                <X className="size-3.5" />
                                            </button>
                                        </span>
                                    ))}
                                    <input
                                        aria-label="Add tag"
                                        value={tagText}
                                        onChange={(event) => setTagText(event.target.value)}
                                        onKeyDown={(event) => {
                                            if (event.key === 'Enter') {
                                                event.preventDefault();
                                                addTag(tagText);
                                            }
                                        }}
                                        placeholder={draft.tags.length ? '' : 'Add a tag'}
                                        className="h-8 min-w-24 flex-1 bg-transparent px-2 text-sm outline-none"
                                    />
                                </div>
                                <div className="flex flex-wrap gap-1.5">
                                    {suggestedTags
                                        .filter((text) => !draft.tags.includes(text))
                                        .map((text) => (
                                            <button
                                                key={text}
                                                onClick={() => addTag(text)}
                                                className="h-8 rounded-full border border-hairline-soft px-3 text-xs text-ink-soft hover:bg-surface-control"
                                            >
                                                + {text}
                                            </button>
                                        ))}
                                </div>
                            </Group>

                            <Group title="Content rating">
                                <div role="radiogroup" aria-label="Content rating" className="grid gap-2 sm:grid-cols-2">
                                    {(
                                        [
                                            ['limited', 'Limited', 'Safe for everyone.'],
                                            ['limitless', 'Unrestricted', 'Mature themes. Only visible to signed-in accounts.'],
                                        ] as const
                                    ).map(([value, label, hint]) => (
                                        <button
                                            key={value}
                                            role="radio"
                                            aria-checked={draft.content_rating === value}
                                            onClick={() => set('content_rating', value)}
                                            className={ratingOptionStyle({ active: draft.content_rating === value })}
                                        >
                                            <span className="font-medium">{label}</span>
                                            <span className="text-sm text-ink-muted">{hint}</span>
                                        </button>
                                    ))}
                                </div>
                                <ul className="list-disc space-y-1 pl-5 text-sm text-ink-muted">
                                    <li>
                                        <strong className="text-ink">Characters under 18 are never allowed, whatever the rating.</strong>
                                    </li>
                                    <li>Characters with mature themes or dialogue must use the Unrestricted rating.</li>
                                    <li>Make sure the character follows Kepler’s community guidelines.</li>
                                </ul>
                            </Group>

                            <div className="divide-y divide-hairline-soft rounded-[24px] bg-surface-plan">
                                <Toggle
                                    id="pub"
                                    title="Public"
                                    hint="Listed in the directory; anyone can chat with it."
                                    checked={draft.is_public}
                                    onChange={(value) => set('is_public', value)}
                                />
                                <Toggle
                                    id="defv"
                                    title="Show definition"
                                    hint="Others can read the personality, scenario and example dialogue. Script contents follow each script's own public setting."
                                    checked={draft.definition_visible}
                                    onChange={(value) => set('definition_visible', value)}
                                />
                            </div>
                        </>
                    ) : (
                        <>
                            <div className="flex flex-col gap-1">
                                <h2 className="display text-4xl">Definition</h2>
                                <p className="text-ink-muted">
                                    The heart of the character: how it talks, acts, and what it knows. You can use {'{{char}}'} and {'{{user}}'}.
                                </p>
                                <p className="text-sm text-ink-muted">
                                    Keep here what matters in every reply. World details such as places, clans or techniques go in a lorebook script, and
                                    writing rules go in your prompt.
                                </p>
                            </div>
                            <Field id="pers" label="Personality" required hint={`${estimateTokens(draft.personality)} tokens · permanent`}>
                                <Textarea
                                    id="pers"
                                    rows={8}
                                    value={draft.personality}
                                    onChange={(event) => set('personality', event.target.value)}
                                    className="font-mono text-sm"
                                    placeholder={
                                        '[Personality= "cold", "loyal", "honest"]\n[Appearance= "long white hair", "blue eyes"]\n[Likes= "{{user}}", "the kingdom"]'
                                    }
                                />
                            </Field>
                            <Field id="scen" label="Scenario" hint={`${estimateTokens(draft.scenario)} tokens · permanent`}>
                                <Textarea
                                    id="scen"
                                    rows={4}
                                    value={draft.scenario}
                                    onChange={(event) => set('scenario', event.target.value)}
                                    placeholder="The context and setting of the conversation."
                                />
                            </Field>

                            <Group
                                title={`Greetings (${draft.greetings.length}/10)`}
                                hint="Long greetings encourage long replies. Write several so people can choose."
                            >
                                <div className="flex flex-wrap items-center gap-1.5">
                                    {draft.greetings.map((item, index) => (
                                        <button
                                            key={index}
                                            aria-pressed={greeting === index}
                                            onClick={() => setG(index)}
                                            className={greetingTabStyle({ active: greeting === index })}
                                        >
                                            {item.trim() ? item.slice(0, 24) : `Greeting ${index + 1}`}
                                        </button>
                                    ))}
                                    {draft.greetings.length < 10 && (
                                        <Button
                                            variant="outline"
                                            size="icon"
                                            aria-label="Add greeting"
                                            onClick={() => {
                                                set('greetings', [...draft.greetings, '']);
                                                setG(draft.greetings.length);
                                            }}
                                        >
                                            <Plus />
                                        </Button>
                                    )}
                                </div>
                                <div className="flex items-center gap-1">
                                    {[
                                        ['Write', false],
                                        ['Preview', true],
                                    ].map(([label, value]) => (
                                        <button
                                            key={String(label)}
                                            onClick={() => setGreetPreview(value as boolean)}
                                            className={previewToggleStyle({ active: greetPreview === value })}
                                        >
                                            {label}
                                        </button>
                                    ))}
                                    <span className="flex-1" />
                                    <Button variant="ghost" size="icon-sm" aria-label="Move left" onClick={() => moveGreeting(-1)} disabled={greeting === 0}>
                                        <ArrowLeft />
                                    </Button>
                                    <Button
                                        variant="ghost"
                                        size="icon-sm"
                                        aria-label="Move right"
                                        onClick={() => moveGreeting(1)}
                                        disabled={greeting === draft.greetings.length - 1}
                                    >
                                        <ArrowRight />
                                    </Button>
                                    {draft.greetings.length > 1 && (
                                        <Button
                                            variant="ghost"
                                            size="icon-sm"
                                            aria-label="Delete this greeting"
                                            onClick={() => {
                                                set(
                                                    'greetings',
                                                    draft.greetings.filter((_, otherIndex) => otherIndex !== greeting),
                                                );
                                                setG(Math.max(0, greeting - 1));
                                            }}
                                        >
                                            <Trash2 />
                                        </Button>
                                    )}
                                </div>
                                {greetPreview ? (
                                    <div className="min-h-40 rounded-md bg-surface-control p-4">
                                        <Markdown>{draft.greetings[greeting] || '_Empty_'}</Markdown>
                                    </div>
                                ) : (
                                    <Textarea
                                        aria-label={`Greeting ${greeting + 1} text`}
                                        rows={8}
                                        value={draft.greetings[greeting]}
                                        onChange={(event) =>
                                            set(
                                                'greetings',
                                                draft.greetings.map((item, index) => (index === greeting ? event.target.value : item)),
                                            )
                                        }

                                        placeholder={'*Ava sits in the grand hall, her eyes searching for {{user}}.*\n— Greetings, dear.'}
                                    />
                                )}
                                <span className="font-mono text-xs text-ink-muted">
                                    {estimateTokens(draft.greetings[greeting] ?? '')} tokens · Markdown: *italic*, **bold**
                                </span>
                            </Group>

                            <Field id="ex" label="Example dialogue" hint={`${estimateTokens(draft.example_dialogue)} tokens`}>
                                <Textarea
                                    id="ex"
                                    rows={8}
                                    value={draft.example_dialogue}
                                    onChange={(event) => set('example_dialogue', event.target.value)}
                                    className="font-mono text-sm"
                                    placeholder={'{{user}}: Hello.\n{{char}}: *bows politely* Welcome.\nEND_OF_DIALOG'}
                                />
                                <span className="text-xs text-ink-muted">Teaches the character’s voice. Separate examples with an END_OF_DIALOG line.</span>
                            </Field>

                            <Group
                                title={`Scripts (${draft.scripts.length}/20)`}
                                hint="Lorebooks and advanced scripts that grow this character's world. They run in order, top first."
                            >
                                <ScriptPicker
                                    attached={draft.scripts}
                                    onChange={(list) => set('scripts', list)}
                                    imported={draft.importedLore.length}
                                    onDropImported={() => set('importedLore', [])}
                                />
                            </Group>
                        </>
                    )}
                </div>
            </div>

            <footer className="fixed inset-x-0 bottom-0 z-20 border-t border-hairline-soft bg-canvas/90 backdrop-blur-md">
                <div className="mx-auto flex max-w-6xl flex-col gap-2 p-4 pb-[max(1rem,env(safe-area-inset-bottom))] md:flex-row md:items-center md:px-6">
                    {error && (
                        <p role="alert" className="rounded-md bg-tag-pink px-4 py-2 text-sm text-accent-pink md:order-2">
                            {error}
                        </p>
                    )}
                    <span className="font-mono text-xs text-ink-muted md:flex-1">
                        Total {total.toLocaleString('en-US')} tokens · Permanent {permanent.toLocaleString('en-US')} tokens
                    </span>
                    <Button size="md" onClick={save} disabled={busy} className="md:order-3">
                        {busy ? 'Saving…' : editing ? 'Save changes' : 'Publish character'}
                    </Button>
                </div>
            </footer>
        </main>
    );
};

const MarkdownField = ({ label, value, onChange }: { label: string; value: string; onChange: (nextValue: string) => void }) => {
    const textareaRef = useRef<HTMLTextAreaElement>(null);
    const [preview, setPreview] = useState(false);
    const [imageUrl, setImageUrl] = useState<string | null>(null);

    function wrap(before: string, after = '', fallback = '') {
        const element = textareaRef.current;
        if (!element) return;
        const { selectionStart: s, selectionEnd: e } = element;
        const picked = value.slice(s, e) || fallback;
        onChange(value.slice(0, s) + before + picked + after + value.slice(e));
        requestAnimationFrame(() => {
            element.focus();
            element.setSelectionRange(s + before.length, s + before.length + picked.length);
        });
    }

    const tools = [
        { id: 'b', label: 'Bold', icon: Bold },
        { id: 'i', label: 'Italic', icon: Italic },
        { id: 'h', label: 'Heading', icon: Heading2 },
        { id: 'ul', label: 'List', icon: List },
        { id: 'q', label: 'Quote', icon: Quote },
        { id: 'hr', label: 'Divider', icon: Minus },
        { id: 'img', label: 'Insert image', icon: ImagePlus },
    ] as const;
    function run(id: (typeof tools)[number]['id']) {
        if (id === 'b') wrap('**', '**', 'bold text');
        else if (id === 'i') wrap('*', '*', 'italic text');
        else if (id === 'h') wrap('\n## ', '', 'Heading');
        else if (id === 'ul') wrap('\n- ', '', 'Item');
        else if (id === 'q') wrap('\n> ', '', 'Quote');
        else if (id === 'hr') wrap('\n---\n');
        else setImageUrl('');
    }

    return (
        <div className="flex flex-col gap-2">
            <div className="flex items-center justify-between">
                <span className="text-sm font-medium">{label}</span>
                <div role="tablist" aria-label="Mode" className="flex rounded-full bg-surface-control p-1">
                    {[
                        ['Write', false],
                        ['Preview', true],
                    ].map(([optionLabel, nextValue]) => (
                        <button
                            key={String(optionLabel)}
                            role="tab"
                            aria-selected={preview === nextValue}
                            onClick={() => setPreview(nextValue as boolean)}
                            className={previewTabStyle({ active: preview === nextValue })}
                        >
                            {optionLabel}
                        </button>
                    ))}
                </div>
            </div>
            <div className="overflow-hidden rounded-[20px] border border-hairline-soft bg-surface-control">
                {preview ? (
                    <div className="min-h-56 p-4">
                        <Markdown>{value || '_Empty_'}</Markdown>
                    </div>
                ) : (
                    <>
                        <div role="toolbar" aria-label="Markdown formatting" className="flex flex-wrap gap-0.5 border-b border-hairline-soft p-1.5">
                            {tools.map(({ id, label: l, icon: Icon }) => (
                                <Button key={id} type="button" variant="ghost" size="icon-sm" aria-label={l} onClick={() => run(id)}>
                                    <Icon />
                                </Button>
                            ))}
                        </div>
                        {imageUrl !== null && (
                            <form
                                className="flex gap-2 border-b border-hairline-soft p-2"
                                onSubmit={(event) => {
                                    event.preventDefault();
                                    if (imageUrl.trim()) wrap(`\n![Image](${imageUrl.trim()})\n`);
                                    setImageUrl(null);
                                }}
                            >
                                <Input
                                    autoFocus
                                    aria-label="Image URL"
                                    value={imageUrl}
                                    onChange={(event) => setImageUrl(event.target.value)}
                                    placeholder="Paste an image URL"
                                    className="h-10"
                                />
                                <Button type="submit" size="sm">
                                    Insert
                                </Button>
                            </form>
                        )}
                        <textarea
                            aria-label={label}
                            ref={textareaRef}
                            value={value}
                            onChange={(event) => onChange(event.target.value)}
                            rows={10}
                            className="block w-full resize-none bg-transparent p-4 font-mono text-sm leading-relaxed outline-none"
                        />
                    </>
                )}
            </div>
        </div>
    );
};

const Group = ({ title, hint, children }: { title: string; hint?: string; children: React.ReactNode }) => {
    return (
        <section className="flex flex-col gap-3">
            <div className="flex flex-col gap-1">
                <h3 className="text-sm font-medium">{title}</h3>
                {hint && <p className="text-xs text-ink-muted">{hint}</p>}
            </div>
            {children}
        </section>
    );
};

interface FieldProps {
    id: string;
    label: string;
    hint?: string;
    required?: boolean;
    children: React.ReactNode;
}

const Field = ({ id, label, hint, required, children }: FieldProps) => {
    return (
        <div className="flex flex-col gap-2">
            <Label htmlFor={id}>
                {label}
                {required && <span className="text-accent-pink"> *</span>}
            </Label>
            {children}
            {hint && <span className="text-xs text-ink-muted">{hint}</span>}
        </div>
    );
};

interface ToggleProps {
    id: string;
    title: string;
    hint: string;
    checked: boolean;
    onChange: (value: boolean) => void;
}

const Toggle = ({ id, title, hint, checked, onChange }: ToggleProps) => {
    return (
        <div className="flex items-center gap-4 p-4">
            <div className="flex flex-1 flex-col gap-0.5">
                <Label htmlFor={id}>{title}</Label>
                <span className="text-xs text-ink-muted">{hint}</span>
            </div>
            <Switch id={id} checked={checked} onCheckedChange={onChange} />
        </div>
    );
};

export { CharacterEditor };
