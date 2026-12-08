import { useForm } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/confirm-dialog';
import { type ElectricityStatement, monthLabel } from '@/lib/electricity';

interface Props {
    statement: ElectricityStatement;
    open: boolean;
    onClose: () => void;
}

export function DeleteElectricityStatement({ statement, open, onClose }: Props) {
    const form = useForm<{ status?: string }>({});

    return (
        <ConfirmDialog
            title={`Delete the receipt of ${monthLabel(statement)}?`}
            open={open}
            onClose={onClose}
            danger
            confirmLabel="Delete"
            loading={form.processing}
            onConfirm={() => form.delete(`/electricity/${statement.id}`, { preserveScroll: true })}
            message="The reading and its receipt are deleted. This can't be undone."
        >
            {form.errors.status && <p className="mt-2 text-red-700">{form.errors.status}</p>}
        </ConfirmDialog>
    );
}
