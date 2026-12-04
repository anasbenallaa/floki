import { sum } from '@/lib/money';

/** How an amount comes back in a year, which has twelve months. */
export interface Repetition {
    /** In cents. */
    amount: number;
    /** The number of months from one time to the next. */
    every: number;
    /** The first month, where January is 0. */
    from: number;
}

export type LineType = 'fixed' | 'variable';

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

/** What the lines come to in every month. */
export function totals(lines: Pick<Line, 'amounts'>[]) {
    return months.map((_, month) => sum(lines.map(({ amounts }) => amounts[month])));
}
