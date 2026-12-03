import { router, useHttp } from '@inertiajs/react';
import { type PublicKeyCredentialCreationOptionsJSON, startRegistration } from '@simplewebauthn/browser';
import { Banner, Modal, PasswordField, TextField } from '@xco-agency/corex-ui';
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
    const [processing, setProcessing] = useState(false);
    const [error, setError] = useState<string>();

    function close() {
        onClose();
        setError(undefined);
        form.setData({ name: '', password: '' });
        form.clearErrors();
    }

    async function submit() {
        setError(undefined);
        setProcessing(true);

        try {
            const options = await form.post('/settings/passkeys/options');

            // Without options, the name or password was wrong and the form shows why...
            if (!options) {
                setProcessing(false);
                return;
            }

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
            primaryAction={{ content: 'Continue', loading: processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={processing} onSubmit={submit}>
                {error && <Banner tone="critical">{error}</Banner>}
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
            </Form>
        </Modal>
    );
}
