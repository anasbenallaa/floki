interface Props {
    /** From 0 to 1. */
    position: number;
    value: string;
    time: string;
    below?: boolean;
}

/** Stays next to the element that it's in, and inside its sides. */
export function PartTooltip({ position, value, time, below }: Props) {
    return (
        <div
            role="status"
            style={{ left: `${position * 100}%`, translate: `${position * -100}% 0` }}
            className={`pointer-events-none absolute z-10 flex gap-2 rounded-lg bg-neutral-950 px-2 py-1 text-[12px] leading-4 whitespace-nowrap text-white tabular-nums ${below ? 'top-full mt-1' : 'bottom-full mb-1'}`}
        >
            <span className="font-semibold">{value}</span>
            <span className="text-neutral-400">{time}</span>
        </div>
    );
}
