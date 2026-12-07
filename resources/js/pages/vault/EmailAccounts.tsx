import { BlockStack, Card, Clickable, EmptyState, Icon, SearchField } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { AddEmailAccount } from '@/components/add-email-account';
import { type EmailProvider, emailProviders } from '@/components/email-account-fields';
import { Page } from '@/components/page';
import { hasWords } from '@/lib/search';

interface EmailAccount {
    id: number;
    name: string;
    provider: EmailProvider;
    host: string | null;
    domain: string | null;
}

const providerLabel = (provider: EmailProvider) => emailProviders.find(({ value }) => value === provider)!.label;

export default function EmailAccounts({ emailAccounts }: { emailAccounts: EmailAccount[] }) {
    const [adding, setAdding] = useState(false);
    const [search, setSearch] = useState('');
    const found = emailAccounts.filter(({ name, provider, host, domain }) =>
        hasWords(search, [name, providerLabel(provider), host, domain]),
    );

    return (
        <Page
            heading="Email"
            backTo={null}
            inlineSize="small"
            primaryAction={{ label: 'New email account', phoneIcon: 'plus', onClick: () => setAdding(true) }}
        >
            {emailAccounts.length === 0 ? (
                <Card>
                    <EmptyState heading="No email accounts yet">
                        Save how your apps send email, like an SMTP server or an API key of Resend or Brevo, where only
                        you can open it.
                    </EmptyState>
                </Card>
            ) : (
                <BlockStack gap="base">
                    <SearchField
                        label="Search email accounts"
                        labelAccessibilityVisibility="exclusive"
                        placeholder="Search email accounts"
                        value={search}
                        onChange={setSearch}
                    />
                    <Card padding="none">
                        {found.length === 0 ? (
                            <EmptyState heading="No email accounts found">
                                Try another name, provider or host.
                            </EmptyState>
                        ) : (
                            <ul className="p-1.5">
                                {found.map((account) => (
                                    <li key={account.id}>
                                        <EmailAccountRow emailAccount={account} />
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Card>
                </BlockStack>
            )}
            <AddEmailAccount open={adding} onClose={() => setAdding(false)} />
        </Page>
    );
}

function EmailAccountRow({ emailAccount: { id, name, provider, host, domain } }: { emailAccount: EmailAccount }) {
    const where = host ?? domain;

    return (
        <Clickable href={`/vault/email-accounts/${id}`} borderRadius="base" inlineSize="fill">
            <div className="flex items-center gap-3 p-2.5">
                <span className="flex size-9 shrink-0 items-center justify-center rounded-[10px] border border-neutral-200 bg-white">
                    <Icon source="email" color="subdued" />
                </span>
                <div className="min-w-0 flex-1 text-[13px] leading-5">
                    <div className="truncate font-medium text-neutral-950">{name}</div>
                    <div className="truncate text-neutral-500">
                        {providerLabel(provider)}
                        {where && ` · ${where}`}
                    </div>
                </div>
                <Icon source="chevron-right" color="subdued" />
            </div>
        </Clickable>
    );
}
