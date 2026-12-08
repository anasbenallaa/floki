import { useForm } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/confirm-dialog';
import { formatDate } from '@/lib/dates';
import type { Transaction } from '@/lib/transactions';

interface Props {
    transaction?: Transaction;
    onClose: () => void;
}

export function DeleteTransaction({ transaction, onClose }: Props) {
    const form = useForm({});

    function submit() {
        if (transaction) {
            form.delete(`/income/llc/transactions/${transaction.id}`, { preserveScroll: true, onSuccess: onClose });
        }
    }

    return (
        <ConfirmDialog
            title="Delete transaction?"
            open={transaction !== undefined}
            onClose={onClose}
            danger
            confirmLabel="Delete"
            loading={form.processing}
            onConfirm={submit}
            message={
                transaction &&
                `The transaction of ${formatDate(transaction.date)} is taken out of the balances and the numbers. This can't be undone.`
            }
        />
    );
}
