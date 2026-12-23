import { memo } from 'react';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import { cva } from 'class-variance-authority';

const markdownStyle = cva(
    'space-y-4 text-[17px] leading-relaxed [&_a]:text-ink [&_a]:underline [&_blockquote]:border-l-2 [&_blockquote]:border-hairline-strong [&_blockquote]:pl-4 [&_blockquote]:text-ink-muted [&_blockquote]:italic [&_h1]:display [&_h1]:text-4xl [&_h1]:text-ink [&_h2]:display [&_h2]:text-3xl [&_h2]:text-ink [&_h3]:text-lg [&_h3]:font-medium [&_h3]:text-ink [&_hr]:border-hairline-strong [&_img]:w-full [&_img]:rounded-[20px] [&_li]:ml-5 [&_ol]:list-decimal [&_ul]:list-disc',
    {
        variants: {
            variant: {
                page: 'text-ink-soft [&_em]:text-ink [&_strong]:font-semibold [&_strong]:text-ink-bright',
                story: 'text-ink [&_em]:text-ink-muted [&_strong]:font-medium [&_strong]:text-aura-gold',
            },
        },
        defaultVariants: { variant: 'page' },
    },
);

interface MarkdownProps {
    children: string;
    variant?: 'page' | 'story';
}

const Markdown = memo(function Markdown({ children, variant = 'page' }: MarkdownProps) {
    return (
        <div className={markdownStyle({ variant })}>
            <ReactMarkdown remarkPlugins={[remarkGfm]}>{children}</ReactMarkdown>
        </div>
    );
});

export { Markdown };
