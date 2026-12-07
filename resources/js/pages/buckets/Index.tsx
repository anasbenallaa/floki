import { Button, Card, EmptyState } from '@xco-agency/corex-ui';

import { Page } from '@/components/page';
import type { StorageBuckets } from '@/lib/buckets';
import { cloudflareTokensView, storageKeysView } from '@/lib/vault';

/** Shown only when no storage key opens a bucket, as the first bucket opens otherwise. */
export default function Buckets({ buckets }: { buckets: StorageBuckets[] }) {
    const actions = {
        action: <Button href={cloudflareTokensView.href}>Open the Cloudflare tokens</Button>,
        secondaryAction: (
            <Button href={storageKeysView.href} variant="tertiary">
                Open the storage keys
            </Button>
        ),
    };

    return (
        <Page heading="Buckets" inlineSize="small">
            <Card>
                {buckets.length === 0 ? (
                    <EmptyState heading="No buckets yet" {...actions}>
                        Buckets open with a Cloudflare token in the vault, which finds every R2 bucket of its accounts,
                        or with a storage key, like one of Amazon S3.
                    </EmptyState>
                ) : (
                    <EmptyState heading="No bucket opens" {...actions}>
                        <ul className="flex flex-col gap-1">
                            {buckets.map((group) => (
                                <li key={group.ref || group.name}>
                                    <span className="font-medium text-neutral-950">{group.name}</span>:{' '}
                                    {group.problem || 'This opens no buckets yet.'}
                                </li>
                            ))}
                        </ul>
                    </EmptyState>
                )}
            </Card>
        </Page>
    );
}
