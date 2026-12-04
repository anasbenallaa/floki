import { useForm } from '@inertiajs/react';
import { Modal } from '@xco-agency/corex-ui';

import { DateField } from '@/components/date-field';
import { Form } from '@/components/form';
import { today } from '@/lib/dates';
import { incomeCurrency, type Quarter } from '@/lib/income';
import { formatMoney } from '@/lib/money';

interface Props {
    quarter: Quarter;
    year: number;
    open: boolean;
    onClose: () => void;
}

/** Keeps when the user declared a quarter, which they do on the website of the state. */
export function DeclarationDialog({ quarter, year, open, onClose }: Props) {
    const { number, revenue, declaration } = quarter;
    const form = useForm({ declared_on: declaration?.declared_on ?? today() });
    const url = `/income/declarations/${year}/${number}`;
    const options = { preserveScroll: true, onSuccess: onClose };

    function submit() {
        form.put(url, options);
    }

    return (
        <Modal
            heading={`Declaration of Q${number} ${year}`}
            open={open}
            onClose={onClose}
            primaryAction={{ content: 'Save', loading: form.processing, onAction: submit }}
            secondaryActions={[
                { content: 'Cancel', onAction: onClose },
                ...(declaration
                    ? [{ content: 'Not declared', destructive: true, onAction: () => form.delete(url, options) }]
                    : []),
            ]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <DateField
                    label="Declared on"
                    value={form.data.declared_on}
                    onChange={(date) => form.setData('declared_on', date)}
                    error={form.errors.declared_on}
                    details={`With a revenue of ${formatMoney(revenue, incomeCurrency)}.`}
                    required
                />
            </Form>
        </Modal>
    );
}
