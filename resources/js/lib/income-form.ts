import { type InvoiceLine, type LineData, lineData, lineInput, newLine } from '@/lib/invoices/lines';

/** What is typed about income, which its invoice says too. */
export interface IncomeData {
    /** The ID of a client, or the name of someone who isn't saved as one. */
    client: string;
    issued_on: string;
    lines: LineData[];
}

interface SavedIncome {
    client_id: number | null;
    name: string;
    issued_on: string;
    lines: InvoiceLine[];
}

export const newIncomeData = (day: string): IncomeData => ({ client: '', issued_on: day, lines: [newLine()] });

export const incomeData = ({ client_id, name, issued_on, lines }: SavedIncome): IncomeData => ({
    client: client_id ? String(client_id) : named(name),
    issued_on,
    lines: lines.map(lineData),
});

/** What the server gets instead. */
export function incomeInput<Data extends IncomeData>({ client, lines, ...data }: Data) {
    const name = nameIn(client);

    return { ...data, client_id: name === undefined ? client : null, client_name: name, lines: lines.map(lineInput) };
}

export const named = (name: string) => `name:${name}`;
export const nameIn = (client: string) => client.match(/^name:(.*)$/s)?.[1];
