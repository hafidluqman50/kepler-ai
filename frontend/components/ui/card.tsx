import * as React from 'react';
import { twMerge } from 'tailwind-merge';

const Card = ({ className, ...props }: React.ComponentProps<'div'>) => {
    return <div data-slot="card" className={twMerge('rounded-2xl border border-white/[0.06] bg-surface-plan text-ink', className)} {...props} />;
};

const CardContent = ({ className, ...props }: React.ComponentProps<'div'>) => {
    return <div data-slot="card-content" className={twMerge('p-5', className)} {...props} />;
};

export { Card, CardContent };
