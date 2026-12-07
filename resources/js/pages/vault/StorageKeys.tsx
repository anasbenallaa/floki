import { Badge, BlockStack, Card, Clickable, EmptyState, Icon, SearchField } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { AddStorageKey } from '@/components/add-storage-key';
import { Page } from '@/components/page';
import { hasWords } from '@/lib/search';

interface StorageKey {
    id: number;
    name: string;
    tag: string | null;
    endpoint: string | null;
    bucket: string | null;
}

export default function StorageKeys({ storageKeys }: { storageKeys: StorageKey[] }) {
    const [adding, setAdding] = useState(false);
    const [search, setSearch] = useState('');
    const found = storageKeys.filter(({ name, tag, endpoint, bucket }) =>
        hasWords(search, [name, tag, endpoint, bucket]),
    );
    const tags = [...new Set(storageKeys.flatMap(({ tag }) => (tag ? [tag] : [])))].sort((a, b) => a.localeCompare(b));

    return (
        <Page
            heading="Storage keys"
            backTo={null}
            inlineSize="small"
            primaryAction={{ label: 'New storage key', phoneIcon: 'plus', onClick: () => setAdding(true) }}
        >
            {storageKeys.length === 0 ? (
                <Card>
                    <EmptyState heading="No storage keys yet">
                        Save the access keys of your storage, like Cloudflare R2 or Amazon S3, where only you can open
                        them.
                    </EmptyState>
                </Card>
            ) : (
                <BlockStack gap="base">
                    <SearchField
                        label="Search storage keys"
                        labelAccessibilityVisibility="exclusive"
                        placeholder="Search storage keys"
                        value={search}
                        onChange={setSearch}
                    />
                    <Card padding="none">
                        {found.length === 0 ? (
                            <EmptyState heading="No storage keys found">Try another name, tag or bucket.</EmptyState>
                        ) : (
                            <ul className="p-1.5">
                                {found.map((key) => (
                                    <li key={key.id}>
                                        <StorageKeyRow storageKey={key} />
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Card>
                </BlockStack>
            )}
            <AddStorageKey open={adding} onClose={() => setAdding(false)} tags={tags} />
        </Page>
    );
}

function StorageKeyRow({ storageKey: { id, name, tag, endpoint, bucket } }: { storageKey: StorageKey }) {
    return (
        <Clickable href={`/vault/storage-keys/${id}`} borderRadius="base" inlineSize="fill">
            <div className="flex items-center gap-3 p-2.5">
                <span className="flex size-9 shrink-0 items-center justify-center rounded-[10px] border border-neutral-200 bg-white">
                    <Icon source="database" color="subdued" />
                </span>
                <div className="min-w-0 flex-1 text-[13px] leading-5">
                    <div className="flex min-w-0 items-center gap-2">
                        <span className="truncate font-medium text-neutral-950">{name}</span>
                        {tag && <Badge>{tag}</Badge>}
                    </div>
                    <div className="truncate text-neutral-500">{bucket ?? endpoint ?? 'No bucket'}</div>
                </div>
                <Icon source="chevron-right" color="subdued" />
            </div>
        </Clickable>
    );
}
