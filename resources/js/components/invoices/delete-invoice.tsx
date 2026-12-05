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
    const { id, number, proforma, total, customer, issued_on } = invoice;
    const form = useForm({});

    return (
        <Modal
            heading={`Delete this ${proforma ? 'proforma' : 'invoice'}?`}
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
                {proforma
                    ? `Proforma ${number} for ${customer.name} is deleted. This can't be undone.`
                    : `The ${formatMoney(total, incomeCurrency)} from ${customer.name} on ${formatDate(issued_on)} is deleted from your income too. This can't be undone.`}
            </Text>
        </Modal>
    );
}
