import { useForm } from '@inertiajs/react';
import { Card } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { DeleteEmailAccount } from '@/components/delete-email-account';
import { EditForm } from '@/components/edit-form';
import {
    EmailAccountConnectionTest,
    type EmailAccountData,
    EmailAccountFields,
    type EmailProvider,
    newEmailAccount,
    type SMTPEncryption,
    toRequest,
} from '@/components/email-account-fields';
import { Page } from '@/components/page';
import { emailAccountsView } from '@/lib/vault';

interface OpenedEmailAccount {
    id: number;
    name: string;
    provider: EmailProvider;
    host: string | null;
    port: number | null;
    encryption: SMTPEncryption | null;
    username: string | null;
    password: string | null;
    api_key: string | null;
    domain: string | null;
    notes: string | null;
}

export default function EmailAccount({ emailAccount }: { emailAccount: OpenedEmailAccount }) {
    const [deleting, setDeleting] = useState(false);
    // A provider that the account doesn't use starts from what a new account would have...
    const form = useForm<EmailAccountData>({
        name: emailAccount.name,
        provider: emailAccount.provider,
        host: emailAccount.host ?? '',
        port: emailAccount.port === null ? newEmailAccount.port : String(emailAccount.port),
        encryption: emailAccount.encryption ?? newEmailAccount.encryption,
        username: emailAccount.username ?? '',
        password: emailAccount.password ?? '',
        api_key: emailAccount.api_key ?? '',
        domain: emailAccount.domain ?? '',
        notes: emailAccount.notes ?? '',
    });

    function save() {
        form.transform(toRequest);
        form.patch(`/vault/email-accounts/${emailAccount.id}`, { preserveScroll: true });
    }

    return (
        <Page
            heading={emailAccount.name}
            inlineSize="small"
            backTo={emailAccountsView}
            secondaryActions={[{ label: 'Delete', tone: 'critical', onClick: () => setDeleting(true) }]}
        >
            <Card heading="Email account" actions={<EmailAccountConnectionTest data={form.data} inHeader />}>
                <EditForm form={form} onSave={save}>
                    <EmailAccountFields form={form} saved withoutConnectionTest />
                </EditForm>
            </Card>
            <DeleteEmailAccount emailAccount={emailAccount} open={deleting} onClose={() => setDeleting(false)} />
        </Page>
    );
}
