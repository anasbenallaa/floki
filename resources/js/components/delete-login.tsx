import { useForm } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';

interface Props {
    login: { id: number; websites: string[] };
    open: boolean;
    onClose: () => void;
}

export function DeleteLogin({ login, open, onClose }: Props) {
    const form = useForm({});

    return (
        <Modal
            heading="Delete this login?"
            open={open}
            onClose={onClose}
            primaryAction={{
                content: 'Delete',
                destructive: true,
                loading: form.processing,
                onAction: () => form.delete(`/vault/logins/${login.id}`),
            }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Text>The password for {login.websites.join(', ')} is deleted from the vault. This can't be undone.</Text>
        </Modal>
    );
}
