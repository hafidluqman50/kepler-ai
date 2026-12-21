import Link from 'next/link';
import { BookOpen, Braces, Eye, FileImage, KeyRound, MessagesSquare, Smartphone, SlidersHorizontal, UserRound } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Wordmark } from '@/components/layout/Wordmark';
import { OrbHero } from '@/components/landing/OrbHero';
import { HeaderActions, PrimaryCTA } from '@/components/landing/AuthAware';
import { Avatar } from '@/components/character/CharacterArt';
import { cva } from 'class-variance-authority';

const previewChatStyle = cva('flex h-12 items-center gap-3 rounded-full px-3 text-sm font-medium', {
    variants: { active: { true: 'bg-primary text-on-primary', false: 'text-ink-muted' } },
});

const providers = ['OpenRouter', 'DeepSeek', 'OpenAI', 'Private proxy', 'Local Ollama'];

const steps = [
    { n: '01', title: 'Connect your model', body: 'Paste a base URL and API key from any OpenAI-compatible provider. Your key is stored encrypted.' },
    { n: '02', title: 'Pick or import a character', body: 'Browse community characters, build your own, or import a Tavern PNG card, image and all.' },
    {
        n: '03',
        title: 'Tell stories without limits',
        body: 'Replies stream in as they are written. Tune memory, persona and reply style at any point in the story.',
    },
];

const features = [
    { icon: MessagesSquare, title: 'Multiple greetings', body: 'Up to 10 greetings per character. Start the story from a different angle every time.' },
    { icon: UserRound, title: 'Your persona', body: 'Decide who you are in the story, with your own avatar and backstory.' },
    { icon: BookOpen, title: 'Memory you control', body: 'A summary and key facts are kept per chat. Read them, fix them, or delete them.' },
    { icon: SlidersHorizontal, title: 'Full generation control', body: "Temperature, reply length, context and author's note, all set per chat." },
    { icon: FileImage, title: 'Rich character pages', body: 'Markdown descriptions with images, a cover, tags and a clear content rating.' },
    { icon: Smartphone, title: 'Built for your phone', body: 'Every screen is designed at 390 px first. Comfortable from the couch.' },
];

const faqs = [
    {
        q: 'Is Kepler free?',
        a: 'Yes. Kepler charges nothing and never caps your messages. You pay for the model directly to the provider you pick, and many providers offer free models.',
    },
    {
        q: 'Is my API key safe?',
        a: 'Keys are encrypted with AES-256-GCM on the server and never sent back to the browser. All you ever see is a hint like sk-…a1b2.',
    },
    {
        q: 'Can I bring characters from other platforms?',
        a: 'Yes. Import a Tavern PNG card (the format SillyTavern and most roleplay platforms use): the definition, greetings, lorebook and image all come along.',
    },
    {
        q: 'What about mature content?',
        a: 'Every character is rated Limited or Unrestricted. Accounts must be 18+, characters under 18 are never allowed, and Unrestricted content only shows to signed-in users.',
    },
];

