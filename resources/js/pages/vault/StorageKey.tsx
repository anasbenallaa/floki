import { useForm } from '@inertiajs/react';
import { Card } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { DeleteStorageKey } from '@/components/delete-storage-key';
import { EditForm } from '@/components/edit-form';
import { Page } from '@/components/page';
import { StorageKeyConnectionTest, type StorageKeyData, StorageKeyFields } from '@/components/storage-key-fields';
import { storageKeysView } from '@/lib/vault';

interface OpenedStorageKey {
    id: number;
    name: string;
    tag: string | null;
    endpoint: string | null;
    bucket: string | null;
    access_key_id: string;
    secret_access_key: string;
    notes: string | null;
}

export default function StorageKey({ storageKey, tags }: { storageKey: OpenedStorageKey; tags: string[] }) {
    const [deleting, setDeleting] = useState(false);
    const form = useForm<StorageKeyData>({
        name: storageKey.name,
        tag: storageKey.tag ?? '',
        endpoint: storageKey.endpoint ?? '',
        bucket: storageKey.bucket ?? '',
        access_key_id: storageKey.access_key_id,
        secret_access_key: storageKey.secret_access_key,
        notes: storageKey.notes ?? '',
    });

    return (
        <Page
            heading={storageKey.name}
            inlineSize="small"
            backTo={storageKeysView}
            secondaryActions={[{ label: 'Delete', tone: 'critical', onClick: () => setDeleting(true) }]}
        >
            <Card heading="Storage key" actions={<StorageKeyConnectionTest data={form.data} inHeader />}>
                <EditForm
                    form={form}
                    onSave={() => form.patch(`/vault/storage-keys/${storageKey.id}`, { preserveScroll: true })}
                >
                    <StorageKeyFields form={form} tags={tags} saved withoutConnectionTest />
                </EditForm>
            </Card>
            <DeleteStorageKey storageKey={storageKey} open={deleting} onClose={() => setDeleting(false)} />
        </Page>
    );
}
