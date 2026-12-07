import { useForm } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';

interface Props {
    emailAccount: { id: number; name: string };
    open: boolean;
    onClose: () => void;
}

export function DeleteEmailAccount({ emailAccount, open, onClose }: Props) {
    const form = useForm({});

    return (
        <Modal
            heading="Delete this email account?"
            open={open}
            onClose={onClose}
            primaryAction={{
                content: 'Delete',
                destructive: true,
                loading: form.processing,
                onAction: () => form.delete(`/vault/email-accounts/${emailAccount.id}`),
            }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Text>
                The password or API key of {emailAccount.name} is deleted from the vault. This can't be undone, and the
                key keeps working until you revoke it with your email provider.
            </Text>
        </Modal>
    );
}
