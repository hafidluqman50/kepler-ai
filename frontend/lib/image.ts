export type UploadKind = 'avatar' | 'cover' | 'persona' | 'script' | 'chat';

const maxSide: Record<UploadKind, number> = { avatar: 1280, cover: 1920, persona: 768, script: 768, chat: 1568 };

const prepareImage = async (file: Blob, kind: UploadKind): Promise<Blob> => {
    if (file.type === 'image/gif') return file;
    const bitmap = await createImageBitmap(file);
    try {
        const limit = maxSide[kind];
        const scale = Math.min(1, limit / Math.max(bitmap.width, bitmap.height));
        const width = Math.max(1, Math.round(bitmap.width * scale));
        const height = Math.max(1, Math.round(bitmap.height * scale));
        const canvas = document.createElement('canvas');
        canvas.width = width;
        canvas.height = height;
        const context = canvas.getContext('2d');
        if (!context) return file;
        context.drawImage(bitmap, 0, 0, width, height);
        const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/webp', 0.9));
        if (blob && blob.type === 'image/webp') return blob;
        const jpeg = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', 0.9));
        return jpeg ?? file;
    } finally {
        bitmap.close();
    }
};

export { prepareImage };
