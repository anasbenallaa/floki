import { useForm } from '@inertiajs/react';
import { Card } from '@xco-agency/corex-ui';
import { useState } from 'react';

import {
    CloudflareTokenConnectionTest,
    type CloudflareTokenData,
    CloudflareTokenFields,
} from '@/components/cloudflare-token-fields';
import { DeleteCloudflareToken } from '@/components/delete-cloudflare-token';
import { EditForm } from '@/components/edit-form';
import { Page } from '@/components/page';
import { cloudflareTokensView } from '@/lib/vault';

interface OpenedCloudflareToken {
    id: number;
    name: string;
    tag: string | null;
    token: string;
    account_id: string | null;
    notes: string | null;
}

interface Props {
    cloudflareToken: OpenedCloudflareToken;
    tags: string[];
}

export default function CloudflareToken({ cloudflareToken, tags }: Props) {
    const [deleting, setDeleting] = useState(false);
    const form = useForm<CloudflareTokenData>({
        name: cloudflareToken.name,
        tag: cloudflareToken.tag ?? '',
        token: cloudflareToken.token,
        account_id: cloudflareToken.account_id ?? '',
        notes: cloudflareToken.notes ?? '',
    });

    return (
        <Page
            heading={cloudflareToken.name}
            inlineSize="small"
            backTo={cloudflareTokensView}
            secondaryActions={[{ label: 'Delete', tone: 'critical', onClick: () => setDeleting(true) }]}
        >
            <Card heading="Cloudflare token" actions={<CloudflareTokenConnectionTest data={form.data} inHeader />}>
                <EditForm
                    form={form}
                    onSave={() =>
                        form.patch(`/vault/cloudflare-tokens/${cloudflareToken.id}`, { preserveScroll: true })
                    }
                >
                    <CloudflareTokenFields form={form} tags={tags} saved withoutConnectionTest />
                </EditForm>
            </Card>
            <DeleteCloudflareToken
                cloudflareToken={cloudflareToken}
                open={deleting}
                onClose={() => setDeleting(false)}
            />
        </Page>
    );
}
