import { useForm } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';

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
        <Modal
            heading="Delete this income?"
            open={income !== undefined}
            onClose={onClose}
            primaryAction={{ content: 'Delete', destructive: true, loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Text>
                {income &&
                    (income.invoice
                        ? `The ${formatMoney(income.amount, incomeCurrency)} from ${income.name} on ${formatDate(income.received_on)} won't count anymore, and its invoice ${income.invoice.number} is deleted too. This can't be undone.`
                        : `The ${formatMoney(income.amount, incomeCurrency)} from ${income.name} on ${formatDate(income.received_on)} won't count anymore. This can't be undone.`)}
            </Text>
        </Modal>
    );
}
