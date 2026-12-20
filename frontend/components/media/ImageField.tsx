"use client";

// Owns: choosing an image for one slot (avatar, cover, persona, script):
// upload from the device (downscaled first) or paste a URL, with a preview.
// Does not own: saving the URL on the record (the parent form does).

import { useRef, useState } from "react";
import { ImageUp, Loader2, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, ApiError } from "@/http/client";
import { prepareImage, type UploadKind } from "@/lib/image";
import { cn } from "@/lib/utils";

/** Uploads a file for kind and returns its URL; throws a readable message. */
export async function uploadImage(file: Blob, kind: UploadKind): Promise<string> {
  const ready = await prepareImage(file, kind);
  try {
    return (await api.uploadImage(ready, kind)).url;
  } catch (e) {
    if (e instanceof ApiError && e.status === 503) throw new Error("Unggah gambar belum aktif di server ini. Tempel URL gambar saja.");
    if (e instanceof ApiError && e.status === 401) throw new Error("Masuk dulu untuk mengunggah gambar.");
    throw new Error(`Gagal mengunggah: ${(e as Error).message}`);
  }
}

export function ImageField({ id, label, kind, value, onChange, shape = "square" }: {
  id: string;
  label: string;
  kind: UploadKind;
  value: string;
  onChange: (url: string) => void;
  shape?: "square" | "wide" | "round";
}) {
  const fileRef = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pasting, setPasting] = useState(false);

  async function pick(file: File) {
    setBusy(true);
    setError(null);
    try {
      onChange(await uploadImage(file, kind));
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
      if (fileRef.current) fileRef.current.value = "";
    }
  }

  const frame = shape === "wide" ? "aspect-[16/9] w-28" : shape === "round" ? "size-16 rounded-full" : "size-16";
  return (
    <div className="flex flex-col gap-2">
      <span id={`${id}-label`} className="text-sm font-medium">{label}</span>
      <div className="flex items-center gap-3">
        <div className={cn("relative shrink-0 overflow-hidden rounded-[12px] bg-surface-control", frame)}>
          {value ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img src={value} alt="" className="size-full object-cover" />
          ) : (
            <ImageUp className="absolute inset-0 m-auto size-5 text-ink-muted" aria-hidden />
          )}
          {busy && <Loader2 className="absolute inset-0 m-auto size-5 animate-spin text-ink" aria-hidden />}
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button type="button" variant="outline" size="sm" disabled={busy} aria-describedby={`${id}-label`} onClick={() => fileRef.current?.click()}>
            {busy ? "Mengunggah…" : value ? "Ganti" : "Unggah gambar"}
          </Button>
          {!pasting && <Button type="button" variant="ghost" size="sm" onClick={() => setPasting(true)}>Tempel URL</Button>}
          {value && <Button type="button" variant="ghost" size="icon-sm" aria-label={`Hapus ${label.toLowerCase()}`} onClick={() => onChange("")}><X /></Button>}
        </div>
        <input ref={fileRef} type="file" accept="image/png,image/jpeg,image/webp,image/gif" hidden onChange={(e) => e.target.files?.[0] && pick(e.target.files[0])} />
      </div>
      {pasting && <Input id={id} inputMode="url" value={value} onChange={(e) => onChange(e.target.value)} placeholder="https://…" autoFocus />}
      <span className="text-xs text-ink-muted">PNG, JPG, WebP atau GIF. Diperkecil otomatis sebelum diunggah.</span>
      {error && <span role="alert" className="text-xs text-accent-pink">{error}</span>}
    </div>
  );
}
