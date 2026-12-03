import { useForm } from '@inertiajs/react';
import { Button, Card, InlineStack, Modal, PasswordField } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { Form } from '@/components/form';

export function DeleteAccount() {
    const [open, setOpen] = useState(false);
    const form = useForm({ password: '' });

    function close() {
        setOpen(false);
        form.resetAndClearErrors();
    }

    function submit() {
        form.delete('/settings/profile', { preserveScroll: true, onError: () => form.reset() });
    }

    return (
        <Card heading="Delete account" description="Permanently delete your account and all of its data.">
            <InlineStack>
                <Button tone="critical" onClick={() => setOpen(true)}>
                    Delete account
                </Button>
            </InlineStack>
            <Modal
                heading="Delete your account?"
                open={open}
                onClose={close}
                primaryAction={{
                    content: 'Delete account',
                    destructive: true,
                    loading: form.processing,
                    onAction: submit,
                }}
                secondaryActions={[{ content: 'Cancel', onAction: close }]}
            >
                <Form processing={form.processing} onSubmit={submit}>
                    <PasswordField
                        label="Password"
                        details="This can't be undone. Enter your password to confirm."
                        value={form.data.password}
                        onChange={(password) => form.setData('password', password)}
                        error={form.errors.password}
                        autoComplete="current-password"
                        required
                    />
                </Form>
            </Modal>
        </Card>
    );
}
