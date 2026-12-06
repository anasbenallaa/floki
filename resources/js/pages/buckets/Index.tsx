import { BlockStack, Button, Card, Clickable, EmptyState, Icon, Skeleton, Text } from '@xco-agency/corex-ui';

import { Page } from '@/components/page';
import { bucketURL, type KeyBuckets } from '@/lib/buckets';
import { storageKeysView } from '@/lib/vault';

/** The buckets of every storage key, which phones show here as they have no room for the sidebar. */
export default function Buckets({ buckets }: { buckets?: KeyBuckets[] }) {
    return (
        <Page heading="Buckets" inlineSize="small">
            {!buckets ? (
                <Loading />
            ) : buckets.length === 0 ? (
                <Card>
                    <EmptyState
                        heading="No buckets yet"
                        action={<Button href={storageKeysView.href}>Add a storage key</Button>}
                    >
                        Buckets open with the storage keys in the vault, like the keys of Cloudflare R2 or Amazon S3.
                    </EmptyState>
                </Card>
            ) : (
                <BlockStack gap="base">
                    {buckets.map((group) => (
                        <Card key={group.key} heading={group.name} padding="none">
                            {group.problem ? (
                                <div className="px-4 pb-4">
                                    <Text color="subdued">Its buckets couldn't be listed: {group.problem}</Text>
                                </div>
                            ) : group.buckets.length === 0 ? (
                                <div className="px-4 pb-4">
                                    <Text color="subdued">This key opens no buckets.</Text>
                                </div>
                            ) : (
                                <ul className="p-1.5">
                                    {group.buckets.map((bucket) => (
                                        <li key={bucket}>
                                            <BucketRow href={bucketURL(group.key, bucket)} name={bucket} />
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </Card>
                    ))}
                </BlockStack>
            )}
        </Page>
    );
}

function BucketRow({ href, name }: { href: string; name: string }) {
    return (
        <Clickable href={href} borderRadius="base" inlineSize="fill">
            <div className="flex items-center gap-3 p-2.5 text-[13px] leading-5">
                <span className="flex size-9 shrink-0 items-center justify-center rounded-[10px] border border-neutral-200 bg-white">
                    <Icon source="database" color="subdued" />
                </span>
                <span className="min-w-0 flex-1 truncate font-medium text-neutral-950">{name}</span>
                <Icon source="chevron-right" color="subdued" />
            </div>
        </Clickable>
    );
}

function Loading() {
    return (
        <Card>
            <BlockStack gap="base">
                {[1, 2, 3].map((row) => (
                    <Skeleton key={row} blockSize={20} />
                ))}
            </BlockStack>
        </Card>
    );
}
