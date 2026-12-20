import * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "@/lib/utils";

const badgeVariants = cva("inline-flex h-6 items-center gap-1.5 rounded-full px-2.5 text-xs font-medium whitespace-nowrap", {
  variants: {
    variant: {
      default: "bg-surface-raised text-ink-soft",
      outline: "border border-hairline-soft text-ink-soft",
      ivory: "bg-ink-bright text-on-primary",
      pink: "rounded-[6px] bg-tag-pink text-accent-pink",
      green: "rounded-[6px] bg-tag-green text-accent-green",
    },
  },
  defaultVariants: { variant: "default" },
});

function Badge({ className, variant, ...props }: React.ComponentProps<"span"> & VariantProps<typeof badgeVariants>) {
  return <span data-slot="badge" className={cn(badgeVariants({ variant }), className)} {...props} />;
}

export { Badge, badgeVariants };
