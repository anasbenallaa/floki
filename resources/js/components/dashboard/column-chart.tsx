import { PartTooltip } from '@/components/part-tooltip';
import { ticksBetween } from '@/lib/curves';
import { formatMoney, formatShortMoney } from '@/lib/money';
import { usePickedPart } from '@/lib/parts';

export interface ColumnSeries {
    name: string;
    /** A background class, which the legend shares. */
    color: string;
    /** In cents, one for every time. */
    amounts: number[];
}

interface Props {
    label: string;
    /** Short labels, like the months. */
    times: string[];
    series: ColumnSeries[];
    /** Puts the amounts of a time on top of each other, instead of side by side. */
    isStacked?: boolean;
    currency: string;
    /** The times from this one on are only planned. */
    plannedFrom?: number;
}

interface Bar {
    series: ColumnSeries;
    /** Where the bar is in the column, when the series are side by side. */
    slot: number;
    from: number;
    to: number;
    /** Whether the end that's away from zero is the end of the column. */
    isOutside: boolean;
    /** Whether another bar is right under it, which a gap keeps apart. */
    isOnTop: boolean;
}

/** Amounts over time as columns, which go below the line of zero for amounts under it. */
export function ColumnChart({ label, times, series, isStacked = false, currency, plannedFrom = times.length }: Props) {
    const { picked, picking } = usePickedPart(times);
    const columns = times.map((_, index) => (isStacked ? stack(series, index) : sideBySide(series, index)));
    const ends = columns.flat().flatMap(({ from, to }) => [from, to]);
    // Without any amounts, it still goes up to 100...
    const ticks = ticksBetween(Math.min(0, ...ends), Math.max(ends.some((end) => end !== 0) ? 0 : 100_00, ...ends));
    const bottom = ticks[0];
    const top = ticks[ticks.length - 1];
    const y = (amount: number) => ((top - amount) / (top - bottom)) * 100;
    const slots = isStacked ? 1 : series.length;
    const isPlanned = (index: number) => index >= plannedFrom;

    return (
        <div className="flex flex-col gap-3">
            <div className="flex gap-2 text-[12px] leading-4 text-neutral-500 tabular-nums">
                <div aria-hidden className="relative h-44 w-13 shrink-0">
                    {ticks.map((tick) => (
                        <span
                            key={tick}
                            style={{ top: `${y(tick)}%` }}
                            className="absolute right-0 -translate-y-1/2 whitespace-nowrap"
                        >
                            {formatShortMoney(tick, currency)}
                        </span>
                    ))}
                </div>
                <div className="min-w-0 flex-1">
                    <div {...picking} aria-label={label} className="focus-ring relative h-44 touch-pan-y rounded-sm">
                        {ticks.map((tick) => (
                            <span
                                key={tick}
                                style={{ top: `${y(tick)}%` }}
                                className={`absolute inset-x-0 h-px ${tick === 0 ? 'bg-neutral-300' : 'bg-neutral-100'}`}
                            />
                        ))}
                        <div aria-hidden className="absolute inset-0 flex">
                            {columns.map((bars, index) => (
                                <div
                                    key={times[index]}
                                    className={`flex min-w-0 flex-1 justify-center gap-0.5 px-1 transition-opacity ${picked !== undefined && picked !== index ? 'opacity-30' : isPlanned(index) ? 'opacity-45' : ''}`}
                                >
                                    {Array.from({ length: slots }, (_, slot) => (
                                        <div key={slot} className="relative h-full max-w-5 flex-1">
                                            {bars
                                                .filter((bar) => bar.slot === slot && bar.from !== bar.to)
                                                .map((bar) => (
                                                    <span
                                                        key={bar.series.name}
                                                        style={{
                                                            top: `${y(Math.max(bar.from, bar.to))}%`,
                                                            height: `${Math.abs(y(bar.from) - y(bar.to))}%`,
                                                        }}
                                                        className={`absolute inset-x-0 border-white ${bar.series.color} ${rounding(bar)}`}
                                                    />
                                                ))}
                                        </div>
                                    ))}
                                </div>
                            ))}
                        </div>
                        {picked !== undefined && (
                            <PartTooltip
                                position={(picked + 0.5) / times.length}
                                lines={series.map(({ name, amounts }) => ({
                                    value: formatMoney(amounts[picked] ?? 0, currency),
                                    time: `${name}, ${times[picked]}${isPlanned(picked) ? ', planned' : ''}`,
                                }))}
                            />
                        )}
                    </div>
                    <div aria-hidden className="mt-2 flex h-4">
                        {times.map((time) => (
                            <span key={time} className="flex-1 text-center @max-md:nth-[even]:invisible">
                                {time}
                            </span>
                        ))}
                    </div>
                </div>
            </div>
            {series.length > 1 && (
                <ul
                    aria-hidden
                    className="flex flex-wrap justify-center gap-x-5 gap-y-1 text-[12px] leading-4 text-neutral-600"
                >
                    {series.map(({ name, color }) => (
                        <li key={name} className="flex items-center gap-2">
                            <span className={`size-2 rounded-full ${color}`} />
                            {name}
                        </li>
                    ))}
                </ul>
            )}
            <table className="sr-only">
                <caption>{label}</caption>
                <thead>
                    <tr>
                        <th scope="col">Time</th>
                        {series.map(({ name }) => (
                            <th key={name} scope="col">
                                {name}
                            </th>
                        ))}
                    </tr>
                </thead>
                <tbody>
                    {times.map((time, index) => (
                        <tr key={time}>
                            <th scope="row">{isPlanned(index) ? `${time}, planned` : time}</th>
                            {series.map(({ name, amounts }) => (
                                <td key={name}>{formatMoney(amounts[index] ?? 0, currency)}</td>
                            ))}
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}

function sideBySide(series: ColumnSeries[], index: number): Bar[] {
    return series.map((series, slot) => {
        const amount = series.amounts[index] ?? 0;

        return { series, slot, from: 0, to: amount, isOutside: true, isOnTop: false };
    });
}

/** Amounts above zero go up from it, and the ones under it go down. */
function stack(series: ColumnSeries[], index: number): Bar[] {
    let up = 0;
    let down = 0;

    const bars = series.map((series) => {
        const amount = series.amounts[index] ?? 0;
        const from = amount < 0 ? down : up;
        const bar = { series, slot: 0, from, to: from + amount, isOutside: false, isOnTop: from !== 0 };

        if (amount < 0) down += amount;
        else up += amount;

        return bar;
    });

    const lastUp = bars.findLast(({ from, to }) => to > from);
    const lastDown = bars.findLast(({ from, to }) => to < from);

    return bars.map((bar) => ({ ...bar, isOutside: bar === lastUp || bar === lastDown }));
}

/** Rounds the end that's away from zero, and keeps a gap to the bar under it. */
function rounding({ from, to, isOutside, isOnTop }: Bar) {
    const isUp = to > from;
    const end = isOutside ? (isUp ? 'rounded-t-[4px]' : 'rounded-b-[4px]') : '';
    const gap = isOnTop ? (isUp ? 'border-b-2' : 'border-t-2') : '';

    return `${end} ${gap}`;
}
