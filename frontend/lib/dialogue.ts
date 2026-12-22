// Owns: finding speech (text in double quotes) in rendered story text and marking it.
// Does not own: colours and spacing (components/character/Markdown.tsx).

import type { Element, ElementContent, Root, RootContent, Text } from 'hast';

const QUOTES = /(["“”])/;
const FINISHED_SENTENCE = /[.!?…]["”']?\s*$/;
const TEXT_BLOCKS = new Set(['p', 'li', 'blockquote']);

type Speech = { open: boolean; before: string };

const textNode = (value: string): Text => ({ type: 'text', value });
const spanNode = (className: string, children: ElementContent[]): Element => ({
    type: 'element',
    tagName: 'span',
    properties: { className: [className] },
    children,
});

const markText = (value: string, speech: Speech): ElementContent[] => {
    const marked: ElementContent[] = [];
    let pending = '';

    const flush = () => {
        if (pending) marked.push(speech.open ? spanNode('dialogue', [textNode(pending)]) : textNode(pending));
        speech.before += pending;
        pending = '';
    };

    for (const part of value.split(QUOTES)) {
        if (!QUOTES.test(part)) {
            pending += part;
        } else if (speech.open) {
            pending += part;
            flush();
            speech.open = false;
        } else {
            flush();
            if (FINISHED_SENTENCE.test(speech.before)) marked.push(spanNode('dialogue-break', []));
            speech.open = true;
            pending = part;
        }
    }

    flush();
    return marked;
};

const markInline = (children: ElementContent[], speech: Speech): ElementContent[] =>
    children.flatMap((child) => {
        if (child.type === 'text') return markText(child.value, speech);
        if (child.type === 'element' && child.tagName !== 'code') child.children = markInline(child.children, speech);
        return [child];
    });

const markBlocks = (nodes: (RootContent | ElementContent)[]) => {
    for (const node of nodes) {
        if (node.type !== 'element' || node.tagName === 'pre') continue;
        const holdsBlocks = node.children.some(
            (child) => child.type === 'element' && (TEXT_BLOCKS.has(child.tagName) || child.tagName === 'ul' || child.tagName === 'ol'),
        );
        if (TEXT_BLOCKS.has(node.tagName) && !holdsBlocks) node.children = markInline(node.children, { open: false, before: '' });
        else markBlocks(node.children);
    }
};

const rehypeDialogue = () => (tree: Root) => markBlocks(tree.children);

export { rehypeDialogue };
