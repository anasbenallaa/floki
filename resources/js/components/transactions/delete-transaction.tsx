import { useForm } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';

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
        <Modal
            heading="Delete transaction?"
            open={transaction !== undefined}
            onClose={onClose}
            primaryAction={{ content: 'Delete', destructive: true, loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Text>
                {transaction &&
                    `The transaction of ${formatDate(transaction.date)} is taken out of the balances and the numbers. This can't be undone.`}
            </Text>
        </Modal>
    );
}
