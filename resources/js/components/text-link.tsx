import { Link } from '@inertiajs/react';
import type { ComponentProps } from 'react';

import { cn } from '@/lib/utils';

export function TextLink({ className, ...props }: ComponentProps<typeof Link>) {
    return (
        <Link
            className={cn('text-foreground underline underline-offset-4 hover:text-primary/80', className)}
            {...props}
        />
    );
}
