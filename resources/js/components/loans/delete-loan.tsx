import { useForm } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';

import { type Loan, loanLabels } from '@/lib/loans';

interface Props {
    loan: Loan;
    open: boolean;
    onClose: () => void;
}

export function DeleteLoan({ loan, open, onClose }: Props) {
    const form = useForm({});

    return (
        <Modal
            heading={`Delete this ${loanLabels[loan.type].item}?`}
            open={open}
            onClose={onClose}
            primaryAction={{
                content: 'Delete',
                destructive: true,
                loading: form.processing,
                onAction: () => form.delete(`/loans/${loan.id}`),
            }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Text>
                Its payments are deleted too, and your expenses no longer count any of it. This can't be undone.
            </Text>
        </Modal>
    );
}
