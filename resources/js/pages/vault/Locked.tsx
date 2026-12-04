import { useForm } from '@inertiajs/react';
import { Banner, Button, Card, InlineStack, PasswordField } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { Form } from '@/components/form';
import { Page } from '@/components/page';
import { PasskeyUnlock } from '@/components/passkey-unlock';

interface Props {
    website: string;
    hasPasskey: boolean;
}

export default function Locked({ website, hasPasskey }: Props) {
    const form = useForm({ password: '' });
    const [passkeyError, setPasskeyError] = useState<string>();

    function unlock() {
        setPasskeyError(undefined);
        form.post('/vault/unlock', { onError: () => form.reset() });
    }

    function showPasskeyError(message?: string) {
        form.clearErrors();
        setPasskeyError(message);
    }

    return (
        <Page heading={website} inlineSize="small">
            <Card
                heading="Unlock the vault"
                description={`${hasPasskey ? 'Use a passkey or your account password' : 'Enter your account password'} to open this login. The vault locks again after 15 minutes.`}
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
