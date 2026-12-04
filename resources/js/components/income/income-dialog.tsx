import { useForm } from '@inertiajs/react';
import { FormLayout, Icon, Modal, TextField } from '@xco-agency/corex-ui';
import { useMemo } from 'react';

import { AmountField } from '@/components/amount-field';
import { ComboboxField, type Option } from '@/components/combobox-field';
import { DateField } from '@/components/date-field';
import { Form } from '@/components/form';
import { type Income, type IncomeClient, incomeCurrency } from '@/lib/income';
import { parseAmount } from '@/lib/money';
import { findIn } from '@/lib/search';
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
    const [income, day] = typeof of === 'string' ? [undefined, of] : [of, of.received_on];
    const firstField = useDialogFocus(open);
    const form = useForm({
        client: income ? (income.client_id ? String(income.client_id) : named(income.name)) : '',
        amount: income ? String(income.amount / 100) : '',
        received_on: day,
        note: income?.note ?? '',
    });
    const { client } = form.data;
    const errors: Partial<Record<string, string>> = form.errors;
    const find = useMemo(() => findClients(clients, nameIn(client)), [clients, client]);

    function submit() {
        form.transform(({ client, amount, ...data }) => ({
            ...data,
            client_id: nameIn(client) === undefined ? client : null,
            client_name: nameIn(client),
            amount: parseAmount(amount),
        }));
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
                {/* Its list opens with the focus, which would be in the way of other changes... */}
                <ComboboxField
                    ref={income ? undefined : firstField}
                    label="Client"
                    placeholder="Choose a client, or write a name"
                    find={find}
                    value={client}
                    onChange={(client) => form.setData('client', client)}
                    error={errors.client_id ?? errors.client_name}
                />
                <FormLayout.Group>
                    <AmountField
                        ref={income ? firstField : undefined}
                        label="Amount"
                        value={form.data.amount}
                        onChange={(amount) => form.setData('amount', amount)}
                        error={form.errors.amount}
                        currency={incomeCurrency}
                        required
                    />
                    <DateField
                        label="Received on"
                        value={form.data.received_on}
                        onChange={(date) => form.setData('received_on', date)}
                        error={form.errors.received_on}
                        required
                    />
                </FormLayout.Group>
                <TextField
                    label="Note (optional)"
                    value={form.data.note}
                    onChange={(note) => form.setData('note', note)}
                    error={form.errors.note}
                    maxLength={255}
                    autoComplete="off"
                />
            </Form>
        </Modal>
    );
}

/** The value of someone who isn't saved as a client, next to those that are the ID of a client. */
const named = (name: string) => `name:${name}`;
const nameIn = (value: string) => value.match(/^name:(.*)$/s)?.[1];

/** Finds clients, and offers any other name as well. */
function findClients(clients: IncomeClient[], current?: string) {
    const find = findIn(clients.map(({ id, name }): Option => ({ value: String(id), label: name })));

    return (search: string) => {
        const found = find(search);
        const name = search.trim() || current;

        if (!name || found.some(({ label }) => label.toLowerCase() === name.toLowerCase())) return found;

        return [...found, { value: named(name), label: name, icon: <Icon source="plus" /> }];
    };
}
