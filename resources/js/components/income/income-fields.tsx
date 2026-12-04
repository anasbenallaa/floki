import { Icon, TextField } from '@xco-agency/corex-ui';
import { type Ref, useMemo } from 'react';

import { AmountField } from '@/components/amount-field';
import { ComboboxField, type Option } from '@/components/combobox-field';
import { DateField } from '@/components/date-field';
import { type IncomeClient, incomeCurrency } from '@/lib/income';
import { type IncomeData, named, nameIn } from '@/lib/income-form';
import { findIn } from '@/lib/search';

interface Props {
    clientRef?: Ref<HTMLElement>;
    amountRef?: Ref<HTMLElement>;
    clients: IncomeClient[];
    data: IncomeData;
    onChange: (changes: Partial<IncomeData>) => void;
    errors: Partial<Record<string, string>>;
}

export function IncomeFields({ clientRef, amountRef, clients, data, onChange, errors }: Props) {
    const { client } = data;
    const find = useMemo(() => findClients(clients, nameIn(client)), [clients, client]);

    return (
        <>
            <ComboboxField
                ref={clientRef}
                label="Client"
                placeholder="Choose a client, or write a name"
                find={find}
                value={client}
                onChange={(client) => onChange({ client })}
                error={errors.client_id ?? errors.client_name}
            />
            <div className="@container">
                <div className="grid gap-4 @sm:grid-cols-2">
                    <AmountField
                        ref={amountRef}
                        label="Amount"
                        value={data.amount}
                        onChange={(amount) => onChange({ amount })}
                        error={errors.amount}
                        currency={incomeCurrency}
                        required
                    />
                    <DateField
                        label="Received on"
                        value={data.received_on}
                        onChange={(received_on) => onChange({ received_on })}
                        error={errors.received_on}
                        required
                    />
                </div>
            </div>
            <TextField
                label="Description (optional)"
                details="What the client paid for, as the invoice says it."
                value={data.note}
                onChange={(note) => onChange({ note })}
                error={errors.note}
                maxLength={255}
                autoComplete="off"
            />
        </>
    );
}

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
