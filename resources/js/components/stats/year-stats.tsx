import { useEffect, useId, useRef, useState } from 'react';

import { Sparkline } from '@/components/stats/sparkline';
import { StatChart } from '@/components/stats/stat-chart';
import { formatMoney, formatShortMoney, sum } from '@/lib/money';
import { changeOf, formatChange, type Stat } from '@/lib/stats';

interface Props {
    stats: Stat[];
    year: number;
    isCurrent: boolean;
    currency: string;
}

/** The numbers of a year in a row like on the home page of Shopify, with a chart for the one under the pointer. */
export function YearStats({ stats, ...props }: Props) {
    const element = useRef<HTMLDivElement>(null);
    const boxId = useId();
    const [{ shown, isOpen, side }, setBox] = useState({ shown: 0, isOpen: false, side: 0 });

    const close = () => setBox((box) => ({ ...box, isOpen: false }));

    function show(index: number) {
        setBox((box) =>
            box.isOpen && box.shown === index
                ? box
                : { shown: index, isOpen: true, side: box.isOpen ? Math.sign(index - box.shown) : 0 },
        );
    }

    // Phones have no pointer that leaves...
    useEffect(() => {
        if (!isOpen) return;

        const listeners = new AbortController();
        const { signal } = listeners;

        document.addEventListener('keydown', ({ key }) => key === 'Escape' && close(), { signal });
        document.addEventListener(
            'pointerdown',
            ({ target }) => !element.current?.contains(target as Node) && close(),
            { signal },
        );

        return () => listeners.abort();
    }, [isOpen]);

    return (
        <div
            ref={element}
            onPointerLeave={({ pointerType }) => pointerType === 'mouse' && close()}
            onBlur={({ relatedTarget }) => relatedTarget && !element.current?.contains(relatedTarget) && close()}
            className="relative text-[13px] leading-5"
        >
            <div className="grid grid-cols-2 gap-x-2 gap-y-1 @lg:grid-cols-4 @6xl:gap-x-4">
                {stats.map((stat, index) => (
                    <button
                        key={stat.label}
                        type="button"
                        aria-expanded={isOpen && shown === index}
                        aria-controls={boxId}
                        onPointerEnter={({ pointerType }) => pointerType === 'mouse' && show(index)}
                        onFocus={({ currentTarget }) => currentTarget.matches(':focus-visible') && show(index)}
                        onClick={() => show(index)}
                        className={`focus-ring rounded-lg px-2 py-1 transition-opacity ${isOpen && shown !== index ? 'opacity-40' : ''}`}
                    >
                        <StatSummary stat={stat} currency={props.currency} />
                    </button>
                ))}
            </div>
            <div
                id={boxId}
                className={`absolute top-full left-1/2 w-full -translate-x-1/2 pt-2 transition-[opacity,visibility] duration-150 @2xl:w-155 @4xl:left-0 @4xl:translate-x-0 ${isOpen ? 'visible opacity-100 delay-100' : 'invisible opacity-0'}`}
            >
                <div className="rounded-3xl bg-white p-5 shadow-[0_0_0_1px_#00000012,0_5px_20px_#0000000d,0_16px_60px_#0000001a] sm:p-6">
                    <StatDetails key={shown} stat={stats[shown]} side={side} {...props} />
                </div>
            </div>
        </div>
    );
}

function StatSummary({ stat, currency }: { stat: Stat; currency: string }) {
    const change = changeOf(stat);

    return (
        <>
            <span className="block text-neutral-600">{stat.label}</span>
            <span className="flex items-center justify-center gap-1.5 whitespace-nowrap text-neutral-600 tabular-nums">
                <span className="font-semibold text-neutral-950">{formatShortMoney(sum(stat.amounts), currency)}</span>
                <Sparkline amounts={stat.amounts} />
                {change === null ? '—' : formatChange(change)}
            </span>
        </>
    );
}

interface DetailsProps extends Omit<Props, 'stats'> {
    stat: Stat;
    /** Where it comes from: the left with -1, the right with 1, or neither. */
    side: number;
}

function StatDetails({ stat, side, year, isCurrent, currency }: DetailsProps) {
    const change = changeOf(stat);
    const isGood = change !== null && change > 0;
    const changeColor = stat.isNeutral || !change ? 'text-neutral-500' : isGood ? 'text-green-700' : 'text-red-800';
    const from = { '-1': 'starting:-translate-x-6', '0': '', '1': 'starting:translate-x-6' }[String(side)];

    return (
        <div
            className={`flex flex-col gap-5 transition-[opacity,translate] duration-250 ease-out motion-reduce:transition-none ${side === 0 ? '' : 'starting:opacity-0'} ${from}`}
        >
            <div>
                <p className="flex flex-wrap items-baseline gap-x-2 text-[24px] leading-8 font-medium tracking-tight text-neutral-950 tabular-nums">
                    {formatMoney(sum(stat.amounts), currency)}
                    {change !== null && (
                        <>
                            <span className={changeColor}>{formatChange(change)}</span>
                            <span className="text-[13px] leading-4 font-normal tracking-normal text-neutral-500">
                                {isCurrent ? `on the same time in ${year - 1}` : `on ${year - 1}`}
                            </span>
                        </>
                    )}
                </p>
                <h2 className="mt-1 font-medium text-neutral-950">{stat.heading}</h2>
                <p className="text-neutral-500">{stat.description}</p>
            </div>
            <StatChart stat={stat} year={year} isCurrent={isCurrent} currency={currency} />
            <ul className="flex justify-center gap-5 text-[12px] leading-4 text-neutral-600">
                <li className="flex items-center gap-2">
                    <span className="size-2 rounded-full bg-sky-500" />
                    {isCurrent ? `${year} so far` : year}
                </li>
                {stat.before && (
                    <li className="flex items-center gap-2">
                        <span className="size-2 rounded-full bg-sky-300" />
                        {year - 1}
                    </li>
                )}
            </ul>
        </div>
    );
}
