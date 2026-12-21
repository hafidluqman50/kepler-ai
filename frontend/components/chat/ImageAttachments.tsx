'use client';

import { X } from 'lucide-react';
import { cva } from 'class-variance-authority';

const thumbnailStyle = cva('rounded-[12px] border border-hairline-soft object-cover', {
    variants: { size: { composer: 'size-16', bubble: 'size-28' } },
});

interface ImageAttachmentsProps {
    images: string[];
    onRemove?: (index: number) => void;
    size?: 'composer' | 'bubble';
}

const ImageAttachments = ({ images, onRemove, size = 'bubble' }: ImageAttachmentsProps) => {
    if (images.length === 0) return null;
    return (
        <ul className="flex flex-wrap gap-2">
            {images.map((image, index) => (
                <li key={image} className="relative">
                    {/* eslint-disable-next-line @next/next/no-img-element */}
                    <img src={image} alt={`Attached image ${index + 1}`} className={thumbnailStyle({ size })} />
                    {onRemove && (
                        <button
                            type="button"
                            onClick={() => onRemove(index)}
                            aria-label={`Remove image ${index + 1}`}
                            className="absolute -top-1.5 -right-1.5 flex size-6 items-center justify-center rounded-full bg-canvas text-ink-soft ring-1 ring-hairline-strong"
                        >
                            <X className="size-3.5" />
                        </button>
                    )}
                </li>
            ))}
        </ul>
    );
};

export { ImageAttachments };
