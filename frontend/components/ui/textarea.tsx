import * as React from "react";
import { cn } from "@/lib/utils";

function Textarea({ className, ...props }: React.ComponentProps<"textarea">) {
  return (
    <textarea
      data-slot="textarea"
      className={cn(
        "flex min-h-24 w-full resize-none rounded-md border border-hairline-soft bg-surface-control px-4 py-3 text-base leading-relaxed text-ink outline-none transition-colors placeholder:text-ink-muted/70 focus-visible:border-ink-soft disabled:opacity-50",
        className,
      )}
      {...props}
    />
  );
}

export { Textarea };
