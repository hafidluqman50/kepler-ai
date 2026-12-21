'use client';

import * as React from 'react';
import * as SliderPrimitive from '@radix-ui/react-slider';
import { twMerge } from 'tailwind-merge';

const Slider = ({ className, ...props }: React.ComponentProps<typeof SliderPrimitive.Root>) => {
    return (
        <SliderPrimitive.Root data-slot="slider" className={twMerge('relative flex h-7 w-full touch-none items-center select-none', className)} {...props}>
            <SliderPrimitive.Track className="relative h-1 w-full grow overflow-hidden rounded-full bg-surface-raised">
                <SliderPrimitive.Range className="absolute h-full bg-ink" />
            </SliderPrimitive.Track>
            <SliderPrimitive.Thumb className="block size-5 rounded-full bg-ink-bright shadow outline-none focus-visible:ring-4 focus-visible:ring-white/20" />
        </SliderPrimitive.Root>
    );
};

export { Slider };
