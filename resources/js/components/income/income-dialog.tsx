import { useForm } from '@inertiajs/react';
import { Modal } from '@xco-agency/corex-ui';

import { Form } from '@/components/form';
import { IncomeFields } from '@/components/income/income-fields';
import type { Income, IncomeClient } from '@/lib/income';
import { type IncomeData, incomeData, incomeInput, newIncomeData } from '@/lib/income-form';
import { useDialogFocus } from '@/lib/use-dialog-focus';

interface Props {
    /** The income to change, or the day of a new one. */
    of: Income | string;
    clients: IncomeClient[];
    open: boolean;
    onClose: () => void;
    onDelete: (income: Income) => void;
}

export function IncomeDialog({ of, clients, open, onClose, onDelete }: Props) {
    const income = typeof of === 'string' ? undefined : of;
    const firstField = useDialogFocus(open);
    const form = useForm<IncomeData>(typeof of === 'string' ? newIncomeData(of) : incomeData(of));

    function submit() {
        form.transform(incomeInput);
        form.submit(income ? 'patch' : 'post', income ? `/income/${income.id}` : '/income', {
            preserveScroll: true,
            onSuccess: onClose,
        });
    }

    return (
        <Modal
            heading={income ? 'Edit income' : 'Add income'}
            open={open}
            onClose={onClose}
            primaryAction={{ content: income ? 'Save' : 'Add', loading: form.processing, onAction: submit }}
            secondaryActions={[
                { content: 'Cancel', onAction: onClose },
                ...(income ? [{ content: 'Delete', destructive: true, onAction: () => onDelete(income) }] : []),
            ]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <IncomeFields
                    // The list of clients opens with the focus, which would be in the way of other changes...
                    clientRef={income ? undefined : firstField}
                    amountRef={income ? firstField : undefined}
                    clients={clients}
                    data={form.data}
                    onChange={(changes) => form.setData((data) => ({ ...data, ...changes }))}
                    errors={form.errors}
                />
            </Form>
        </Modal>
    );
}
