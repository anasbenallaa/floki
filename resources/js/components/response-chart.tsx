import { PartTooltip } from '@/components/part-tooltip';
import { partTime, usePickedPart } from '@/lib/parts';
import { formatResponseTime, type History, type Part, statusLabels } from '@/lib/uptime';

const minute = 60;
const hour = 60 * minute;
const day = 24 * hour;

/** At least one of the parts needs a response time. */
export function ResponseChart({ parts, partLength }: Pick<History, 'parts' | 'partLength'>) {
    const { picked, picking } = usePickedPart(parts);
    const ticks = ticksUpTo(Math.max(4, ...parts.map(({ responseTime }) => responseTime ?? 0)));
    const top = ticks[ticks.length - 1];
    const x = (index: number) => ((index + 0.5) / parts.length) * 100;
    const y = (responseTime: number) => 100 - (responseTime / top) * 100;
    const lines = splitByDowntime(parts, toPoints(parts)).map(({ down, points }) => ({
        color: down ? 'text-red-600' : 'text-blue-600',
        start: x(points[0].index),
        end: x(points[points.length - 1].index),
        path: points.map((point, i) => curveTo(point, points[i - 1], x, y)).join(''),
        // A part on its own becomes a dot...
        isDot: points.length === 1,
    }));
    const value = picked === undefined ? null : parts[picked].responseTime;

    return (
        <div className="flex gap-2 pt-2 text-[12px] leading-4 text-neutral-500 tabular-nums">
            <div aria-hidden className="relative h-48 w-14 shrink-0">
                {ticks.map((tick) => (
                    <span
                        key={tick}
                        style={{ top: `${y(tick)}%` }}
                        className="absolute right-0 -translate-y-1/2 whitespace-nowrap"
                    >
                        {tick.toLocaleString()} ms
                    </span>
                ))}
            </div>
            <div className="min-w-0 flex-1">
                <div
                    {...picking}
                    aria-label="Response time over time"
                    className="focus-ring relative h-48 touch-pan-y rounded-sm"
                >
                    <svg
                        aria-hidden
                        viewBox="0 0 100 100"
                        preserveAspectRatio="none"
                        className="absolute inset-0 size-full overflow-visible *:[vector-effect:non-scaling-stroke]"
                    >
                        {ticks.map((tick) => (
                            <path key={tick} d={`M0 ${y(tick)}H100`} className="stroke-neutral-200" />
                        ))}
                        {lines.map(({ color, start, end, path }) => (
                            <path
                                key={start}
                                d={`M${start} 100L${path}L${end} 100Z`}
                                fill="currentColor"
                                opacity={0.1}
                                className={color}
                            />
                        ))}
                        {lines.map(({ color, start, path, isDot }) => (
                            <path
                                key={start}
                                d={`M${path}${isDot ? 'h0' : ''}`}
                                fill="none"
                                stroke="currentColor"
                                strokeWidth={isDot ? 5 : 2}
                                strokeLinecap="round"
                                strokeLinejoin="round"
                                className={color}
                            />
                        ))}
                        {picked !== undefined && <path d={`M${x(picked)} 0V100`} className="stroke-neutral-400" />}
                    </svg>
                    {picked !== undefined && value !== null && (
                        <span
                            style={{ left: `${x(picked)}%`, top: `${y(value)}%` }}
                            className="absolute size-2.5 -translate-1/2 rounded-full bg-blue-600 ring-2 ring-white"
                        />
                    )}
                    {picked !== undefined && (
                        <PartTooltip
                            position={x(picked) / 100}
                            value={value === null ? noResponse(parts[picked]) : formatResponseTime(value)}
                            time={partTime(parts[picked], partLength)}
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

interface Point {
    index: number;
    value: number;
    slope: number;
}

interface Line {
    down: boolean;
    points: Point[];
}

/** The responses, with how steep a curve through all of them is at each. */
function toPoints(parts: Part[]): Point[] {
    const first = parts.findIndex(({ responseTime }) => responseTime !== null);
    const last = parts.findLastIndex(({ responseTime }) => responseTime !== null);

    const points = parts.flatMap(({ status, responseTime }, index) => {
        // Downtime without a response on both sides stays as high as the one that's there...
        const isAtTheSide = status === 'down' && (index < first || index > last);
        const value = responseTime ?? (isAtTheSide ? parts[index < first ? first : last].responseTime : null);

        return value === null ? [] : [{ index, value }];
    });

    const slopes = points.slice(1).map(({ index, value }, i) => (value - points[i].value) / (index - points[i].index));

    return points.map((point, i) => {
        const before = slopes[i - 1] ?? slopes[i] ?? 0;
        const after = slopes[i] ?? before;

        // It's level at the peaks, and their harmonic mean elsewhere, so it never goes beyond the responses...
        return { ...point, slope: before * after > 0 ? (2 * before * after) / (before + after) : 0 };
    });
}

type Scale = (value: number) => number;

function curveTo({ index, value, slope }: Point, previous: Point | undefined, x: Scale, y: Scale) {
    if (!previous) return `${x(index)} ${y(value)}`;

    const third = (index - previous.index) / 3;
    const leaving = `${x(previous.index + third)} ${y(previous.value + previous.slope * third)}`;
    const arriving = `${x(index - third)} ${y(value - slope * third)}`;

    return `C${leaving} ${arriving} ${x(index)} ${y(value)}`;
}

/** Connects the points, with lines of their own for when the monitor was down in between. */
function splitByDowntime(parts: Part[], points: Point[]) {
    const lines: Line[] = [{ down: false, points: points.slice(0, 1) }];

    points.slice(1).forEach((point, i) => {
        const previous = points[i];
        const line = lines[lines.length - 1];
        const down = parts.slice(previous.index, point.index + 1).some(({ status }) => status === 'down');
        if (line.points.length === 1) line.down = down;

        if (line.down === down) line.points.push(point);
        else lines.push({ down, points: [previous, point] });
    });

    return lines;
}

function noResponse({ status }: Part) {
    if (!status) return 'Nothing recorded';

    return status === 'up' || status === 'partial' ? 'No response time' : statusLabels[status];
}

/** Up to 5 round numbers from 0, of which the last is at least the maximum. */
function ticksUpTo(maximum: number) {
    const magnitude = 10 ** Math.floor(Math.log10(maximum / 4));
    const step = [1, 2, 5, 10].map((factor) => factor * magnitude).find((step) => step * 4 >= maximum) ?? maximum;

    return Array.from({ length: Math.ceil(maximum / step) + 1 }, (_, index) => index * step);
}

/** Labels the parts in which a round time starts, except at the sides, where there's no room. */
function timeLabels(parts: Part[], partLength: number) {
    const total = parts.length * partLength;
    const step = total <= hour ? 15 * minute : total <= day ? 6 * hour : day;
    const format: Intl.DateTimeFormatOptions =
        step === day ? { month: 'short', day: 'numeric' } : { hour: 'numeric', minute: '2-digit' };

    const steps = parts.map(({ startsAt }) => {
        const start = new Date(startsAt);

        return Math.floor((start.getTime() / 1000 - start.getTimezoneOffset() * minute) / step);
    });

    return parts
        .map(({ startsAt }, index) => ({ index, label: new Date(startsAt).toLocaleString(undefined, format) }))
        .filter(({ index }) => index > 0 && steps[index] !== steps[index - 1])
        .filter(({ index }) => index > parts.length * 0.04 && index < parts.length * 0.96);
}
