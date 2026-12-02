import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { AppLogo } from '@/components/app-logo';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

interface Props {
    title?: string;
    description?: string;
    children: ReactNode;
}

export default function AuthLayout({ title, description, children }: Props) {
    const { flash, props } = usePage();

    return (
        <main className="flex min-h-svh flex-col items-center justify-center gap-6 bg-muted p-6 dark:bg-background">
            <Link href="/" aria-label={props.name}>
                <AppLogo className="size-9" />
            </Link>
            <Card className="w-full max-w-sm">
                <CardHeader className="text-center">
                    <CardTitle className="text-base">
                        <h1>{title}</h1>
                    </CardTitle>
                    <CardDescription>{description}</CardDescription>
                </CardHeader>
                <CardContent className="grid gap-4">
                    {typeof flash.status === 'string' && (
                        <Alert role="status">
                            <AlertDescription>{flash.status}</AlertDescription>
                        </Alert>
                    )}
                    {children}
                </CardContent>
            </Card>
        </main>
    );
}
