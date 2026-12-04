import { parseAmount } from '@/lib/money';

/** What is typed about income. */
export interface IncomeData {
    /** The ID of a client, or the name of someone who isn't saved as one. */
    client: string;
    amount: string;
    received_on: string;
    note: string;
}

interface SavedIncome {
    client_id: number | null;
    name: string;
    amount: number;
    received_on: string;
    note: string | null;
}

export const newIncomeData = (day: string): IncomeData => ({ client: '', amount: '', received_on: day, note: '' });

export const incomeData = ({ client_id, name, amount, received_on, note }: SavedIncome): IncomeData => ({
    client: client_id ? String(client_id) : named(name),
    amount: String(amount / 100),
    received_on,
    note: note ?? '',
});

/** What the server gets instead. */
export function incomeInput<Data extends IncomeData>({ client, amount, ...data }: Data) {
    const name = nameIn(client);

    return { ...data, client_id: name === undefined ? client : null, client_name: name, amount: parseAmount(amount) };
}

export const named = (name: string) => `name:${name}`;
export const nameIn = (client: string) => client.match(/^name:(.*)$/s)?.[1];
