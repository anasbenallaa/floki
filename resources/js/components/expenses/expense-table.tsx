import {
    type Announcements,
    closestCenter,
    type CollisionDetection,
    DndContext,
    type DragEndEvent,
    KeyboardSensor,
    MouseSensor,
    TouchSensor,
    type UniqueIdentifier,
    useSensor,
    useSensors,
} from '@dnd-kit/core';
import {
    arrayMove,
    SortableContext,
    sortableKeyboardCoordinates,
    useSortable,
    verticalListSortingStrategy,
} from '@dnd-kit/sortable';
import { Link } from '@inertiajs/react';
import { Icon } from '@xco-agency/corex-ui';
import { type ReactNode, useEffect, useRef } from 'react';

import { AmountCell } from '@/components/expenses/amount-cell';
import { type Line, type LineType, months, totals } from '@/lib/expenses';
import { loanLabels, loansUrl, type LoanType, loanTypes } from '@/lib/loans';
import { formatAmount, sum } from '@/lib/money';

const sections: { type: LineType; heading: string; add: string }[] = [
    { type: 'fixed', heading: 'Fixed expenses', add: 'Add fixed expense' },
    { type: 'variable', heading: 'Variable expenses', add: 'Add variable expense' },
];

interface Props {
    lines: Line[];
    loans?: Record<LoanType, number[]>;
    /** The current month, if the year has it. */
    currentMonth?: number;
    /** How many months aren't just planned. */
    startedMonths: number;
    onChange: (lines: Line[]) => void;
    onAdd: (type: LineType) => void;
    onEdit: (line: Line) => void;
}

export function ExpenseTable({ lines, loans, currentMonth, startedMonths, onChange, onAdd, onEdit }: Props) {
    const container = useRef<HTMLDivElement>(null);
    const shown = sections.flatMap(({ type }) => lines.filter((line) => line.type === type));

    const sensors = useSensors(
        useSensor(MouseSensor, { activationConstraint: { distance: 4 } }),
        useSensor(TouchSensor),
        useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
    );

    // On narrow screens, the months that matter most start out of sight...
    useEffect(() => {
        const current = container.current!.querySelector<HTMLElement>('[aria-current]');
        const names = container.current!.querySelector<HTMLElement>('th')!;

        if (current) container.current!.scrollLeft = current.offsetLeft - names.offsetWidth - current.offsetWidth;
    }, []);

    const name = (id: UniqueIdentifier) => lines.find((line) => line.id === id)?.name;
    const announcements: Announcements = {
        onDragStart: ({ active }) => `Picked up ${name(active.id)}.`,
        onDragOver: ({ active, over }) => (over ? `${name(active.id)} is over ${name(over.id)}.` : undefined),
        onDragEnd: ({ active }) => `Dropped ${name(active.id)}.`,
        onDragCancel: ({ active }) => `${name(active.id)} is back where it was.`,
    };

    function drop({ active, over }: DragEndEvent) {
        const indexOf = (id: UniqueIdentifier) => lines.findIndex((line) => line.id === id);

        if (over) onChange(arrayMove(lines, indexOf(active.id), indexOf(over.id)));
    }

    /** Writes amounts from a cell on, to the right and down. */
    function write(line: Line, month: number, amounts: (number | null)[][]) {
        const first = shown.indexOf(line);
        const changed = new Map(
            amounts.slice(0, shown.length - first).map((row, index) => {
                const { id, amounts: old } = shown[first + index];

                return [id, old.map((amount, column) => row[column - month] ?? amount)];
            }),
        );

        onChange(lines.map((line) => ({ ...line, amounts: changed.get(line.id) ?? line.amounts })));
    }

    return (
        <DndContext
            sensors={sensors}
            collisionDetection={withinSection}
            accessibility={{
                announcements,
                screenReaderInstructions: {
                    draggable: 'Press space to pick up the line, the arrow keys to move it, and space to drop it.',
                },
            }}
            onDragEnd={drop}
        >
            <div
                ref={container}
                className="overflow-auto overscroll-x-contain text-[12px] pointer-coarse:text-[14px] md:max-h-[max(24rem,calc(100svh-13.25rem))]"
            >
                <table className="w-full min-w-292 table-fixed border-separate border-spacing-0 pointer-coarse:min-w-400">
                    <thead>
                        <tr className="text-neutral-600 *:sticky *:top-0 *:z-2 *:h-9 *:border-b *:border-neutral-200 *:bg-[#f7f7f7] *:font-medium">
                            <th scope="col" className={`${nameColumn} z-3! px-4 max-md:px-3`}>
                                Name
                            </th>
                            {months.map((month, index) => (
                                <th
                                    key={month}
                                    scope="col"
                                    aria-current={index === currentMonth ? 'date' : undefined}
                                    className="px-1.5 text-right aria-[current]:font-semibold aria-[current]:text-neutral-950"
                                >
                                    <abbr title={month} className="no-underline">
                                        {month.slice(0, 3)}
                                    </abbr>
                                </th>
                            ))}
                            <th scope="col" className={`${totalColumn} z-3!`}>
                                Total
                            </th>
                        </tr>
                    </thead>
                    {sections.map(({ type, heading, add }) => {
                        const own = lines.filter((line) => line.type === type);

                        return (
                            <tbody key={type}>
                                <TotalRow heading={heading} amounts={totals(own)} />
                                <SortableContext
                                    id={type}
                                    items={own.map(({ id }) => id)}
                                    strategy={verticalListSortingStrategy}
                                >
                                    {own.map((line) => (
                                        <LineRow key={line.id} line={line} onEdit={() => onEdit(line)}>
                                            {line.amounts.map((amount, month) => (
                                                <td key={months[month]} className="border-b border-neutral-100 p-0">
                                                    <AmountCell
                                                        label={`${line.name}, ${months[month]}`}
                                                        amount={amount}
                                                        planned={month >= startedMonths}
                                                        onChange={(amount) => write(line, month, [[amount]])}
                                                        onPaste={(amounts) => write(line, month, amounts)}
                                                    />
                                                </td>
                                            ))}
                                        </LineRow>
                                    ))}
                                </SortableContext>
                                <tr>
                                    <td colSpan={14} className="border-b border-neutral-200 p-0">
                                        <button
                                            type="button"
                                            onClick={() => onAdd(type)}
                                            className="focus-ring sticky left-0 flex h-10 items-center gap-1.5 rounded-lg px-3 text-[13px] text-[#005bd3] ring-inset hover:underline"
                                        >
                                            <Icon source="plus-circle" tone="info" />
                                            {add}
                                        </button>
                                    </td>
                                </tr>
                            </tbody>
                        );
                    })}
                    {loans && (
                        <tbody>
                            {loanTypes.map((type) => (
                                <TotalRow
                                    key={type}
                                    heading={
                                        <Link
                                            href={loansUrl(type)}
                                            title={loanLabels[type].expenses}
                                            className="focus-ring rounded-md hover:underline"
                                        >
                                            <span className="max-md:hidden">{loanLabels[type].list}</span>
                                            <span className="md:hidden">{loanLabels[type].shortList}</span>
                                        </Link>
                                    }
                                    amounts={loans[type]}
                                />
                            ))}
                        </tbody>
                    )}
                    <tfoot className="sticky bottom-0 z-2 *:*:bg-[#f7f7f7]! *:first:*:border-t *:first:*:border-t-neutral-200">
                        <TotalRow
                            heading="Total expenses"
                            amounts={totals([...lines, ...Object.values(loans ?? {}).map((amounts) => ({ amounts }))])}
                        />
                    </tfoot>
                </table>
            </div>
        </DndContext>
    );
}

