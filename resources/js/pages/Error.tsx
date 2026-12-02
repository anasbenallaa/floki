import { Link } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <main className="flex min-h-svh flex-col items-center justify-center gap-6 bg-background px-6">
            <div className="flex items-center gap-4 text-muted-foreground">
                <span className="border-r pr-4 text-lg font-medium text-foreground">{error.status}</span>
                <p className="text-sm">{error.message}</p>
            </div>
            <Link href="/" className={buttonVariants({ variant: 'outline' })}>
                Go home
            </Link>
        </main>
    );
}
