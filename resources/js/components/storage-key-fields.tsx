import type { InertiaFormProps } from '@inertiajs/react';
import { PasswordField, TextField } from '@xco-agency/corex-ui';

import { CopyButton } from '@/components/copy-button';
import { CopyablePasswordField } from '@/components/copyable-password-field';

export interface StorageKeyData {
    name: string;
    endpoint: string;
    bucket: string;
    access_key_id: string;
    secret_access_key: string;
    notes: string;
}

interface Props {
    form: InertiaFormProps<StorageKeyData>;
    /** A saved key can be copied. */
    saved?: boolean;
}

export function StorageKeyFields({ form, saved = false }: Props) {
    const { name, endpoint, bucket, access_key_id, secret_access_key, notes } = form.data;
    const secret = {
        label: 'Secret access key',
        value: secret_access_key,
        onChange: (secret: string) => form.setData('secret_access_key', secret),
        error: form.errors.secret_access_key,
        // Browsers shouldn't offer to save it as the password of this website...
        autoComplete: 'off',
        required: true,
    } as const;

    return (
        <>
            <TextField
                label="Name"
                placeholder="Cloudflare R2"
                value={name}
                onChange={(name) => form.setData('name', name)}
                error={form.errors.name}
                autoComplete="off"
                required
            />
            <TextField
                label="Endpoint (optional)"
                placeholder="https://<account-id>.r2.cloudflarestorage.com"
                value={endpoint}
                onChange={(endpoint) => form.setData('endpoint', endpoint)}
                error={form.errors.endpoint}
                autoComplete="off"
            >
                {saved && <CopyButton slot="accessory" name="endpoint" value={endpoint} />}
            </TextField>
            <TextField
                label="Bucket (optional)"
                value={bucket}
                onChange={(bucket) => form.setData('bucket', bucket)}
                error={form.errors.bucket}
                autoComplete="off"
            >
                {saved && <CopyButton slot="accessory" name="bucket" value={bucket} />}
            </TextField>
            <TextField
                label="Access key ID"
                value={access_key_id}
                onChange={(id) => form.setData('access_key_id', id)}
                error={form.errors.access_key_id}
                autoComplete="off"
                required
            >
                {saved && <CopyButton slot="accessory" name="access key ID" value={access_key_id} />}
            </TextField>
            {saved ? <CopyablePasswordField {...secret} copyName="secret access key" /> : <PasswordField {...secret} />}
            <TextField
                label="Notes (optional)"
                details="Anything that helps you use this key, like its region or what it may do."
                multiline={3}
                value={notes}
                onChange={(notes) => form.setData('notes', notes)}
                error={form.errors.notes}
            />
        </>
    );
}
