import { useForm } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/confirm-dialog';

interface Props {
    client: { id: number; name: string };
    open: boolean;
    onClose: () => void;
}

export function DeleteClient({ client, open, onClose }: Props) {
    const form = useForm({});

    return (
        <ConfirmDialog
            title="Delete this client?"
            open={open}
            onClose={onClose}
            danger
            confirmLabel="Delete"
            loading={form.processing}
            onConfirm={() => form.delete(`/clients/${client.id}`)}
            message={`The details of ${client.name} are deleted. This can't be undone.`}
        />
    );
}
