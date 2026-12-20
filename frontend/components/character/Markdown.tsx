import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";

// Renders a creator's description: headings, emphasis, lists, quotes, rules
// and images. Raw HTML is not rendered (react-markdown escapes it by default).
export function Markdown({ children }: { children: string }) {
  return (
    <div className="space-y-4 text-[17px] leading-relaxed text-ink-soft [&_a]:text-ink [&_a]:underline [&_blockquote]:border-l-2 [&_blockquote]:border-hairline-strong [&_blockquote]:pl-4 [&_blockquote]:text-ink-muted [&_blockquote]:italic [&_em]:text-ink [&_h1]:display [&_h1]:text-4xl [&_h1]:text-ink [&_h2]:display [&_h2]:text-3xl [&_h2]:text-ink [&_h3]:text-lg [&_h3]:font-medium [&_h3]:text-ink [&_hr]:border-hairline-strong [&_img]:w-full [&_img]:rounded-[20px] [&_li]:ml-5 [&_ol]:list-decimal [&_strong]:font-semibold [&_strong]:text-ink-bright [&_ul]:list-disc">
      <ReactMarkdown remarkPlugins={[remarkGfm]}>{children}</ReactMarkdown>
    </div>
  );
}
