import { PartTooltip } from '@/components/part-tooltip';
import { curvePath, ticksBetween, toCurve } from '@/lib/curves';
import { partTime, timeLabels, usePickedPart } from '@/lib/parts';

interface Props {
    /** When each part starts, from the oldest. */
    parts: { startsAt: string }[];
    /** In seconds. */
    partLength: number;
    /** One for each part, or null when nothing was recorded in it. */
    values: (number | null)[];
    kind: 'line' | 'bars';
    label: string;
    format: (value: number) => string;
    /** Shorter, for the side of the chart. */
    formatTick?: (value: number) => string;
}

/** A line through the values, for what something held, or a bar for each part, for what happened in it. */
export function MetricChart({ parts, partLength, values, kind, label, format, formatTick = format }: Props) {
    const { picked, picking } = usePickedPart(parts);
    const ticks = ticksBetween(0, Math.max(kind === 'bars' ? 4 : 1, ...values.map((value) => value ?? 0)));
    const top = ticks[ticks.length - 1];
    const x = (index: number) => ((index + 0.5) / parts.length) * 100;
    const y = (value: number) => 100 - (value / top) * 100;
    const value = picked === undefined ? null : values[picked];

    return (
        <div className="flex gap-2 pt-2 text-[12px] leading-4 text-neutral-500 tabular-nums">
            <div aria-hidden className="relative h-40 w-16 shrink-0">
                {ticks.map((tick) => (
                    <span
                        key={tick}
                        style={{ top: `${y(tick)}%` }}
                        className="absolute right-0 -translate-y-1/2 whitespace-nowrap"
                    >
                        {formatTick(tick)}
                    </span>
                ))}
            </div>
            <div className="min-w-0 flex-1">
                <div {...picking} aria-label={label} className="focus-ring relative h-40 touch-pan-y rounded-sm">
                    <svg
                        aria-hidden
                        viewBox="0 0 100 100"
                        preserveAspectRatio="none"
                        className="absolute inset-0 size-full overflow-visible *:[vector-effect:non-scaling-stroke]"
                    >
                        {ticks.map((tick) => (
                            <path key={tick} d={`M0 ${y(tick)}H100`} className="stroke-neutral-200" />
                        ))}
                        {kind === 'bars' ? (
                            <Bars values={values} y={y} picked={picked} />
                        ) : (
                            <Line values={values} x={x} y={y} />
                        )}
                        {kind === 'line' && picked !== undefined && (
                            <path d={`M${x(picked)} 0V100`} className="stroke-neutral-400" />
                        )}
                    </svg>
                    {kind === 'line' && picked !== undefined && value !== null && (
                        <span
                            style={{ left: `${x(picked)}%`, top: `${y(value)}%` }}
                            className="absolute size-2.5 -translate-1/2 rounded-full bg-blue-600 ring-2 ring-white"
                        />
                    )}
                    {picked !== undefined && (
                        <PartTooltip
                            position={x(picked) / 100}
                            lines={[
                                {
                                    value: value === null ? 'Nothing recorded' : format(value),
                                    time: partTime(parts[picked], partLength),
                                },
                            ]}
                        />
                    )}
                </div>
                <div aria-hidden className="relative mt-2 h-4">
                    {timeLabels(parts, partLength).map(({ index, label }) => (
                        <span
                            key={index}
                            style={{ left: `${x(index)}%` }}
                            className="absolute -translate-x-1/2 whitespace-nowrap max-sm:nth-[even]:hidden"
                        >
                            {label}
                        </span>
                    ))}
                </div>
            </div>
        </div>
    );
}

function Bars({ values, y, picked }: { values: (number | null)[]; y: (value: number) => number; picked?: number }) {
    const width = 100 / values.length;
    // A gap between the bars, which stays thin when there are many...
    const gap = Math.min(width * 0.3, 1);

    return values.map((value, index) =>
        value ? (
            <rect
                key={index}
                x={index * width + gap / 2}
                y={y(value)}
                width={width - gap}
                height={100 - y(value)}
                className={picked === undefined || picked === index ? 'fill-blue-600' : 'fill-blue-600/40'}
            />
        ) : null,
    );
}

function Line({
    values,
    x,
    y,
}: {
    values: (number | null)[];
    x: (index: number) => number;
    y: (value: number) => number;
}) {
    const points = toCurve(values.flatMap((value, index) => (value === null ? [] : [{ index, value }])));
    if (points.length === 0) return null;

    const path = curvePath(points, x, y);
    const start = x(points[0].index);
    const end = x(points[points.length - 1].index);

    return (
        <>
            <path d={`${path}L${end} 100H${start}Z`} fill="currentColor" opacity={0.1} className="text-blue-600" />
            <path
                d={path}
                fill="none"
                stroke="currentColor"
                strokeWidth={points.length === 1 ? 5 : 2}
                strokeLinecap="round"
                strokeLinejoin="round"
                className="text-blue-600"
            />
        </>
    );
}

/** The shape of the values in a small space, without the sides, the times or a way to pick a part. */
export function Sparkline({ values, kind }: { values: (number | null)[]; kind: 'line' | 'bars' }) {
    const top = Math.max(kind === 'bars' ? 1 : 0, ...values.map((value) => value ?? 0));
    const x = (index: number) => ((index + 0.5) / values.length) * 100;
    // Storage that never changes is a line across, rather than one along the bottom...
    const y = (value: number) => (top === 0 ? 50 : 100 - (value / top) * 90 - 5);

    return (
        <svg
            aria-hidden
            viewBox="0 0 100 100"
            preserveAspectRatio="none"
            className="h-7 w-full overflow-visible *:[vector-effect:non-scaling-stroke]"
        >
            <path d="M0 100H100" className="stroke-neutral-200" />
            {kind === 'bars' ? <Bars values={values} y={y} /> : <Line values={values} x={x} y={y} />}
        </svg>
    );
}
