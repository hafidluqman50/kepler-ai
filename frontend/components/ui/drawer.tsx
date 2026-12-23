'use client';

import * as React from 'react';
import { Drawer as DrawerPrimitive } from 'vaul';
import { twMerge } from 'tailwind-merge';

const Drawer = (props: React.ComponentProps<typeof DrawerPrimitive.Root>) => {
    return <DrawerPrimitive.Root data-slot="drawer" {...props} />;
};

const DrawerClose = (props: React.ComponentProps<typeof DrawerPrimitive.Close>) => {
    return <DrawerPrimitive.Close data-slot="drawer-close" {...props} />;
};

const DrawerOverlay = ({ className, ...props }: React.ComponentProps<typeof DrawerPrimitive.Overlay>) => {
    return <DrawerPrimitive.Overlay data-slot="drawer-overlay" className={twMerge('fixed inset-0 z-40 bg-black/60', className)} {...props} />;
};

const DrawerContent = ({ className, children, ...props }: React.ComponentProps<typeof DrawerPrimitive.Content>) => {
    return (
        <DrawerPrimitive.Portal>
            <DrawerOverlay />
            <DrawerPrimitive.Content
                data-slot="drawer-content"
                className={twMerge(
                    'fixed inset-x-0 bottom-0 z-40 mx-auto flex max-h-[88dvh] max-w-2xl flex-col rounded-t-[24px] border-t border-hairline-strong bg-surface-plan outline-none',
                    className,
                )}
                {...props}
            >
                <div aria-hidden className="mx-auto mt-2.5 h-1 w-10 shrink-0 rounded-full bg-surface-raised" />
                {children}
            </DrawerPrimitive.Content>
        </DrawerPrimitive.Portal>
    );
};

const DrawerHeader = ({ className, ...props }: React.ComponentProps<'div'>) => {
    return <div data-slot="drawer-header" className={twMerge('flex shrink-0 items-center gap-2 px-5 pt-2 pb-3', className)} {...props} />;
};

const DrawerTitle = ({ className, ...props }: React.ComponentProps<typeof DrawerPrimitive.Title>) => {
    return <DrawerPrimitive.Title data-slot="drawer-title" className={twMerge('min-w-0 flex-1 truncate text-lg font-medium', className)} {...props} />;
};

export { Drawer, DrawerClose, DrawerContent, DrawerHeader, DrawerOverlay, DrawerTitle };
