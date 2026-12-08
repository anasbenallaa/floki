import { useForm } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/confirm-dialog';

interface Props {
    storageKey: { id: number; name: string };
    open: boolean;
    onClose: () => void;
}

export function DeleteStorageKey({ storageKey, open, onClose }: Props) {
    const form = useForm({});

    return (
        <ConfirmDialog
            title="Delete this storage key?"
            open={open}
            onClose={onClose}
            danger
            confirmLabel="Delete"
            loading={form.processing}
            onConfirm={() => form.delete(`/vault/storage-keys/${storageKey.id}`)}
            message={`The secret of ${storageKey.name} is deleted from the vault. This can't be undone, and the key keeps working until you revoke it with your storage provider.`}
        />
    );
}
