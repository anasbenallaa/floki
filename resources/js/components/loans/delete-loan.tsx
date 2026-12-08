import { useForm } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/confirm-dialog';
import { type Loan, loanLabels } from '@/lib/loans';

interface Props {
    loan: Loan;
    open: boolean;
    onClose: () => void;
}

export function DeleteLoan({ loan, open, onClose }: Props) {
    const form = useForm({});

    return (
        <ConfirmDialog
            title={`Delete this ${loanLabels[loan.type].item}?`}
            open={open}
            onClose={onClose}
            danger
            confirmLabel="Delete"
            loading={form.processing}
            onConfirm={() => form.delete(`/loans/${loan.id}`)}
            message="Its payments are deleted too, and your expenses no longer count any of it. This can't be undone."
        />
    );
}
