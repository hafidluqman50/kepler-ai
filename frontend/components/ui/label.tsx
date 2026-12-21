'use client';

import * as React from 'react';
import * as LabelPrimitive from '@radix-ui/react-label';
import { twMerge } from 'tailwind-merge';

const Label = ({ className, ...props }: React.ComponentProps<typeof LabelPrimitive.Root>) => {
    return <LabelPrimitive.Root data-slot="label" className={twMerge('text-sm font-medium text-ink', className)} {...props} />;
};

export { Label };
