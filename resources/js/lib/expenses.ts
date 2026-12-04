/** How an amount comes back in a year, which has twelve months. */
export interface Repetition {
    /** In cents. */
    amount: number;
    /** The number of months from one time to the next. */
    every: number;
    /** The first month, where January is 0. */
    from: number;
}

export type LineType = 'fixed' | 'variable' | 'income';

export interface Line {
    id: string;
    type: LineType;
    name: string;
    /** In cents, from January to December. */
    amounts: number[];
    /** What last filled in the months by itself, if anything did. */
    repeats: Repetition | null;
}

export const months = [
    'January',
    'February',
    'March',
    'April',
    'May',
    'June',
    'July',
    'August',
    'September',
    'October',
    'November',
    'December',
];

const noAmounts = months.map(() => 0);

export function createLine(line: Pick<Line, 'type' | 'name'>): Line {
    return { ...line, id: Math.random().toString(36).slice(2), amounts: noAmounts, repeats: null };
}

/** Fills in every month from the first one on, and leaves the ones before it. */
export function repeat(line: Line, repeats: Repetition): Line {
    const { amount, every, from } = repeats;
    const amounts = line.amounts.map((old, month) => (month < from ? old : (month - from) % every === 0 ? amount : 0));

    return { ...line, amounts, repeats };
}

/** The same lines for another year, with only the amounts that repeat. */
export function startYear(lines: Line[]) {
    return lines.map(({ repeats, ...line }) => {
        const started = createLine(line);

        return repeats ? repeat(started, { ...repeats, from: repeats.from % repeats.every }) : started;
    });
}

export function sum(amounts: number[]) {
    return amounts.reduce((total, amount) => total + amount, 0);
}

/** What the lines come to in every month. */
export function totals(lines: Line[]) {
    return months.map((_, month) => sum(lines.map(({ amounts }) => amounts[month])));
}

const largest = 1_000_000_000_000_000;

/** Reads amounts like 1,189.50 and 1.189,50 in cents, and no text as zero. Returns null for any other text. */
export function parseAmount(text: string) {
    const [, whole, cents = ''] = text.replace(/[^\d.,]/g, '').match(/^(.*?)(?:[.,](\d{1,2}))?$/)!;
    const digits = whole.replace(/\D/g, '');

    if (!digits && !cents) return /^[\s–—−-]*$/.test(text) ? 0 : null;

    const amount = Number(digits + cents.padEnd(2, '0'));
    if (amount > largest) return null;

    return /^\D*[−-]/.test(text) ? -amount : amount;
}

export function formatAmount(amount: number) {
    return (amount / 100)
        .toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
        .replace('-', '−');
}

export function formatMoney(amount: number, currency: string) {
    return (amount / 100).toLocaleString('en-US', { style: 'currency', currency }).replace('-', '−');
}
