import { useForm } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/confirm-dialog';

interface Props {
    server: { id: number; name: string };
    open: boolean;
    onClose: () => void;
}

export function DeleteServer({ server, open, onClose }: Props) {
    const form = useForm({});

    return (
        <ConfirmDialog
            title="Delete this server?"
            open={open}
            onClose={onClose}
            danger
            confirmLabel="Delete"
            loading={form.processing}
            onConfirm={() => form.delete(`/vault/servers/${server.id}`)}
            message={`The SSH credentials and session history of ${server.name} will be permanently deleted from the vault.`}
        />
    );
}
