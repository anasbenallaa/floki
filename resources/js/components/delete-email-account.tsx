import { useForm } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/confirm-dialog';

interface Props {
    emailAccount: { id: number; name: string };
    open: boolean;
    onClose: () => void;
}

export function DeleteEmailAccount({ emailAccount, open, onClose }: Props) {
    const form = useForm({});

    return (
        <ConfirmDialog
            title="Delete this email account?"
            open={open}
            onClose={onClose}
            danger
            confirmLabel="Delete"
            loading={form.processing}
            onConfirm={() => form.delete(`/vault/email-accounts/${emailAccount.id}`)}
            message={`The password or API key of ${emailAccount.name} is deleted from the vault. This can't be undone, and the key keeps working until you revoke it with your email provider.`}
        />
    );
}
