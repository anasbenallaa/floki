import { Badge, BlockStack, Button, Card, Clickable, EmptyState, Icon, SearchField } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { AddCloudflareToken } from '@/components/add-cloudflare-token';
import { Page } from '@/components/page';
import { hasWords } from '@/lib/search';

interface CloudflareToken {
    id: number;
    name: string;
    tag: string | null;
}

interface Props {
    cloudflareTokens: CloudflareToken[];
    /** The tags of the storage keys and the tokens, to choose from. */
    tags: string[];
}

export default function CloudflareTokens({ cloudflareTokens, tags }: Props) {
    const [adding, setAdding] = useState(false);
    const [search, setSearch] = useState('');
    const found = cloudflareTokens.filter(({ name, tag }) => hasWords(search, [name, tag]));

    return (
        <Page
            heading="Cloudflare"
            backTo={null}
            inlineSize="small"
            primaryAction={{ label: 'New Cloudflare token', phoneIcon: 'plus', onClick: () => setAdding(true) }}
        >
            {cloudflareTokens.length === 0 ? (
                <Card>
                    <EmptyState
                        heading="No Cloudflare tokens yet"
                        action={<Button onClick={() => setAdding(true)}>Add a Cloudflare token</Button>}
                    >
                        One API token of Cloudflare opens every R2 bucket of its accounts in Buckets, with their
                        metrics, without a storage key for each.
                    </EmptyState>
                </Card>
            ) : (
                <BlockStack gap="base">
                    <SearchField
                        label="Search Cloudflare tokens"
                        labelAccessibilityVisibility="exclusive"
                        placeholder="Search Cloudflare tokens"
                        value={search}
                        onChange={setSearch}
                    />
                    <Card padding="none">
                        {found.length === 0 ? (
                            <EmptyState heading="No Cloudflare tokens found">Try another name or tag.</EmptyState>
                        ) : (
                            <ul className="p-1.5">
                                {found.map((token) => (
                                    <li key={token.id}>
                                        <TokenRow token={token} />
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Card>
                </BlockStack>
            )}
            <AddCloudflareToken open={adding} onClose={() => setAdding(false)} tags={tags} />
        </Page>
    );
}

function TokenRow({ token: { id, name, tag } }: { token: CloudflareToken }) {
    return (
        <Clickable href={`/vault/cloudflare-tokens/${id}`} borderRadius="base" inlineSize="fill">
            <div className="flex items-center gap-3 p-2.5">
                <span className="flex size-9 shrink-0 items-center justify-center rounded-[10px] border border-neutral-200 bg-white">
                    <Icon source="globe" color="subdued" />
                </span>
                <div className="min-w-0 flex-1 text-[13px] leading-5">
                    <div className="flex min-w-0 items-center gap-2">
                        <span className="truncate font-medium text-neutral-950">{name}</span>
                        {tag && <Badge>{tag}</Badge>}
                    </div>
                    <div className="truncate text-neutral-500">R2 buckets and metrics</div>
                </div>
                <Icon source="chevron-right" color="subdued" />
            </div>
        </Clickable>
    );
}
