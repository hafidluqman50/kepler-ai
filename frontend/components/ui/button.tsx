import * as React from 'react';
import { Slot } from '@radix-ui/react-slot';
import { cva, type VariantProps } from 'class-variance-authority';
import { twMerge } from 'tailwind-merge';

const buttonVariants = cva(
    'inline-flex shrink-0 items-center justify-center gap-2 whitespace-nowrap rounded-full font-medium transition-[background,opacity,transform] outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-canvas active:translate-y-px disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:size-4 [&_svg]:shrink-0',
    {
        variants: {
            variant: {
                default: 'bg-primary text-on-primary hover:bg-ink-bright',
                secondary: 'bg-surface-raised text-ink hover:bg-surface',
                outline: 'border border-hairline-soft bg-transparent text-ink-bright hover:bg-surface-control',
                ghost: 'text-ink-bright hover:bg-surface-control',
                create: 'bg-gradient-to-r from-aura-pink to-aura-orange text-white hover:opacity-90',
                link: 'rounded-none px-0 text-ink underline-offset-4 hover:underline',
            },
            size: {
                default: 'h-10 px-4 text-[15px]',
                sm: 'h-9 px-3 text-sm',
                md: 'h-12 px-8 text-[17px]',
                lg: 'h-14 px-8 text-[17px]',
                icon: 'size-10',
                'icon-sm': 'size-9',
            },
        },
        defaultVariants: { variant: 'default', size: 'default' },
    },
);

const Button = ({
    className,
    variant,
    size,
    asChild = false,
    ...props
}: React.ComponentProps<'button'> & VariantProps<typeof buttonVariants> & { asChild?: boolean }) => {
    const Comp = asChild ? Slot : 'button';
    return <Comp data-slot="button" className={twMerge(buttonVariants({ variant, size }), className)} {...props} />;
};

export { Button, buttonVariants };
