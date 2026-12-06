import { usePage } from '@inertiajs/react';
import { Banner, BlockStack, Card, Clickable } from '@xco-agency/corex-ui';
import type { ReactNode } from 'react';

import { AppLogo } from '@/components/app-logo';
import { Terrain } from '@/components/terrain';

interface Props {
    title?: string;
    description?: string;
    children: ReactNode;
}

export default function AuthLayout({ title, description, children }: Props) {
    const { flash, props } = usePage();

    return (
        <div className="isolate min-h-svh bg-white">
            <Terrain />
            <main className="relative mx-auto flex min-h-svh max-w-md flex-col justify-center gap-6 p-4">
                <div className="flex justify-center">
                    <Clickable href="/" accessibilityLabel={props.name} borderRadius="base" padding="small-300">
                        <AppLogo width={36} />
                    </Clickable>
                </div>
                <Card heading={title} description={description}>
                    <BlockStack gap="base">
                        {typeof flash.status === 'string' && <Banner tone="info">{flash.status}</Banner>}
                        {children}
                    </BlockStack>
                </Card>
            </main>
        </div>
    );
}
