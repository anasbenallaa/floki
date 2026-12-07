import { type InertiaFormProps, useHttp } from '@inertiajs/react';
import { Button, Combobox, Icon, PasswordField, TextField } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { CopyButton } from '@/components/copy-button';
import { CopyablePasswordField } from '@/components/copyable-password-field';

export interface StorageKeyData {
    name: string;
    tag: string;
    endpoint: string;
    bucket: string;
    access_key_id: string;
    secret_access_key: string;
    notes: string;
}

interface Props {
    form: InertiaFormProps<StorageKeyData>;
    /** The tags that other keys have, to choose from. */
    tags: string[];
    /** A saved key can be copied. */
    saved?: boolean;
    /** Leaves out the connection test, for a page that shows it elsewhere, like in its card's header. */
    withoutConnectionTest?: boolean;
}

export function StorageKeyFields({ form, tags, saved = false, withoutConnectionTest = false }: Props) {
    const { name, tag, endpoint, bucket, access_key_id, secret_access_key, notes } = form.data;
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
            <TagField tags={tags} value={tag} onChange={(tag) => form.setData('tag', tag)} error={form.errors.tag} />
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
            {!withoutConnectionTest && <ConnectionTest data={form.data} />}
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

interface TagFieldProps {
    tags: string[];
    value: string;
    onChange: (tag: string) => void;
    error?: string;
}

/** A tag to write, or one that other keys have, to choose from as it's written. */
function TagField({ tags, value, onChange, error }: TagFieldProps) {
    const search = value.trim().toLowerCase();
    const found = tags.filter((tag) => tag !== value && tag.toLowerCase().includes(search));

    return (
        <Combobox
            items={found}
            filter={false}
            value={null}
            onValueChange={(tag: string | null) => tag && onChange(tag)}
            inputValue={value}
            onInputValueChange={onChange}
        >
            <Combobox.Input
                label="Tag (optional)"
                placeholder="Nexudev Staging"
                helpText="Buckets of keys with the same tag are grouped together in Buckets."
                value={value}
                onChange={onChange}
                error={error}
                showChevron={found.length > 0}
            />
            <Combobox.Content maxHeight={256}>
                <Combobox.List aria-label="Tags">
                    {found.map((tag) => (
                        <Combobox.Item key={tag} value={tag}>
                            {tag}
                        </Combobox.Item>
                    ))}
                </Combobox.List>
            </Combobox.Content>
        </Combobox>
    );
}

interface Connection {
    connected: boolean;
    message: string;
}

interface ConnectionTestProps {
    data: StorageKeyData;
    /** In a card's header, the result comes before the button, which stays at the end. */
    inHeader?: boolean;
}

/** Tries the keys as they're written, before they're saved. */
export function ConnectionTest({ data, inHeader = false }: ConnectionTestProps) {
    const http = useHttp<Record<string, never>, Connection>({});
    const [tested, setTested] = useState<{ keys: string; result: Connection }>();
    const { endpoint, bucket, access_key_id, secret_access_key } = data;
    const keys = JSON.stringify({ endpoint, bucket, access_key_id, secret_access_key });
    // A result is about the keys it tried, not ones written since...
    const result = tested?.keys === keys ? tested.result : undefined;

    async function test() {
        http.transform(() => JSON.parse(keys));
        try {
            setTested({ keys, result: await http.post('/vault/storage-keys/connection') });
        } catch {
            const message = Object.values(http.errors)[0] ?? "The connection couldn't be tested. Try again.";
            setTested({ keys, result: { connected: false, message } });
        }
    }

    return (
        <div className={`flex flex-wrap items-center gap-x-3 gap-y-2 ${inHeader ? 'flex-row-reverse' : ''}`}>
            <Button loading={http.processing} onClick={test}>
                Test connection
            </Button>
            {result && (
                <p
                    aria-live="polite"
                    className={`flex items-center gap-1.5 text-[13px] leading-5 ${result.connected ? 'text-green-700' : 'text-red-800'}`}
                >
                    <Icon source={result.connected ? 'check-circle' : 'alert-circle'} />
                    {result.message}
                </p>
            )}
        </div>
    );
}
