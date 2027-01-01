import { Badge, BlockStack, Button, Card, Clickable, EmptyState, Icon, SearchField } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { AddServer } from '@/components/add-server';
import { Page } from '@/components/page';
import { hasWords } from '@/lib/search';

interface ListedServer {
    id: number;
    name: string;
    tag: string | null;
    host: string;
    port: number;
    username: string;
    auth_type: 'password' | 'private_key';
    host_key_fingerprint: string | null;
    last_connected_at: string | null;
}

export default function Servers({ servers }: { servers: ListedServer[] }) {
    const [adding, setAdding] = useState(false);
    const [search, setSearch] = useState('');
    const found = servers.filter(({ name, tag, host, username }) => hasWords(search, [name, tag, host, username]));
    const tags = [...new Set(servers.flatMap(({ tag }) => (tag ? [tag] : [])))].sort((a, b) => a.localeCompare(b));

    return (
        <Page
            heading="Servers"
            backTo={null}
            inlineSize="small"
            primaryAction={{ label: 'New server', phoneIcon: 'plus', onClick: () => setAdding(true) }}
        >
            {servers.length === 0 ? (
                <Card>
                    <EmptyState heading="No servers yet">
                        Save your SSH servers with encrypted, write-only credentials and open a terminal directly inside
                        Floki.
                    </EmptyState>
                </Card>
            ) : (
                <BlockStack gap="base">
                    <SearchField
                        label="Search servers"
                        labelAccessibilityVisibility="exclusive"
                        placeholder="Search servers"
                        value={search}
                        onChange={setSearch}
                    />
                    <Card padding="none">
                        {found.length === 0 ? (
                            <EmptyState heading="No servers found">Try another name, tag, host or username.</EmptyState>
                        ) : (
                            <ul className="p-1.5">
                                {found.map((server) => (
                                    <li key={server.id}>
                                        <ServerRow server={server} />
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Card>
                </BlockStack>
            )}
            <AddServer open={adding} onClose={() => setAdding(false)} tags={tags} />
        </Page>
    );
}

function ServerRow({ server }: { server: ListedServer }) {
    const { id, name, tag, host, port, username, auth_type, host_key_fingerprint } = server;
    const target = port === 22 ? `${username}@${host}` : `${username}@${host}:${port}`;

    return (
        <div className="flex items-center gap-2 rounded-lg p-1 hover:bg-neutral-50">
            <Clickable href={`/vault/servers/${id}`} borderRadius="base" inlineSize="fill">
                <div className="flex items-center gap-3 p-1.5">
                    <span className="flex size-9 shrink-0 items-center justify-center rounded-[10px] border border-neutral-200 bg-white">
                        <Icon source="code" color="subdued" />
                    </span>
                    <div className="min-w-0 flex-1 text-[13px] leading-5">
                        <div className="flex min-w-0 flex-wrap items-center gap-1.5">
                            <span className="truncate font-medium text-neutral-950">{name}</span>
                            {tag && <Badge>{tag}</Badge>}
                            <Badge tone="neutral">{auth_type === 'private_key' ? 'SSH key' : 'Password'}</Badge>
                            {host_key_fingerprint && <Badge tone="success">Pinned</Badge>}
                        </div>
                        <p className="truncate font-mono text-xs text-neutral-500">{target}</p>
                    </div>
                </div>
            </Clickable>
            <div className="shrink-0 pr-1.5">
                <Button href={`/vault/servers/${id}/terminal`} variant="secondary" icon="code">
                    Connect
                </Button>
            </div>
        </div>
    );
}
