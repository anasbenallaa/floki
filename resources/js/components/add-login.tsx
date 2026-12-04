import { useForm } from '@inertiajs/react';
import { Banner, Modal } from '@xco-agency/corex-ui';

import { Form } from '@/components/form';
import { type LoginData, LoginFields } from '@/components/login-fields';

interface Props {
    open: boolean;
    onClose: () => void;
}

export function AddLogin({ open, onClose }: Props) {
    const form = useForm<LoginData>({ websites: [''], username: '', password: '', notes: '' });
    const complete = form.data.password !== '' && form.data.websites.every((website) => website.trim() !== '');

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function submit() {
        if (complete) form.post('/vault/logins', { onSuccess: close });
    }

    return (
        <Modal
            heading="New login"
            open={open}
            onClose={close}
            primaryAction={{
                content: 'Save login',
                disabled: !complete,
                loading: form.processing,
                onAction: submit,
            }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <LoginFields form={form} />
                <Banner tone="info">
                    The password and notes are saved encrypted. To see them again, you'll confirm it's you.
                </Banner>
            </Form>
        </Modal>
    );
}
