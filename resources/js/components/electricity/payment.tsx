import { useForm } from '@inertiajs/react';
import { Modal } from '@xco-agency/corex-ui';

import { DateField } from '@/components/date-field';
import { Form } from '@/components/form';
import { today } from '@/lib/dates';
import { type ElectricityStatement, formatDH } from '@/lib/electricity';

interface Props {
    statement: ElectricityStatement;
    open: boolean;
    onClose: () => void;
}

export function ElectricityPayment({ statement, open, onClose }: Props) {
    const form = useForm({ paid_on: today() });

    function submit() {
        form.put(`/electricity/${statement.id}/payment`, { preserveScroll: true, onSuccess: onClose });
    }

    return (
        <Modal
            heading={`Mark ${formatDH(statement.total)} as paid`}
            open={open}
            onClose={onClose}
            primaryAction={{ content: 'Mark paid', loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <DateField
                    label="Paid on"
                    value={form.data.paid_on}
                    onChange={(date) => form.setData('paid_on', date)}
                    error={form.errors.paid_on}
                    required
                />
            </Form>
        </Modal>
    );
}
