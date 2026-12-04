import { sum } from '@/lib/money';

/** Amounts of a year over time, in cents. */
export interface Stat {
    label: string;
    heading: string;
    description: string;
    /** The parts of the year that the amounts are for, like its months. */
    times: string[];
    /** Only for the parts that have started. */
    amounts: number[];
    /** The year before, with what it had come to on the same day. */
    before: { amounts: number[]; soFar: number } | null;
    /** Whether it's neither good nor bad when it changes. */
    isNeutral?: boolean;
}

/** How much more there is than in the year before, in percent. Without anything to compare with, it's unknown. */
export function changeOf({ amounts, before }: Stat) {
    return before && before.soFar > 0 ? Math.round((sum(amounts) / before.soFar - 1) * 100) : null;
}

export function formatChange(change: number) {
    return `${change > 0 ? '+' : change < 0 ? '−' : ''}${Math.abs(change).toLocaleString('en-US')}%`;
}
