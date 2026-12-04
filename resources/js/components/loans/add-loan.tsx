import { useForm } from '@inertiajs/react';
import { Modal } from '@xco-agency/corex-ui';

import { Form } from '@/components/form';
import { type LoanData, loanData, LoanFields, withCents } from '@/components/loans/loan-fields';
import { loanLabels, type LoanType } from '@/lib/loans';
import { useDialogFocus } from '@/lib/use-dialog-focus';

interface Props {
    type: LoanType;
    open: boolean;
    onClose: () => void;
}

export function AddLoan({ type, open, onClose }: Props) {
    const nameField = useDialogFocus(open);
    const form = useForm<LoanData>(loanData(type));

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function submit() {
        form.transform(withCents);
        form.post('/loans', { preserveScroll: true, onSuccess: close });
    }

    return (
        <Modal
            heading={`Add ${loanLabels[type].item}`}
            open={open}
            onClose={close}
            primaryAction={{ content: 'Add', loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <LoanFields form={form} nameField={nameField} />
            </Form>
        </Modal>
    );
}
