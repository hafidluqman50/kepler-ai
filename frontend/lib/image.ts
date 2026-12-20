// Downscales an image in the browser and re-encodes it as WebP before upload.
// Keeps uploads under the API's 4 MB limit and drops embedded metadata (such
// as the character JSON inside a Tavern PNG card).

export type UploadKind = "avatar" | "cover" | "persona" | "script";

const maxSide: Record<UploadKind, number> = { avatar: 1280, cover: 1920, persona: 768, script: 768 };

export async function prepareImage(file: Blob, kind: UploadKind): Promise<Blob> {
  if (file.type === "image/gif") return file; // keep animation; the server still checks the size
  const bitmap = await createImageBitmap(file);
  try {
    const limit = maxSide[kind];
    const scale = Math.min(1, limit / Math.max(bitmap.width, bitmap.height));
    const w = Math.max(1, Math.round(bitmap.width * scale));
    const h = Math.max(1, Math.round(bitmap.height * scale));
    const canvas = document.createElement("canvas");
    canvas.width = w;
    canvas.height = h;
    const ctx = canvas.getContext("2d");
    if (!ctx) return file;
    ctx.drawImage(bitmap, 0, 0, w, h);
    const out = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, "image/webp", 0.9));
    // Some browsers cannot encode WebP and return PNG or null; fall back to JPEG.
    if (out && out.type === "image/webp") return out;
    const jpeg = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, "image/jpeg", 0.9));
    return jpeg ?? file;
  } finally {
    bitmap.close();
  }
}
