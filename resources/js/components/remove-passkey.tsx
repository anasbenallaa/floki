import { useForm } from '@inertiajs/react';
import { PasswordField, Text } from '@xco-agency/corex-ui';

import { ConfirmDialog } from '@/components/confirm-dialog';
import { Form } from '@/components/form';

interface Props {
    passkey?: { id: number; name: string };
    onClose: () => void;
}

export function RemovePasskey({ passkey, onClose }: Props) {
    const form = useForm({ password: '' });

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function submit() {
        if (!passkey) return;

        form.delete(`/settings/passkeys/${passkey.id}`, {
            preserveScroll: true,
            onSuccess: close,
            onError: () => form.reset(),
        });
    }

    return (
        <ConfirmDialog
            title={`Remove ${passkey?.name ?? 'passkey'}?`}
            open={passkey !== undefined}
            onClose={close}
            danger
            confirmLabel="Remove"
            loading={form.processing}
            onConfirm={submit}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <Text>
                    You won't be able to log in with this passkey any more. Your device may still list it until you
                    delete it there too.
                </Text>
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
        </ConfirmDialog>
    );
}
