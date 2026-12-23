'use client';

// Owns: what every chat panel shares: the drawer, its title and close button, calling onClose after the motion.
// Does not own: what is inside, when it is shown (the caller).

import { useState, type ReactNode } from 'react';
import { X } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Drawer, DrawerClose, DrawerContent, DrawerHeader, DrawerTitle } from '@/components/ui/drawer';

interface ChatDrawerProps {
    title: string;
    onClose: () => void;
    dragByHeader?: boolean;
    children: ReactNode;
}

const ChatDrawer = ({ title, onClose, dragByHeader = false, children }: ChatDrawerProps) => {
    const [open, setOpen] = useState(true);

    return (
        <Drawer open={open} onOpenChange={setOpen} onAnimationEnd={(isOpen) => !isOpen && onClose()} autoFocus noBodyStyles repositionInputs={false}>
            <DrawerContent aria-describedby={undefined}>
                <DrawerHeader>
                    <DrawerTitle>{title}</DrawerTitle>
                    <DrawerClose asChild>
                        <Button variant="ghost" size="icon-sm" aria-label="Close">
                            <X />
                        </Button>
                    </DrawerClose>
                </DrawerHeader>
                {dragByHeader ? (
                    <div data-vaul-no-drag className="flex min-h-0 flex-1 flex-col">
                        {children}
                    </div>
                ) : (
                    <div className="flex flex-col gap-4 px-5 pb-[max(1.25rem,env(safe-area-inset-bottom))]">{children}</div>
                )}
            </DrawerContent>
        </Drawer>
    );
};

export { ChatDrawer };
