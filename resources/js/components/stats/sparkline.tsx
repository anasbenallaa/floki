import { curvePath, toCurve } from '@/lib/curves';

/** The shape of amounts over time, in the size of a word. A single one has none. */
export function Sparkline({ amounts }: { amounts: number[] }) {
    if (amounts.length < 2) return null;

    const lowest = Math.min(0, ...amounts);
    const range = Math.max(0, ...amounts) - lowest || 1;
    const x = (index: number) => 2 + (index / (amounts.length - 1)) * 28;
    const y = (amount: number) => 12 - ((amount - lowest) / range) * 10;

    return (
        <svg
            aria-hidden
            viewBox="0 0 32 14"
            className="h-3.5 w-8 shrink-0 [mask-image:linear-gradient(to_right,#0006,black)]"
        >
            <path
                d={curvePath(toCurve(amounts.map((value, index) => ({ index, value }))), x, y)}
                fill="none"
                strokeWidth={2}
                strokeLinecap="round"
                strokeLinejoin="round"
                className="stroke-neutral-400"
            />
        </svg>
    );
}
