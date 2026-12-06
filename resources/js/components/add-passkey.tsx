import { router, useHttp } from '@inertiajs/react';
import { type PublicKeyCredentialCreationOptionsJSON, startRegistration } from '@simplewebauthn/browser';
import { Banner, Modal, PasswordField, Text, TextField } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { Form } from '@/components/form';
import { passkeyErrorMessage } from '@/lib/passkeys';

interface Props {
    open: boolean;
    onClose: () => void;
}

export function AddPasskey({ open, onClose }: Props) {
    const form = useHttp<{ name: string; password: string }, PublicKeyCredentialCreationOptionsJSON>({
        name: '',
        password: '',
    });
    const [options, setOptions] = useState<PublicKeyCredentialCreationOptionsJSON>();
    const [processing, setProcessing] = useState(false);
    const [error, setError] = useState<string>();

    function close() {
        onClose();
        setError(undefined);
        setOptions(undefined);
        form.setData({ name: '', password: '' });
        form.clearErrors();
    }

    async function confirm() {
        setError(undefined);
        setProcessing(true);

        try {
            const next = await form.post('/settings/passkeys/options');

            // Without options, the name or password was wrong and the form shows why...
            if (!next) {
                setProcessing(false);
                return;
            }

            // Safari (and some other browsers) cancel navigator.credentials.create() unless it
            // runs from a fresh user click. The password check above already used this one.
            setOptions(next);
            setProcessing(false);
        } catch (error) {
            setProcessing(false);
            setError(passkeyErrorMessage(error));
        }
    }

    async function create() {
        if (!options) return;

        setError(undefined);
        setProcessing(true);

        try {
            const passkey = await startRegistration({ optionsJSON: options });

            router.post(
                '/settings/passkeys',
                { passkey: JSON.stringify(passkey) },
                {
                    preserveScroll: true,
                    onSuccess: close,
                    onError: (errors) => setError(errors.passkey),
                    onFinish: () => setProcessing(false),
                },
            );
        } catch (error) {
            setProcessing(false);
            setError(passkeyErrorMessage(error));
        }
    }

    return (
        <Modal
            heading="Add a passkey"
            open={open}
            onClose={close}
            primaryAction={
                options
                    ? { content: 'Create passkey', loading: processing, onAction: create }
                    : { content: 'Continue', loading: processing, onAction: confirm }
            }
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={processing} onSubmit={options ? create : confirm}>
                {error && <Banner tone="critical">{error}</Banner>}
                {options ? (
                    <Text>
                        Next, your device or password manager will ask you to create the passkey. This has to start from
                        a click, so press Create passkey to continue.
                    </Text>
                ) : (
                    <>
                        <TextField
                            label="Name"
                            details="Something to recognize it by, such as the device it's on."
                            value={form.data.name}
                            onChange={(name) => form.setData('name', name)}
                            error={form.errors.name}
                            autoComplete="off"
                            required
                        />
                        <PasswordField
                            label="Password"
                            details="Enter your password to confirm it's you."
                            value={form.data.password}
                            onChange={(password) => form.setData('password', password)}
                            error={form.errors.password}
                            autoComplete="current-password"
                            required
                        />
                    </>
                )}
            </Form>
        </Modal>
    );
}
