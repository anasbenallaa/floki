import { formatMoney, formatShortMoney } from '@/lib/money';

interface Part {
    name: string;
    amount: number;
    /** The smaller parts, together. */
    isRest?: boolean;
}

interface Props {
    label: string;
    parts: Part[];
    currency: string;
    /** A background class for the bars. */
    color: string;
}

/** Parts of a whole from the largest, as bars that start at the same place. */
export function RankedBars({ label, parts, currency, color }: Props) {
    const largest = Math.max(...parts.map(({ amount }) => amount));

    return (
        <ul aria-label={label} className="flex flex-col gap-3 text-[13px] leading-5">
            {parts.map(({ name, amount, isRest }) => (
                <li key={name}>
                    <div className="flex items-baseline justify-between gap-3">
                        <span className={`truncate ${isRest ? 'text-neutral-500' : 'text-neutral-950'}`}>{name}</span>
                        <span title={formatMoney(amount, currency)} className="shrink-0 text-neutral-600 tabular-nums">
                            {formatShortMoney(amount, currency)}
                        </span>
                    </div>
                    <div aria-hidden className="mt-1 h-1.5 overflow-hidden rounded-full bg-neutral-100">
                        <div
                            style={{ width: `${(amount / largest) * 100}%` }}
                            className={`h-full rounded-full ${isRest ? 'bg-neutral-300' : color}`}
                        />
                    </div>
                </li>
            ))}
        </ul>
    );
}
