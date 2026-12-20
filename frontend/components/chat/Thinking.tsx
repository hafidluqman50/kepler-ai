"use client";

import { useState } from "react";
import { ChevronDown, Lightbulb } from "lucide-react";
import { cn } from "@/lib/utils";

/**
 * The model's thinking for a reply. Open and live while the model is still
 * thinking (live), collapsed afterwards.
 */
export function Thinking({ text, live = false }: { text: string; live?: boolean }) {
  const [open, setOpen] = useState(false);
  const shown = live || open;
  return (
    <div className="flex flex-col gap-2 rounded-[16px] border border-hairline-soft bg-surface-plan">
      <button
        type="button"
        onClick={() => setOpen((o) => !o)}
        aria-expanded={shown}
        disabled={live}
        className="flex items-center gap-2 px-3.5 py-2.5 text-left text-sm text-ink-muted"
      >
        <Lightbulb aria-hidden className={cn("size-4", live && "text-accent-green")} />
        <span className="flex-1">{live ? "Sedang berpikir…" : "Proses berpikir"}</span>
        {!live && <ChevronDown aria-hidden className={cn("size-4 transition-transform", open && "rotate-180")} />}
      </button>
      {shown && (
        <p className="max-h-72 overflow-y-auto border-t border-hairline-soft px-3.5 py-3 text-sm leading-relaxed whitespace-pre-wrap text-ink-muted">
          {text}
        </p>
      )}
    </div>
  );
}
