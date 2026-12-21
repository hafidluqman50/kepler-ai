'use client';

import * as React from 'react';
import * as SwitchPrimitive from '@radix-ui/react-switch';
import { twMerge } from 'tailwind-merge';

const Switch = ({ className, ...props }: React.ComponentProps<typeof SwitchPrimitive.Root>) => {
    return (
        <SwitchPrimitive.Root
            data-slot="switch"
            className={twMerge(
                'peer inline-flex h-6 w-11 shrink-0 items-center rounded-full border border-hairline-strong p-0.5 transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring data-[state=checked]:border-transparent data-[state=checked]:bg-primary data-[state=unchecked]:bg-surface-control',
                className,
            )}
            {...props}
        >
            <SwitchPrimitive.Thumb className="block size-[18px] rounded-full bg-ink-muted transition-transform data-[state=checked]:translate-x-5 data-[state=checked]:bg-on-primary" />
        </SwitchPrimitive.Root>
    );
};

export { Switch };
