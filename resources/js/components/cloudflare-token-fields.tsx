import { type InertiaFormProps } from '@inertiajs/react';
import { PasswordField, TextField } from '@xco-agency/corex-ui';

import { ConnectionTest } from '@/components/connection-test';
import { CopyablePasswordField } from '@/components/copyable-password-field';
import { TagField } from '@/components/tag-field';

export interface CloudflareTokenData {
    name: string;
    tag: string;
    token: string;
    account_id: string;
    notes: string;
}

export const newCloudflareToken: CloudflareTokenData = { name: '', tag: '', token: '', account_id: '', notes: '' };

interface Props {
    form: InertiaFormProps<CloudflareTokenData>;
    /** The tags of the storage keys and other tokens, to choose from. */
    tags: string[];
    /** A saved token can be copied. */
    saved?: boolean;
    /** For a page that has the test elsewhere, like in its card's header. */
    withoutConnectionTest?: boolean;
}

export function CloudflareTokenFields({ form, tags, saved = false, withoutConnectionTest = false }: Props) {
    const { name, tag, token, account_id, notes } = form.data;
    const secret = {
        label: 'API token',
        details:
            'Make it in Cloudflare, under My Profile, API Tokens, with Workers R2 Storage Write (or Read, to only look) and Account Analytics Read.',
        value: token,
        onChange: (token: string) => form.setData('token', token),
        error: form.errors.token,
        // Browsers shouldn't offer to save it as the password of this website...
        autoComplete: 'off',
        required: true,
    } as const;

    return (
        <>
            <TextField
                label="Name"
                placeholder="Nexudev Cloudflare"
                value={name}
                onChange={(name) => form.setData('name', name)}
                error={form.errors.name}
                autoComplete="off"
                required
            />
            <TagField
                tags={tags}
                value={tag}
                onChange={(tag) => form.setData('tag', tag)}
                error={form.errors.tag}
                helpText="Buckets with the same tag are grouped together in Buckets. Without one, they go under the name of their Cloudflare account."
            />
            {saved ? <CopyablePasswordField {...secret} copyName="API token" /> : <PasswordField {...secret} />}
            <TextField
                label="Account ID (optional)"
                details="Leave it empty to list the buckets of every account the token opens. Fill it in for a token that can't list its accounts: it's the 32 letters and digits after dash.cloudflare.com/ in the address of your dashboard."
                value={account_id}
                onChange={(id) => form.setData('account_id', id)}
                error={form.errors.account_id}
                autoComplete="off"
            />
            {!withoutConnectionTest && <CloudflareTokenConnectionTest data={form.data} />}
            <TextField
                label="Notes (optional)"
                details="Anything that helps you use this token, like the accounts it opens or when it expires."
                multiline={3}
                value={notes}
                onChange={(notes) => form.setData('notes', notes)}
                error={form.errors.notes}
            />
        </>
    );
}

/** Tries the token as it's written, before it's saved. */
export function CloudflareTokenConnectionTest({ data, inHeader }: { data: CloudflareTokenData; inHeader?: boolean }) {
    return (
        <ConnectionTest
            url="/vault/cloudflare-tokens/connection"
            credentials={{ token: data.token, account_id: data.account_id }}
            inHeader={inHeader}
        />
    );
}
