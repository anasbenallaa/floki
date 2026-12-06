import { useForm } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';

interface Props {
    storageKey: { id: number; name: string };
    open: boolean;
    onClose: () => void;
}

export function DeleteStorageKey({ storageKey, open, onClose }: Props) {
    const form = useForm({});

    return (
        <Modal
            heading="Delete this storage key?"
            open={open}
            onClose={onClose}
            primaryAction={{
                content: 'Delete',
                destructive: true,
                loading: form.processing,
                onAction: () => form.delete(`/vault/storage-keys/${storageKey.id}`),
            }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Text>
                The secret of {storageKey.name} is deleted from the vault. This can't be undone, and the key keeps
                working until you revoke it with your storage provider.
            </Text>
        </Modal>
    );
}
