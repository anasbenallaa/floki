import {
    type Announcements,
    closestCorners,
    DndContext,
    type DragEndEvent,
    type DragOverEvent,
    DragOverlay,
    KeyboardCode,
    KeyboardSensor,
    MouseSensor,
    TouchSensor,
    type UniqueIdentifier,
    useDroppable,
    useSensor,
    useSensors,
} from '@dnd-kit/core';
import {
    SortableContext,
    sortableKeyboardCoordinates,
    useSortable,
    verticalListSortingStrategy,
} from '@dnd-kit/sortable';
import { Icon } from '@xco-agency/corex-ui';
import { type ReactNode, useEffect, useRef, useState } from 'react';

import { blocks } from '@/lib/invoices/blocks';
import { type Block, findBlock, type Layout, moveBlock, type Part, parts } from '@/lib/invoices/layout';

const headings: Record<Part, string> = { header: 'Header', body: 'Invoice', footer: 'Footer' };

interface Props {
    layout: Layout;
    selected?: string;
    /** Fills in the variables of a text. */
    fill: (text: string) => string;
    onSelect: (id: string) => void;
    onMove: (layout: Layout) => void;
    onToggle: (block: Block) => void;
    onRemove: (id: string) => void;
    onAdd: (part: Part, index: number, anchor: HTMLElement) => void;
}

export function BlocksPanel({ layout: saved, selected, fill, onSelect, onMove, onToggle, onRemove, onAdd }: Props) {
    // Until it's dropped, a block that's dragged to another part is only there in this panel...
    const [dragging, setDragging] = useState<{ id: string; layout: Layout }>();
    const layout = dragging?.layout ?? saved;
    const dragged = findBlock(layout, dragging?.id)?.block;

    const sensors = useSensors(
        useSensor(MouseSensor, { activationConstraint: { distance: 4 } }),
        // A touch that moves right away scrolls the list...
        useSensor(TouchSensor, { activationConstraint: { delay: 200, tolerance: 6 } }),
        // Enter selects the block...
        useSensor(KeyboardSensor, {
            coordinateGetter: sortableKeyboardCoordinates,
            keyboardCodes: {
                start: [KeyboardCode.Space],
                cancel: [KeyboardCode.Esc],
                end: [KeyboardCode.Space, KeyboardCode.Enter],
            },
        }),
    );

    /** Where the dragged block goes when it's over another one, or over a part. */
    function targetOf(over: UniqueIdentifier) {
        const part = parts.find((part) => part === over);
        if (part) return { part, index: layout[part].filter(({ id }) => id !== dragging?.id).length };

        return findBlock(layout, String(over));
    }

    function dragOver({ active, over }: DragOverEvent) {
        const id = String(active.id);
        const target = over && targetOf(over.id);

        // Within a part, the other rows make room by themselves...
        if (target && target.part !== findBlock(layout, id)?.part) {
            setDragging({ id, layout: moveBlock(layout, id, target.part, target.index) });
        }
    }

    function drop({ active, over }: DragEndEvent) {
        const target = over && targetOf(over.id);

        setDragging(undefined);
        onMove(target ? moveBlock(layout, String(active.id), target.part, target.index) : layout);
    }

    const name = (id: UniqueIdentifier) => {
        const block = findBlock(layout, String(id))?.block;

        return block ? `${blocks[block.type].label} ${summaryOf(block, fill)}` : headings[id as Part];
    };
    const announcements: Announcements = {
        onDragStart: ({ active }) => `Picked up ${name(active.id)}.`,
        onDragOver: ({ active, over }) => (over ? `${name(active.id)} is over ${name(over.id)}.` : undefined),
        onDragEnd: ({ active }) => `Dropped ${name(active.id)}.`,
        onDragCancel: ({ active }) => `${name(active.id)} is back where it was.`,
    };

    return (
        <DndContext
            sensors={sensors}
            collisionDetection={closestCorners}
            accessibility={{
                announcements,
                screenReaderInstructions: {
                    draggable: 'Press space to pick up the block, the arrow keys to move it, and space to drop it.',
                },
            }}
            onDragStart={({ active }) => setDragging({ id: String(active.id), layout: saved })}
            onDragOver={dragOver}
            onDragEnd={drop}
            onDragCancel={() => setDragging(undefined)}
        >
            {parts.map((part) => (
                <PartSection key={part} part={part} shown={layout[part]}>
                    {layout[part].map((block) => (
                        <SortableRow
                            key={block.id}
                            block={block}
                            summary={summaryOf(block, fill)}
                            selected={block.id === selected}
                            onSelect={() => onSelect(block.id)}
                            onToggle={() => onToggle(block)}
                            onRemove={() => onRemove(block.id)}
                        />
                    ))}
                    <button
                        type="button"
                        onClick={(event) => onAdd(part, layout[part].length, event.currentTarget)}
                        className="focus-ring flex h-9 w-full items-center gap-2 rounded-lg px-2 text-left text-[#005bd3] hover:bg-neutral-100"
                    >
                        <Icon source="plus-circle" tone="info" />
                        Add block
                    </button>
                </PartSection>
            ))}
            <DragOverlay>
                {dragged && (
                    <div className="flex h-9 items-center gap-2 rounded-lg bg-white px-2 shadow-lg ring-1 ring-black/10">
                        <RowContent block={dragged} summary={summaryOf(dragged, fill)} />
                    </div>
                )}
            </DragOverlay>
        </DndContext>
    );
}

