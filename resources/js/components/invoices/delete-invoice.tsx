import { useForm } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';

import { formatDate } from '@/lib/dates';
import { incomeCurrency } from '@/lib/income';
import type { IssuedInvoice } from '@/lib/invoices/issued';
import { formatMoney } from '@/lib/money';

interface Props {
    invoice: IssuedInvoice;
    open: boolean;
    onClose: () => void;
}

export function DeleteInvoice({ invoice, open, onClose }: Props) {
    const { id, amount, customer, received_on } = invoice;
    const form = useForm({});

    return (
        <Modal
            heading="Delete this invoice?"
            open={open}
            onClose={onClose}
            primaryAction={{
                content: 'Delete',
                destructive: true,
                loading: form.processing,
                onAction: () => form.delete(`/invoices/${id}`),
            }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Text>
                The {formatMoney(amount, incomeCurrency)} from {customer.name} on {formatDate(received_on)} is deleted
                from your income too. This can't be undone.
            </Text>
        </Modal>
    );
}
