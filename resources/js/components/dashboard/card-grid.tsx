import {
    type Announcements,
    closestCenter,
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
    rectSortingStrategy,
    SortableContext,
    sortableKeyboardCoordinates,
    useSortable,
} from '@dnd-kit/sortable';
import { Button, Icon, Menu } from '@xco-agency/corex-ui';
import { createContext, type HTMLAttributes, type ReactNode, use } from 'react';

import { type CardID, cardNames, type CardSize, cardSizes, cardSpans, type DashboardCard } from '@/lib/dashboard';

interface Arranging {
    card: DashboardCard;
    /** Picks the card up with the pointer, or with the keyboard. */
    handle: HTMLAttributes<HTMLElement> & { ref: (element: HTMLElement | null) => void };
    isDragging: boolean;
    onResize: (size: CardSize) => void;
    onHide: () => void;
}

/** Only cards that are being arranged have it. */
const ArrangingContext = createContext<Arranging | null>(null);

interface Props {
    cards: DashboardCard[];
    isArranging: boolean;
    onChange: (cards: DashboardCard[]) => void;
    children: (card: DashboardCard) => ReactNode;
}

/** Cards on a grid of 12 columns, which can be moved, resized and hidden while they're being arranged. */
export function CardGrid({ cards, isArranging, onChange, children }: Props) {
    const shown = cards.filter(({ hidden }) => !hidden);

    const sensors = useSensors(
        useSensor(MouseSensor, { activationConstraint: { distance: 4 } }),
        // A finger scrolls the page, unless it rests on a card first...
        useSensor(TouchSensor, { activationConstraint: { delay: 200, tolerance: 8 } }),
        useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
    );

    const name = (id: UniqueIdentifier) => cardNames[id as CardID].label;
    const announcements: Announcements = {
        onDragStart: ({ active }) => `Picked up ${name(active.id)}.`,
        onDragOver: ({ active, over }) =>
            over ? `${name(active.id)} is at the place of ${name(over.id)}.` : undefined,
        onDragEnd: ({ active }) => `Dropped ${name(active.id)}.`,
        onDragCancel: ({ active }) => `${name(active.id)} is back where it was.`,
    };

    // Hidden cards keep their place among the others, so they come back where they were...
    function drop({ active, over }: DragEndEvent) {
        const indexOf = (id: UniqueIdentifier) => cards.findIndex((card) => card.id === id);

        if (over && active.id !== over.id) onChange(arrayMove(cards, indexOf(active.id), indexOf(over.id)));
    }

    function change(id: CardID, changes: Partial<DashboardCard>) {
        onChange(cards.map((card) => (card.id === id ? { ...card, ...changes } : card)));
    }

    return (
        <DndContext
            sensors={sensors}
            collisionDetection={closestCenter}
            accessibility={{
                announcements,
                screenReaderInstructions: {
                    draggable: 'Press space to pick up the card, the arrow keys to move it, and space to drop it.',
                },
            }}
            onDragEnd={drop}
        >
            <SortableContext items={shown.map(({ id }) => id)} strategy={rectSortingStrategy}>
                <div className="@container">
                    <div className="grid grid-cols-12 gap-4">
                        {shown.map((card) => (
                            <SortableCard
                                key={card.id}
                                card={card}
                                isArranging={isArranging}
                                onResize={(size) => change(card.id, { size })}
                                onHide={() => change(card.id, { hidden: true })}
                            >
                                {children(card)}
                            </SortableCard>
                        ))}
                    </div>
                </div>
            </SortableContext>
        </DndContext>
    );
}

interface SortableCardProps extends Pick<Arranging, 'card' | 'onResize' | 'onHide'> {
    isArranging: boolean;
    children: ReactNode;
}

function SortableCard({ card, isArranging, onResize, onHide, children }: SortableCardProps) {
    const { attributes, listeners, setNodeRef, setActivatorNodeRef, transform, transition, isDragging } = useSortable({
        id: card.id,
        disabled: !isArranging,
    });

    const arranging = isArranging
        ? { card, handle: { ...attributes, ...listeners, ref: setActivatorNodeRef }, isDragging, onResize, onHide }
        : null;

    // The popovers of a card, like the chart of a number, go over the cards after it...
    return (
        <div
            ref={setNodeRef}
            style={{
                transform: transform ? `translate3d(${transform.x}px, ${transform.y}px, 0)` : undefined,
                transition,
            }}
            className={`relative col-span-12 has-[[aria-expanded=true]]:z-20 ${cardSpans[card.size]} ${isDragging ? 'z-30' : ''}`}
        >
            <ArrangingContext value={arranging}>{children}</ArrangingContext>
        </div>
    );
}

