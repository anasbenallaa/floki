import { useForm } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';

interface Props {
    client: { id: number; name: string };
    open: boolean;
    onClose: () => void;
}

export function DeleteClient({ client, open, onClose }: Props) {
    const form = useForm({});

    return (
        <Modal
            heading="Delete this client?"
            open={open}
            onClose={onClose}
            primaryAction={{
                content: 'Delete',
                destructive: true,
                loading: form.processing,
                onAction: () => form.delete(`/clients/${client.id}`),
            }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Text>The details of {client.name} are deleted. This can't be undone.</Text>
        </Modal>
    );
}
