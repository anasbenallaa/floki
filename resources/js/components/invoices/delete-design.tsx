import { useForm } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/confirm-dialog';

interface Props {
    design: { id: number; name: string };
    open: boolean;
    onClose: () => void;
}

export function DeleteDesign({ design, open, onClose }: Props) {
    const form = useForm({});

    return (
        <ConfirmDialog
            title="Delete this design?"
            open={open}
            onClose={onClose}
            danger
            confirmLabel="Delete"
            loading={form.processing}
            onConfirm={() => form.delete(`/settings/invoices/${design.id}`)}
            message={`${design.name} is deleted with all of its blocks. This can't be undone.`}
        />
    );
}
