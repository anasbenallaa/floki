import { useForm } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/confirm-dialog';

interface Props {
    login: { id: number; websites: string[] };
    open: boolean;
    onClose: () => void;
}

export function DeleteLogin({ login, open, onClose }: Props) {
    const form = useForm({});

    return (
        <ConfirmDialog
            title="Delete this login?"
            open={open}
            onClose={onClose}
            danger
            confirmLabel="Delete"
            loading={form.processing}
            onConfirm={() => form.delete(`/vault/logins/${login.id}`)}
            message={`The password for ${login.websites.join(', ')} is deleted from the vault. This can't be undone.`}
        />
    );
}