interface FrameProps {
    id: CardID;
    /** What the card is about, like the organization and the time. */
    description?: string;
    /** The page with all of it. */
    href?: string;
    /** Shows only what's in it, like the numbers at the top of the income page, until the cards are arranged. */
    plain?: boolean;
    children: ReactNode;
}

/** A card of the dashboard, with the buttons to arrange it while it's being arranged. */
export function CardFrame({ id, description, href, plain, children }: FrameProps) {
    const arranging = use(ArrangingContext);
    const { label } = cardNames[id];

    if (plain && !arranging) {
        return (
            <section aria-label={label} className="@container">
                {children}
            </section>
        );
    }

    return (
        <section
            aria-label={label}
            className={`@container relative flex h-full flex-col gap-4 rounded-xl bg-white p-4 shadow-[0_0_0_1px_#00000012,0_1px_2px_#0000000d] transition-shadow ${arranging ? 'outline-2 outline-offset-2 outline-neutral-300 outline-dashed' : ''} ${arranging?.isDragging ? 'shadow-[0_0_0_1px_#00000012,0_12px_40px_#00000026]' : ''}`}
        >
            {arranging && (
                <button
                    type="button"
                    {...arranging.handle}
                    aria-label={`Move ${label}`}
                    className="focus-ring absolute inset-0 z-10 cursor-grab touch-manipulation rounded-xl active:cursor-grabbing"
                />
            )}
            <header className="flex min-h-7 items-start gap-2">
                {arranging && (
                    <span aria-hidden className="mt-0.5">
                        <Icon source="drag-handle" color="subdued" />
                    </span>
                )}
                <div className="min-w-0 flex-1 text-[13px] leading-5">
                    <h2 className="truncate font-semibold text-neutral-950">{label}</h2>
                    {description && <p className="truncate text-neutral-500">{description}</p>}
                </div>
                {arranging ? (
                    <ArrangeButtons label={label} {...arranging} />
                ) : (
                    href && (
                        <Button
                            variant="tertiary"
                            icon="arrow-right"
                            href={href}
                            accessibilityLabel={`Open ${label}`}
                        />
                    )
                )}
            </header>
            <div
                inert={Boolean(arranging)}
                className={`flex min-h-0 flex-1 flex-col gap-4 ${arranging ? 'select-none' : ''}`}
            >
                {children}
            </div>
        </section>
    );
}

function ArrangeButtons({ label, card, onResize, onHide }: Arranging & { label: string }) {
    const menu = `card-size-${card.id}`;

    return (
        <div className="relative z-20 flex shrink-0 gap-1">
            <Button
                variant="tertiary"
                icon="arrows-out-horizontal"
                accessibilityLabel={`Size of ${label}`}
                commandFor={menu}
            />
            <Menu id={menu} accessibilityLabel={`Size of ${label}`}>
                {cardSizes.map(({ size, label }) => (
                    <Button key={size} icon={size === card.size ? 'check' : undefined} onClick={() => onResize(size)}>
                        {label}
                    </Button>
                ))}
            </Menu>
            <Button variant="tertiary" icon="hide" accessibilityLabel={`Hide ${label}`} onClick={onHide} />
        </div>
    );
}

/** Takes the place of what a card shows until it's loaded, as high as a chart. */
export function CardLoading() {
    return <div aria-hidden className="min-h-44 flex-1 animate-pulse rounded-lg bg-neutral-100" />;
}

/** Says why a card has nothing to show, with a way to change that. */
export function CardNote({ children }: { children: ReactNode }) {
    return (
        <div className="flex min-h-32 flex-1 items-center justify-center rounded-lg bg-neutral-50 p-4 text-center text-[13px] leading-5 text-neutral-500">
            <p>{children}</p>
        </div>
    );
}
