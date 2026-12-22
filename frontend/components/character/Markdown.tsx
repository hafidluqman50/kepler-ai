import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import { cva } from 'class-variance-authority';
import { rehypeDialogue } from '@/lib/dialogue';

const markdownStyle = cva(
    'space-y-4 text-[17px] leading-relaxed text-ink-soft [&_a]:text-ink [&_a]:underline [&_blockquote]:border-l-2 [&_blockquote]:border-hairline-strong [&_blockquote]:pl-4 [&_blockquote]:text-ink-muted [&_blockquote]:italic [&_h1]:display [&_h1]:text-4xl [&_h1]:text-ink [&_h2]:display [&_h2]:text-3xl [&_h2]:text-ink [&_h3]:text-lg [&_h3]:font-medium [&_h3]:text-ink [&_hr]:border-hairline-strong [&_img]:w-full [&_img]:rounded-[20px] [&_li]:ml-5 [&_ol]:list-decimal [&_strong]:font-semibold [&_strong]:text-ink-bright [&_ul]:list-disc',
    {
        variants: {
            variant: {
                page: '[&_em]:text-ink',
                story: '[&_.dialogue]:font-medium [&_.dialogue]:text-aura-gold [&_.dialogue]:not-italic [&_.dialogue-break]:block [&_.dialogue-break]:h-3',
            },
        },
        defaultVariants: { variant: 'page' },
    },
);

interface MarkdownProps {
    children: string;
    variant?: 'page' | 'story';
}

const Markdown = ({ children, variant = 'page' }: MarkdownProps) => {
    return (
        <div className={markdownStyle({ variant })}>
            <ReactMarkdown remarkPlugins={[remarkGfm]} rehypePlugins={variant === 'story' ? [rehypeDialogue] : []}>
                {children}
            </ReactMarkdown>
        </div>
    );
};

export { Markdown };
