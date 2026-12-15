import { useForm } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/confirm-dialog';
import { formatDate } from '@/lib/dates';
import { type Income, incomeCurrency } from '@/lib/income';
import { formatMoney } from '@/lib/money';

interface Props {
    income?: Income;
    onClose: () => void;
}

export function DeleteIncome({ income, onClose }: Props) {
    const form = useForm({});

    function submit() {
        if (income) form.delete(`/income/${income.id}`, { preserveScroll: true, onSuccess: onClose });
    }

    return (
        <ConfirmDialog
            title="Delete this income?"
            open={income !== undefined}
            onClose={onClose}
            danger
            confirmLabel="Delete"
            loading={form.processing}
            onConfirm={submit}
            message={
                income &&
                (income.foreign_amount !== null
                    ? `The ${formatMoney(income.foreign_amount, income.foreign_currency ?? 'EUR')} from ${income.name} on ${formatDate(income.received_on)} won't count anymore, and its invoice ${income.invoice?.number} is deleted too. This can't be undone.`
                    : income.invoice
                      ? `The ${formatMoney(income.amount, incomeCurrency)} from ${income.name} on ${formatDate(income.received_on)} won't count anymore, and its invoice ${income.invoice.number} is deleted too. This can't be undone.`
                      : `The ${formatMoney(income.amount, incomeCurrency)} from ${income.name} on ${formatDate(income.received_on)} won't count anymore. This can't be undone.`)
            }
        />
    );
}
