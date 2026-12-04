export interface CurvePoint {
    index: number;
    value: number;
    /** How steep the curve is there. */
    slope: number;
}

type Scale = (value: number) => number;

/** Prepares points for a rounded curve through all of them. */
export function toCurve(points: Omit<CurvePoint, 'slope'>[]): CurvePoint[] {
    const slopes = points.slice(1).map(({ index, value }, i) => (value - points[i].value) / (index - points[i].index));

    return points.map((point, i) => {
        const before = slopes[i - 1] ?? slopes[i] ?? 0;
        const after = slopes[i] ?? before;

        // It's level at the peaks, and their harmonic mean elsewhere, so it never goes beyond the values...
        return { ...point, slope: before * after > 0 ? (2 * before * after) / (before + after) : 0 };
    });
}

/** Draws a curve, or a dot when there's only one point. */
export function curvePath(points: CurvePoint[], x: Scale, y: Scale) {
    const path = points.map((point, i) => curveTo(point, points[i - 1], x, y)).join('');

    return `M${path}${points.length === 1 ? 'h0' : ''}`;
}

function curveTo({ index, value, slope }: CurvePoint, previous: CurvePoint | undefined, x: Scale, y: Scale) {
    if (!previous) return `${x(index)} ${y(value)}`;

    const third = (index - previous.index) / 3;
    const leaving = `${x(previous.index + third)} ${y(previous.value + previous.slope * third)}`;
    const arriving = `${x(index - third)} ${y(value - slope * third)}`;

    return `C${leaving} ${arriving} ${x(index)} ${y(value)}`;
}

/** A few round numbers, from at most the minimum to at least the maximum, which are on both sides of zero. */
export function ticksBetween(minimum: number, maximum: number) {
    const range = maximum - minimum;
    const magnitude = 10 ** Math.floor(Math.log10(range / 4));
    const step = [1, 2, 5, 10].map((factor) => factor * magnitude).find((step) => step * 4 >= range) ?? range;
    const first = Math.floor(minimum / step);

    return Array.from({ length: Math.ceil(maximum / step) - first + 1 }, (_, index) => (first + index) * step);
}