const nameColumn = 'sticky left-0 z-1 w-52 text-left max-md:w-36 max-md:border-r';
const totalColumn = 'z-1 w-24 pr-4 pl-1.5 text-right md:sticky md:right-0 pointer-coarse:w-28';

/** Lines stay in their section, as that's their type. */
const withinSection: CollisionDetection = ({ active, droppableContainers, ...others }) => {
    const sectionOf = ({ data }: Pick<typeof active, 'data'>) => data.current?.sortable.containerId;

    return closestCenter({
        ...others,
        active,
        droppableContainers: droppableContainers.filter((line) => sectionOf(line) === sectionOf(active)),
    });
};

function LineRow({ line, onEdit, children }: { line: Line; onEdit: () => void; children: ReactNode }) {
    const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({ id: line.id });

    return (
        <tr
            ref={setNodeRef}
            style={{ transform: transform ? `translateY(${transform.y}px)` : undefined, transition }}
            className={`group/row ${isDragging ? 'relative z-10 shadow-lg' : ''}`}
        >
            <th scope="row" className={`${nameColumn} border-b border-neutral-100 bg-white p-0 font-normal`}>
                <div className="flex items-center pl-1.5 text-[13px]">
                    <button
                        type="button"
                        {...attributes}
                        {...listeners}
                        aria-label={`Move ${line.name}`}
                        className="focus-ring flex size-6 shrink-0 cursor-grab touch-none items-center justify-center rounded-md opacity-0 group-hover/row:opacity-100 focus-visible:opacity-100 pointer-coarse:opacity-100"
                    >
                        <Icon source="drag-handle" color="subdued" />
                    </button>
                    <button
                        type="button"
                        onClick={onEdit}
                        title={line.name}
                        aria-label={`Edit ${line.name}`}
                        className="focus-ring h-8 min-w-0 flex-1 truncate rounded-md px-1 text-left text-neutral-950 hover:underline"
                    >
                        {line.name}
                    </button>
                </div>
            </th>
            {children}
            <td
                className={`${totalColumn} border-b border-neutral-100 bg-white font-semibold text-neutral-950 tabular-nums`}
            >
                <Total amount={sum(line.amounts)} />
            </td>
        </tr>
    );
}

function TotalRow({ heading, amounts }: { heading: ReactNode; amounts: number[] }) {
    return (
        <tr className="text-neutral-950 *:h-9 *:border-b *:border-neutral-100 *:bg-white *:font-semibold *:tabular-nums">
            <th scope="row" className={`${nameColumn} truncate px-4 text-[13px] max-md:px-3`}>
                {heading}
            </th>
            {amounts.map((amount, month) => (
                <td key={months[month]} className="px-1.5 text-right">
                    <Total amount={amount} />
                </td>
            ))}
            <td className={totalColumn}>
                <Total amount={sum(amounts)} />
            </td>
        </tr>
    );
}

function Total({ amount }: { amount: number }) {
    if (amount === 0) return <span className="font-normal text-neutral-400">–</span>;

    return formatAmount(amount);
}
