import * as React from 'react';
import { twMerge } from 'tailwind-merge';

const Input = ({ className, type, ...props }: React.ComponentProps<'input'>) => {
    return (
        <input
            type={type}
            data-slot="input"
            className={twMerge(
                'h-12 w-full min-w-0 rounded-md border border-hairline-soft bg-surface-control px-4 text-base text-ink outline-none transition-colors placeholder:text-ink-muted/70 focus-visible:border-ink-soft disabled:cursor-not-allowed disabled:opacity-50',
                className,
            )}
            {...props}
        />
    );
};

export { Input };
