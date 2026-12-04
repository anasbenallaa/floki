import { BlockStack, Card, Clickable, EmptyState, Icon, SearchField } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { AddLogin } from '@/components/add-login';
import { Page } from '@/components/page';
import { WebsiteIcon } from '@/components/website-icon';

interface Login {
    id: number;
    websites: string[];
    username: string | null;
}

export default function Vault({ logins }: { logins: Login[] }) {
    const [adding, setAdding] = useState(false);
    const [search, setSearch] = useState('');
    const words = search.toLowerCase().split(/\s+/);
    const found = logins.filter(({ websites, username }) => {
        const text = [...websites, username].join(' ').toLowerCase();

        return words.every((word) => text.includes(word));
    });

    return (
        <Page heading="Vault" inlineSize="small" primaryAction={{ label: 'New login', onClick: () => setAdding(true) }}>
            {logins.length === 0 ? (
                <Card>
                    <EmptyState heading="No logins yet">
                        Save the passwords of the websites you use here, where only you can open them.
                    </EmptyState>
                </Card>
            ) : (
                <BlockStack gap="base">
                    <SearchField
                        label="Search vault"
                        labelAccessibilityVisibility="exclusive"
                        placeholder="Search vault"
                        value={search}
                        onChange={setSearch}
                    />
                    <Card padding="none">
                        {found.length === 0 ? (
                            <EmptyState heading="No logins found">Try another website or username.</EmptyState>
                        ) : (
                            <ul className="p-1.5">
                                {found.map((login) => (
                                    <li key={login.id}>
                                        <LoginRow login={login} />
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Card>
                </BlockStack>
            )}
            <AddLogin open={adding} onClose={() => setAdding(false)} />
        </Page>
    );
}

function LoginRow({ login: { id, websites, username } }: { login: Login }) {
    return (
        <Clickable href={`/vault/logins/${id}`} borderRadius="base" inlineSize="fill">
            <div className="flex items-center gap-3 p-2.5">
                <WebsiteIcon key={websites[0]} website={websites[0]} />
                <div className="min-w-0 flex-1 text-[13px] leading-5">
                    <div className="truncate font-medium text-neutral-950">{websites.join(', ')}</div>
                    <div className="truncate text-neutral-500">{username ?? 'No username'}</div>
                </div>
                <Icon source="chevron-right" color="subdued" />
            </div>
        </Clickable>
    );
}
