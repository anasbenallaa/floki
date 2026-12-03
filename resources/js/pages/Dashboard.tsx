import { usePage } from '@inertiajs/react';
import { Card, EmptyState, Text } from '@xco-agency/corex-ui';

import { Page } from '@/components/page';

export default function Dashboard() {
    const { user } = usePage().props.auth;

    return (
        <Page heading="Home">
            <Card heading={`Welcome, ${user?.name}`}>
                <Text color="subdued">You're logged in.</Text>
            </Card>
            <Card>
                <EmptyState heading="Nothing here yet">Replace this with your own content.</EmptyState>
            </Card>
        </Page>
    );
}
