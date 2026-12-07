import { Button, Card, EmptyState } from '@xco-agency/corex-ui';

import { Page } from '@/components/page';
import type { KeyBuckets } from '@/lib/buckets';
import { storageKeysView } from '@/lib/vault';

/** Shown only when no storage key opens a bucket, as the first bucket opens otherwise. */
export default function Buckets({ buckets }: { buckets: KeyBuckets[] }) {
    const action = <Button href={storageKeysView.href}>Open the storage keys</Button>;

    return (
        <Page heading="Buckets" inlineSize="small">
            <Card>
                {buckets.length === 0 ? (
                    <EmptyState heading="No buckets yet" action={action}>
                        Buckets open with the storage keys in the vault, like the keys of Cloudflare R2 or Amazon S3.
                    </EmptyState>
                ) : (
                    <EmptyState heading="No bucket opens" action={action}>
                        <ul className="flex flex-col gap-1">
                            {buckets.map((group) => (
                                <li key={group.key}>
                                    <span className="font-medium text-neutral-950">{group.name}</span>:{' '}
                                    {group.problem || 'This key opens no buckets yet.'}
                                </li>
                            ))}
                        </ul>
                    </EmptyState>
                )}
            </Card>
        </Page>
    );
}
