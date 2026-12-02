import { usePage } from '@inertiajs/react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';

export default function Dashboard() {
    const { user } = usePage().props.auth;

    return (
        <>
            <Card>
                <CardHeader>
                    <CardTitle>Welcome, {user?.name}</CardTitle>
                    <CardDescription>
                        You're logged in. Replace these placeholders with your own content.
                    </CardDescription>
                </CardHeader>
            </Card>
            <div className="grid gap-4 md:grid-cols-3">
                {['first', 'second', 'third'].map((key) => (
                    <Card key={key}>
                        <CardContent>
                            <Skeleton className="aspect-video animate-none" />
                        </CardContent>
                    </Card>
                ))}
            </div>
            <Card className="flex-1">
                <CardContent className="flex-1">
                    <Skeleton className="h-full min-h-64 animate-none" />
                </CardContent>
            </Card>
        </>
    );
}

Dashboard.layout = { breadcrumbs: [{ title: 'Dashboard', href: '/dashboard' }] };
