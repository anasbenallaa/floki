import { useForm } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/confirm-dialog';
import { formatDate } from '@/lib/dates';
import { currencyOfInvoice } from '@/lib/income';
import type { IssuedInvoice } from '@/lib/invoices/issued';
import { formatMoney } from '@/lib/money';

interface Props {
    invoice: IssuedInvoice;
    open: boolean;
    onClose: () => void;
}

export function DeleteInvoice({ invoice, open, onClose }: Props) {
    const { id, number, proforma, total, customer, issued_on } = invoice;
    const form = useForm({});

    return (
        <ConfirmDialog
            title={`Delete this ${proforma ? 'proforma' : 'invoice'}?`}
            open={open}
            onClose={onClose}
            danger
            confirmLabel="Delete"
            loading={form.processing}
            onConfirm={() => form.delete(`/invoices/${id}`)}
            message={
                proforma
                    ? `Proforma ${number} for ${customer.name} is deleted. This can't be undone.`
                    : `The ${formatMoney(total, currencyOfInvoice(invoice))} from ${customer.name} on ${formatDate(issued_on)} is deleted from your income too. This can't be undone.`
            }
        />
    );
}
