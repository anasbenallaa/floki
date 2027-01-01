import { useForm, usePage } from '@inertiajs/react';
import { Banner, Button, Card, InlineStack, PasswordField } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { Form } from '@/components/form';
import { Page } from '@/components/page';
import { PasskeyUnlock } from '@/components/passkey-unlock';
import { cloudflareTokensView, emailAccountsView, serversView, storageKeysView } from '@/lib/vault';

interface Props {
    /** What the page opens once the vault is unlocked, like the website of a login. */
    heading: string;
    hasPasskey: boolean;
}

export default function Locked({ heading, hasPasskey }: Props) {
    const form = useForm({ password: '' });
    const [passkeyError, setPasskeyError] = useState<string>();
    const { url } = usePage();
    const view = [storageKeysView, emailAccountsView, cloudflareTokensView, serversView].find(({ href }) =>
        url.startsWith(`${href}/`),
    );
    const opens = url.startsWith('/buckets/')
        ? 'bucket'
        : view === storageKeysView
          ? 'storage key'
          : view === emailAccountsView
            ? 'email account'
            : view === cloudflareTokensView
              ? 'Cloudflare token'
              : view === serversView
                ? 'server'
                : 'login';

    function unlock() {
        setPasskeyError(undefined);
        form.post('/vault/unlock', { onError: () => form.reset() });
    }

    function showPasskeyError(message?: string) {
        form.clearErrors();
        setPasskeyError(message);
    }

    return (
        <Page heading={heading} inlineSize="small" backTo={view}>
            <Card
                heading="Unlock the vault"
                description={`${hasPasskey ? 'Use a passkey or your account password' : 'Enter your account password'} to open this ${opens}. The vault locks again after 15 minutes.`}
            >
                <Form processing={form.processing} onSubmit={unlock}>
                    {passkeyError && <Banner tone="critical">{passkeyError}</Banner>}
                    <PasswordField
                        label="Account password"
                        value={form.data.password}
                        onChange={(password) => form.setData('password', password)}
                        error={form.errors.password}
                        autoComplete="current-password"
                        required
                    />
                    <InlineStack gap="small-200">
                        <Button variant="primary" loading={form.processing} onClick={unlock}>
                            Unlock
                        </Button>
                        {hasPasskey && <PasskeyUnlock onError={showPasskeyError} />}
                    </InlineStack>
                </Form>
            </Card>
        </Page>
    );
}
