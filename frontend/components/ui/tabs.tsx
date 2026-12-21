'use client';

import * as React from 'react';
import * as TabsPrimitive from '@radix-ui/react-tabs';
import { twMerge } from 'tailwind-merge';

const Tabs = ({ className, ...props }: React.ComponentProps<typeof TabsPrimitive.Root>) => {
    return <TabsPrimitive.Root data-slot="tabs" className={twMerge('flex flex-col gap-4', className)} {...props} />;
};

const TabsList = ({ className, ...props }: React.ComponentProps<typeof TabsPrimitive.List>) => {
    return <TabsPrimitive.List data-slot="tabs-list" className={twMerge('no-scrollbar flex shrink-0 gap-1 overflow-x-auto py-0.5', className)} {...props} />;
};

const TabsTrigger = ({ className, ...props }: React.ComponentProps<typeof TabsPrimitive.Trigger>) => {
    return (
        <TabsPrimitive.Trigger
            data-slot="tabs-trigger"
            className={twMerge(
                'h-10 shrink-0 rounded-full px-4 text-sm font-medium text-ink-muted transition-colors outline-none hover:text-ink focus-visible:ring-2 focus-visible:ring-ring data-[state=active]:bg-primary data-[state=active]:text-on-primary',
                className,
            )}
            {...props}
        />
    );
};

const TabsContent = ({ className, ...props }: React.ComponentProps<typeof TabsPrimitive.Content>) => {
    return <TabsPrimitive.Content data-slot="tabs-content" className={twMerge('outline-none', className)} {...props} />;
};

export { Tabs, TabsList, TabsTrigger, TabsContent };
