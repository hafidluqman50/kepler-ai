'use client';

// Owns: accepting files dragged anywhere over the page and the overlay shown meanwhile.
// Does not own: which files are allowed, previews, uploading (ChatRoom).

import { useEffect, useEffectEvent, useState } from 'react';
import { ImagePlus } from 'lucide-react';

interface ImageDropZoneProps {
    disabled: boolean;
    onFiles: (files: FileList) => void;
}

const carriesFiles = (event: DragEvent) => event.dataTransfer?.types.includes('Files') ?? false;

const ImageDropZone = ({ disabled, onFiles }: ImageDropZoneProps) => {
    const [dragging, setDragging] = useState(false);

    const handleOver = useEffectEvent((event: DragEvent) => {
        if (!carriesFiles(event)) return;
        event.preventDefault();
        event.dataTransfer!.dropEffect = disabled ? 'none' : 'copy';
        setDragging(!disabled);
    });

    const handleDrop = useEffectEvent((event: DragEvent) => {
        if (!carriesFiles(event)) return;
        event.preventDefault();
        setDragging(false);
        if (!disabled && event.dataTransfer!.files.length > 0) onFiles(event.dataTransfer!.files);
    });

    useEffect(() => {
        const over = (event: DragEvent) => handleOver(event);
        const drop = (event: DragEvent) => handleDrop(event);
        const leave = (event: DragEvent) => event.relatedTarget === null && setDragging(false);
        window.addEventListener('dragover', over);
        window.addEventListener('drop', drop);
        window.addEventListener('dragleave', leave);
        return () => {
            window.removeEventListener('dragover', over);
            window.removeEventListener('drop', drop);
            window.removeEventListener('dragleave', leave);
        };
    }, []);

    if (!dragging) return null;

    return (
        <div role="status" className="pointer-events-none fixed inset-0 z-50 bg-canvas/80 p-4 backdrop-blur-sm">
            <div className="flex h-full flex-col items-center justify-center gap-3 rounded-[24px] border-2 border-dashed border-ink-soft">
                <ImagePlus aria-hidden className="size-8 text-ink-soft" strokeWidth={1.5} />
                <p className="display text-3xl">Drop photos to attach</p>
            </div>
        </div>
    );
};

export { ImageDropZone };