function PartSection({ part, shown, children }: { part: Part; shown: Block[]; children: ReactNode }) {
    const { setNodeRef } = useDroppable({ id: part });

    return (
        <section ref={setNodeRef} aria-label={headings[part]} className="border-neutral-200 p-3 not-first:border-t">
            <h3 className="px-2 pb-1 leading-7 font-semibold text-neutral-950">{headings[part]}</h3>
            <SortableContext items={shown.map(({ id }) => id)} strategy={verticalListSortingStrategy}>
                {children}
            </SortableContext>
        </section>
    );
}

interface RowProps {
    block: Block;
    summary: string;
    selected: boolean;
    onSelect: () => void;
    onToggle: () => void;
    onRemove: () => void;
}

function SortableRow({ block, summary, selected, onSelect, onToggle, onRemove }: RowProps) {
    const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({ id: block.id });
    const row = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (selected) row.current?.scrollIntoView({ block: 'nearest' });
    }, [selected]);

    return (
        <div
            ref={(element) => {
                row.current = element;
                setNodeRef(element);
            }}
            style={{ transform: transform ? `translateY(${transform.y}px)` : undefined, transition }}
            className={`group/row relative flex h-9 items-center rounded-lg ${selected ? 'p-partial-theme-admin-next-dark bg-[#0053ff] text-white' : 'hover:bg-neutral-100'} ${isDragging ? 'opacity-0' : ''}`}
        >
            <button
                type="button"
                {...attributes}
                {...listeners}
                aria-current={selected || undefined}
                onClick={onSelect}
                className={`focus-ring flex h-full min-w-0 flex-1 cursor-pointer items-center gap-2 rounded-lg px-2 text-left ${block.hidden ? 'opacity-50' : ''}`}
            >
                <RowContent block={block} summary={summary} draggable />
            </button>
            <div
                className={`flex shrink-0 pr-1 opacity-0 group-focus-within/row:opacity-100 group-hover/row:opacity-100 ${block.hidden ? 'opacity-100' : ''} max-md:opacity-100`}
            >
                <RowButton label={`Remove ${blocks[block.type].label}`} onClick={onRemove}>
                    <Icon source="delete" tone={selected ? undefined : 'critical'} />
                </RowButton>
                <RowButton label={`${block.hidden ? 'Show' : 'Hide'} ${blocks[block.type].label}`} onClick={onToggle}>
                    <Icon source={block.hidden ? 'hide' : 'view'} />
                </RowButton>
            </div>
        </div>
    );
}

function RowContent({ block, summary, draggable = false }: { block: Block; summary: string; draggable?: boolean }) {
    const { icon, label } = blocks[block.type];

    return (
        <>
            <span className={`flex shrink-0 ${draggable ? 'group-hover/row:hidden' : ''}`}>
                <Icon source={icon} />
            </span>
            {draggable && (
                <span className="hidden shrink-0 group-hover/row:flex">
                    <Icon source="drag-handle" />
                </span>
            )}
            <span className="truncate">
                {label}
                {summary && <span className="italic opacity-70"> – {summary}</span>}
            </span>
        </>
    );
}

function RowButton({ label, onClick, children }: { label: string; onClick: () => void; children: ReactNode }) {
    return (
        <button
            type="button"
            aria-label={label}
            title={label}
            onClick={onClick}
            className="focus-ring flex size-7 items-center justify-center rounded-md hover:bg-black/10"
        >
            {children}
        </button>
    );
}

function summaryOf({ type, settings }: Block, fill: (text: string) => string) {
    if (type !== 'text') return '';

    return fill(`${settings.heading}\n${settings.text}`).trim().split('\n')[0];
}
