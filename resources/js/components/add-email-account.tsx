import { useForm } from '@inertiajs/react';
import { Modal } from '@xco-agency/corex-ui';

import {
    type EmailAccountData,
    EmailAccountFields,
    isComplete,
    newEmailAccount,
    toRequest,
} from '@/components/email-account-fields';
import { Form } from '@/components/form';

interface Props {
    open: boolean;
    onClose: () => void;
}

export function AddEmailAccount({ open, onClose }: Props) {
    const form = useForm<EmailAccountData>(newEmailAccount);
    const complete = isComplete(form.data);

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function submit() {
        if (!complete) return;

        form.transform(toRequest);
        form.post('/vault/email-accounts', { onSuccess: close });
    }

    return (
        <Modal
            heading="New email account"
            open={open}
            onClose={close}
            primaryAction={{
                content: 'Save email account',
                disabled: !complete,
                loading: form.processing,
                onAction: submit,
            }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <EmailAccountFields form={form} />
            </Form>
        </Modal>
    );
}
