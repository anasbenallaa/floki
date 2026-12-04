import { PartTooltip } from '@/components/part-tooltip';
import { type CurvePoint, curvePath, ticksBetween, toCurve } from '@/lib/curves';
import { formatMoney, formatShortMoney } from '@/lib/money';
import { usePickedPart } from '@/lib/parts';
import type { Stat } from '@/lib/stats';

interface Props {
    stat: Stat;
    year: number;
    /** Whether the last amount may still change. */
    isCurrent: boolean;
    currency: string;
}

/** The year as a line, and the one before it as a dotted one. */
export function StatChart({ stat: { heading, times, amounts, before }, year, isCurrent, currency }: Props) {
    const last = times.length - 1;
    const { picked, picking } = usePickedPart(times, (position) => Math.round(position * last));
    const all = [...amounts, ...(before?.amounts ?? [])];
    // Without any amounts, it still goes up to 100...
    const ticks = ticksBetween(Math.min(0, ...all), Math.max(all.some((amount) => amount !== 0) ? 0 : 100_00, ...all));
    const bottom = ticks[0];
    const top = ticks[ticks.length - 1];
    const x = (index: number) => (index / last) * 100;
    const y = (amount: number) => ((top - amount) / (top - bottom)) * 100;

    const points = curveOf(amounts);
    const lines = [
        { name: 'before', points: curveOf(before?.amounts ?? []), color: 'stroke-sky-300', dashes: '3 6' },
        { name: 'finished', points: isCurrent ? points.slice(0, -1) : points, color: 'stroke-sky-500' },
        { name: 'current', points: isCurrent ? points.slice(-2) : [], color: 'stroke-sky-500', dashes: '0.1 5' },
    ].filter(({ points }) => points.length > 0);

    const years = [
        { amounts, year, color: 'bg-sky-500' },
        { amounts: before?.amounts ?? [], year: year - 1, color: 'bg-sky-300' },
    ];
    const values =
        picked === undefined
            ? []
            : years
                  .filter(({ amounts }) => picked < amounts.length)
                  .map(({ amounts, year, color }) => ({
                      top: y(amounts[picked]),
                      color,
                      value: formatMoney(amounts[picked], currency),
                      time: `${times[picked]} ${year}`,
                  }));

    return (
        <div className="flex gap-3 text-[12px] leading-4 text-neutral-500 tabular-nums">
            <div aria-hidden className="relative h-52 w-15 shrink-0">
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
            <div className="min-w-0 flex-1 pr-2">
                <div {...picking} aria-label={heading} className="focus-ring relative h-52 touch-pan-y rounded-sm">
                    <svg
                        aria-hidden
                        viewBox="0 0 100 100"
                        preserveAspectRatio="none"
                        className="absolute inset-0 size-full overflow-visible *:[vector-effect:non-scaling-stroke]"
                    >
                        {ticks.map((tick) => (
                            <path key={tick} d={`M0 ${y(tick)}H100`} className="stroke-neutral-200" />
                        ))}
                        {picked !== undefined && <path d={`M${x(picked)} 0V100`} className="stroke-neutral-400" />}
                        {lines.map(({ name, points, color, dashes }) => (
                            <path
                                key={name}
                                d={curvePath(points, x, y)}
                                fill="none"
                                strokeWidth={points.length === 1 ? 5 : 2.5}
                                strokeDasharray={points.length === 1 ? undefined : dashes}
                                strokeLinecap="round"
                                strokeLinejoin="round"
                                className={color}
                            />
                        ))}
                    </svg>
                    {picked !== undefined && values.length > 0 && (
                        <>
                            {values.map(({ top, time, color }) => (
                                <span
                                    key={time}
                                    style={{ left: `${x(picked)}%`, top: `${top}%` }}
                                    className={`absolute size-2.5 -translate-1/2 rounded-full ring-2 ring-white ${color}`}
                                />
                            ))}
                            <PartTooltip position={x(picked) / 100} lines={values} />
                        </>
                    )}
                </div>
                <div aria-hidden className="relative mt-2 h-4">
                    {times.map((time, index) => (
                        <span
                            key={time}
                            style={{ left: `${x(index)}%` }}
                            className="absolute -translate-x-1/2 max-sm:nth-[even]:nth-[n+5]:hidden"
                        >
                            {time}
                        </span>
                    ))}
                </div>
            </div>
        </div>
    );
}

const curveOf = (amounts: number[]): CurvePoint[] => toCurve(amounts.map((value, index) => ({ index, value })));