export default function Landing() {
    return (
        <div className="overflow-x-clip">
            <div aria-hidden className="scroll-progress fixed inset-x-0 top-0 z-50 hidden h-0.5 origin-left bg-gradient-to-r from-aura-pink to-aura-orange" />

            <header className="relative z-20 mx-auto flex h-20 max-w-[1240px] items-center gap-6 px-5">
                <Wordmark />
                <nav aria-label="Main" className="hidden flex-1 justify-center gap-1 md:flex">
                    {[
                        ['#why', 'Why Kepler'],
                        ['#how', 'How it works'],
                        ['/explore', 'Characters'],
                        ['#faq', 'FAQ'],
                    ].map(([href, label]) => (
                        <Link key={href} href={href} className="rounded-full px-3 py-1.5 text-[15px] font-medium text-ink hover:bg-surface-control">
                            {label}
                        </Link>
                    ))}
                </nav>
                <HeaderActions />
            </header>

            <section className="aura hero-out mx-auto grid max-w-[1240px] items-center gap-8 px-5 pt-10 pb-16 md:grid-cols-[1.2fr_1fr] md:pt-20">
                <div className="flex flex-col gap-7">
                    <Badge variant="outline" className="self-start">
                        Bring your own AI model · unlimited messages
                    </Badge>
                    <h1 className="display text-[clamp(3rem,8vw,6rem)] text-ink">Build worlds. Characters remember everything.</h1>
                    <p className="max-w-lg text-lg leading-7 text-ink-soft">
                        Chat and roleplay with community characters, or create your own. Lorebooks and scripts bring your worlds to life, and you can use any AI
                        model you like.
                    </p>
                    <PrimaryCTA />
                    <ul className="flex flex-wrap gap-x-5 gap-y-2 text-sm text-ink-muted">
                        <li>Import Tavern PNG cards</li>
                        <li>Lorebooks &amp; JavaScript scripts</li>
                        <li>A prompt you can inspect</li>
                    </ul>
                </div>
                <OrbHero className="h-[340px] md:h-[460px]" />
            </section>

            <section aria-label="App preview" className="mx-auto max-w-[1240px] px-5 pb-24">
                <div className="tilt-in overflow-hidden rounded-[36px] border border-white/[0.06] bg-surface-black p-3 shadow-[0_25px_50px_-12px_rgba(0,0,0,0.25)] md:p-5">
                    <div className="grid min-h-[460px] overflow-hidden rounded-[24px] bg-canvas md:grid-cols-[248px_1fr_280px]">
                        <aside className="hidden flex-col gap-1 border-r border-hairline-soft p-3 md:flex">
                            {['Mira', 'Detective Arsa', 'Captain Raka'].map((characterName, index) => (
                                <div key={characterName} className={previewChatStyle({ active: index === 0 })}>
                                    <Avatar name={characterName} size={28} />
                                    {characterName}
                                </div>
                            ))}
                        </aside>
                        <div className="flex flex-col gap-5 p-5">
                            <p className="text-[17px] leading-relaxed text-ink-soft">
                                <em className="text-ink-muted">wipes the counter with a smile.</em> Soaked, huh? Sit down. First coffee’s on me.
                            </p>
                            <p className="self-end rounded-[20px] bg-surface px-4 py-3 text-[17px]">
                                Do you still remember the recipe I told you about last week?
                            </p>
                            <div className="flex flex-col gap-2">
                                <p className="text-[17px] leading-relaxed text-ink-soft">
                                    Your mom’s custard cake, the one burnt at the edges. I tried making it last night.
                                </p>
                                <Badge variant="pink" className="self-start font-mono">
                                    recalled MEM-031
                                </Badge>
                            </div>
                            <div className="mt-auto flex h-14 items-center rounded-[20px] border border-hairline-soft bg-surface-control px-4 text-ink-muted">
                                Reply to Mira…
                            </div>
                        </div>
                        <aside className="hidden flex-col gap-3 border-l border-hairline-soft p-5 md:flex">
                            <span className="text-xs font-medium text-ink-muted">Memory · Mira</span>
                            {["Her mom's custard cake recipe.", 'Just changed jobs, often home late.', 'Prefers hot chocolate.'].map((memory, index) => (
                                <div key={memory} className="border-b border-hairline-soft pb-3">
                                    <span className="font-mono text-xs text-ink-muted">MEM-0{31 - index * 3}</span>
                                    <p className="text-sm text-ink-soft">{memory}</p>
                                </div>
                            ))}
                        </aside>
                    </div>
                </div>
            </section>

            <section id="why" className="mx-auto max-w-[1240px] px-5 pb-24">
                <h2 className="reveal display mb-4 max-w-3xl text-[clamp(2.5rem,5vw,4.1rem)]">More than chatting with a bot.</h2>
                <p className="reveal mb-12 max-w-2xl text-lg text-ink-soft">Three things that make stories on Kepler feel alive, and entirely yours.</p>
                <div className="stagger grid gap-4 lg:grid-cols-3">
                    <article className="reveal flex flex-col gap-5 rounded-[24px] bg-surface p-6">
                        <span className="grid size-11 place-items-center rounded-[12px] bg-surface-control">
                            <KeyRound className="size-5" aria-hidden />
                        </span>
                        <div className="flex flex-col gap-2">
                            <h3 className="text-2xl font-medium">Your model, no limits</h3>
                            <p className="text-ink-muted">
                                Connect any OpenAI-compatible endpoint. Switch models anytime, keep several profiles, and never hit a message quota from Kepler.
                            </p>
                        </div>
                        <div className="mt-auto flex flex-wrap gap-2">
                            {providers.map((provider) => (
                                <span key={provider} className="rounded-full bg-surface-control px-3 py-1 text-xs text-ink-soft">
                                    {provider}
                                </span>
                            ))}
                        </div>
                    </article>
                    <article className="reveal flex flex-col gap-5 rounded-[24px] bg-surface p-6">
                        <span className="grid size-11 place-items-center rounded-[12px] bg-surface-control">
                            <Braces className="size-5" aria-hidden />
                        </span>
                        <div className="flex flex-col gap-2">
                            <h3 className="text-2xl font-medium">Worlds that react</h3>
                            <p className="text-ink-muted">
                                Lorebooks bring in world knowledge the moment it comes up. JavaScript scripts shift the scene based on what just happened. Reuse
                                them across characters.
                            </p>
                        </div>
                        <pre className="mt-auto overflow-x-auto rounded-[16px] bg-canvas p-4 font-mono text-[12px] leading-5 text-ink-soft">{`if (context.chat.last_message.includes("thunder")) {
  context.character.scenario +=
    " Lightning strikes; the lights flicker.";
}`}</pre>
                    </article>
                    <article className="reveal flex flex-col gap-5 rounded-[24px] bg-surface p-6">
                        <span className="grid size-11 place-items-center rounded-[12px] bg-surface-control">
                            <Eye className="size-5" aria-hidden />
                        </span>
                        <div className="flex flex-col gap-2">
                            <h3 className="text-2xl font-medium">No black box</h3>
                            <p className="text-ink-muted">
                                The prompt preview shows exactly what the AI receives, how many tokens each part takes, which lore entries are active, and what
                                every script did.
                            </p>
                        </div>
                        <div className="mt-auto flex flex-wrap gap-2 font-mono text-xs">
                            {[
                                ['personality', '412'],
                                ['scenario', '186'],
                                ['lore · Dusk Mountain', '64'],
                                ['history', '2,840'],
                            ].map(([key, value]) => (
                                <span key={key} className="rounded-full bg-surface-control px-3 py-1 text-ink-soft">
                                    {key} · {value}
                                </span>
                            ))}
                        </div>
                    </article>
                </div>
            </section>

            <section id="how" className="mx-auto max-w-[1240px] px-5 pb-24">
                <h2 className="reveal display mb-12 text-[clamp(2.5rem,5vw,4.1rem)]">Start in three steps.</h2>
                <ol className="stagger grid gap-4 md:grid-cols-3">
                    {steps.map((item) => (
                        <li key={item.n} className="reveal flex flex-col gap-3 border-t border-hairline-strong pt-6">
                            <span className="font-mono text-sm text-aura-pink">{item.n}</span>
                            <h3 className="text-xl font-medium">{item.title}</h3>
                            <p className="text-ink-muted">{item.body}</p>
                        </li>
                    ))}
                </ol>
            </section>

            <section id="fitur" className="mx-auto max-w-[1240px] px-5 pb-24">
                <h2 className="reveal display mb-12 max-w-3xl text-[clamp(2.5rem,5vw,4.1rem)]">Everything a long story needs.</h2>
                <div className="stagger grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    {features.map((item) => (
                        <div key={item.title} className="reveal flex flex-col gap-3 rounded-[24px] bg-surface p-6">
                            <item.icon className="size-5 text-ink-soft" aria-hidden />
                            <h3 className="text-xl font-medium">{item.title}</h3>
                            <p className="text-base leading-6 text-ink-muted">{item.body}</p>
                        </div>
                    ))}
                </div>
            </section>

            <section className="mx-auto max-w-[1240px] px-5 pb-24">
                <div className="reveal grid items-center gap-8 rounded-[36px] bg-surface p-6 md:grid-cols-[1fr_1.1fr] md:p-10">
                    <div className="flex flex-col gap-5">
                        <Badge variant="outline" className="self-start">
                            For creators
                        </Badge>
                        <h2 className="display text-[clamp(2.2rem,4.5vw,3.6rem)]">Your character, ready in five minutes.</h2>
                        <p className="text-ink-soft">
                            A Janitor-style editor with token counts per section, multiple greetings, tags and ratings. Already have a Tavern card? Import it
                            and its image uploads too.
                        </p>
                        <Button asChild size="md" variant="outline" className="self-start">
                            <Link href="/characters/new">Create a character</Link>
                        </Button>
                    </div>
                    <div className="flex flex-col gap-3 rounded-[24px] bg-canvas p-5">
                        <div className="flex items-center gap-3">
                            <Avatar name="Mira" size={48} />
                            <div className="flex flex-col">
                                <span className="font-medium">Mira</span>
                                <span className="text-sm text-ink-muted">A witch barista in a café that opens when it rains</span>
                            </div>
                        </div>
                        <div className="flex flex-wrap gap-1.5">
                            <Badge variant="green">Limited</Badge>
                            {['Slice of life', 'Fantasy', 'Lorebook · 12'].map((text) => (
                                <span key={text} className="rounded-full bg-surface-control px-2.5 py-0.5 text-xs text-ink-soft">
                                    {text}
                                </span>
                            ))}
                        </div>
                        <div className="grid grid-cols-3 gap-2 font-mono text-xs text-ink-muted">
                            {[
                                ['Permanent', '1,334'],
                                ['Greetings', '3/10'],
                                ['Scripts', '2'],
                            ].map(([key, value]) => (
                                <div key={key} className="rounded-[12px] bg-surface-control p-3">
                                    <div>{key}</div>
                                    <div className="mt-1 text-base text-ink">{value}</div>
                                </div>
                            ))}
                        </div>
                    </div>
                </div>
            </section>

            <section id="faq" className="mx-auto max-w-3xl px-5 pb-24">
                <h2 className="reveal display mb-8 text-[clamp(2.2rem,4.5vw,3.6rem)]">Frequently asked questions</h2>
                <div className="flex flex-col gap-2">
                    {faqs.map((item) => (
                        <details key={item.q} className="reveal group rounded-[20px] bg-surface p-5">
                            <summary className="flex cursor-pointer list-none items-center justify-between gap-4 text-lg font-medium">
                                {item.q}
                                <span aria-hidden className="text-ink-muted transition-transform group-open:rotate-45">
                                    +
                                </span>
                            </summary>
                            <p className="mt-3 text-ink-soft">{item.a}</p>
                        </details>
                    ))}
                </div>
            </section>

            <section className="aura px-5 py-[120px] text-center">
                <div className="reveal mx-auto flex max-w-2xl flex-col items-center gap-6">
                    <h2 className="display text-[clamp(2.5rem,6vw,5.5rem)]">Your next story starts with one message.</h2>
                    <PrimaryCTA size="lg" />
                </div>
            </section>

            <footer className="border-t border-hairline-strong">
                <div className="mx-auto flex max-w-[1240px] flex-wrap items-center gap-6 px-5 py-8 text-sm text-ink-soft">
                    <Wordmark />
                    <span className="flex-1 text-xs">© 2026 Kepler</span>
                    <Link href="/explore">Characters</Link>
                    <Link href="/scripts">Scripts</Link>
                    <Link href="#faq">FAQ</Link>
                </div>
            </footer>
        </div>
    );
}
