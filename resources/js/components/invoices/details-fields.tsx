import { Icon } from '@xco-agency/corex-ui';
import { type Ref, useMemo } from 'react';

import { ComboboxField, type Option } from '@/components/combobox-field';
import { DateField } from '@/components/date-field';
import type { IncomeClient } from '@/lib/income';
import { type IncomeData, named, nameIn } from '@/lib/income-form';
import { findIn } from '@/lib/search';

interface Props {
    clientRef?: Ref<HTMLElement>;
    clients: IncomeClient[];
    data: IncomeData;
    /** The day is when the money came in, once it did. */
    dateLabel: string;
    onChange: (changes: Partial<IncomeData>) => void;
    errors: Partial<Record<string, string>>;
}

/** Who an invoice is for, and its day. */
export function DetailsFields({ clientRef, clients, data, dateLabel, onChange, errors }: Props) {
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
            <DateField
                label={dateLabel}
                value={data.issued_on}
                onChange={(issued_on) => onChange({ issued_on })}
                error={errors.issued_on ?? errors.received_on}
                required
            />
        </>
    );
}

/** Finds clients, and offers any other name as well. */
export function findClients(clients: IncomeClient[], current?: string) {
    const find = findIn(clients.map(({ id, name }): Option => ({ value: String(id), label: name })));

    return (search: string) => {
        const found = find(search);
        const name = search.trim() || current;

        if (!name || found.some(({ label }) => label.toLowerCase() === name.toLowerCase())) return found;

        return [...found, { value: named(name), label: name, icon: <Icon source="plus" /> }];
    };
}
