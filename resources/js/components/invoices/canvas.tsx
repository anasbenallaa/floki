import { Icon } from '@xco-agency/corex-ui';
import { type CSSProperties, type KeyboardEvent, type PointerEvent, type ReactNode, useEffect, useRef } from 'react';

import { InvoicePaper } from '@/components/invoices/invoice-paper';
import { ZoomBar } from '@/components/invoices/zoom-bar';
import { type BlockType, blocks, isPlaced, movable, paperSizes } from '@/lib/invoices/blocks';
import type { Invoice } from '@/lib/invoices/invoice';
import { type Block, findBlock, type Layout, type Part } from '@/lib/invoices/layout';
import { draggedSpot, gripOf, measureSpot, type Spot } from '@/lib/invoices/placement';
import type { InvoiceOrganization, VariableGroup } from '@/lib/invoices/variables';
import { useZoom } from '@/lib/use-zoom';

const margin = 32;

interface Props {
    layout: Layout;
    organization: InvoiceOrganization;
    invoice: Invoice;
    variables: VariableGroup[];
    selected?: string;
    onSelect: (id?: string) => void;
    onAdd: (part: Part, index: number, anchor: HTMLElement) => void;
    /** Puts a block somewhere on the paper, which takes it out of the flow of the blocks. */
    onPlace: (id: string, spot: Spot) => void;
}

/** How far the pointer goes before a press is a drag, and not a click that moves a bit. */
const dragDistance = 4;

/** The invoice, with blocks that can be selected, and signatures and stamps that can be dragged. */
export function Canvas({ layout, selected, onSelect, onAdd, onPlace, ...paper }: Props) {
    const { refs, ready, ...bar } = useZoom(paperSizes[String(layout.settings.size)].width, margin);
    const { zoom } = bar;

    // A block leaves its place in the tree once it's placed, which ends the press that moves it, so the
    // window listens, and the latest callback is the one that gets called...
    const place = useRef(onPlace);
    place.current = onPlace;

    function add(block: Block, after: number, anchor: HTMLElement) {
        const { part, index } = findBlock(layout, block.id)!;

        onAdd(part, index + after, anchor);
    }

    function drag(block: Block, event: PointerEvent, frame: HTMLElement) {
        const paperElement = frame.closest('[data-paper]');
        if (event.button !== 0 || !event.isPrimary || !paperElement) return;

        // Selecting the block can resize the canvas, so the paper is measured again at every move...
        const grip = gripOf(paperElement.getBoundingClientRect(), frame.getBoundingClientRect(), {
            x: event.clientX,
            y: event.clientY,
        });
        let moving = false;

        onSelect(block.id);

        function move({ clientX, clientY }: globalThis.PointerEvent) {
            if (!moving && Math.hypot(clientX - event.clientX, clientY - event.clientY) < dragDistance) return;

            if (!moving) {
                moving = true;
                document.body.style.cursor = 'grabbing';
                document.body.style.userSelect = 'none';
            }

            place.current(
                block.id,
                draggedSpot(paperElement!.getBoundingClientRect(), grip, { x: clientX, y: clientY }),
            );
        }

        function end() {
            window.removeEventListener('pointermove', move);
            window.removeEventListener('pointerup', end);
            window.removeEventListener('pointercancel', end);
            document.body.style.cursor = '';
            document.body.style.userSelect = '';
        }

        window.addEventListener('pointermove', move);
        window.addEventListener('pointerup', end);
        window.addEventListener('pointercancel', end);
    }

    function nudge(block: Block, frame: HTMLElement, step: { x: number; y: number }) {
        const { posX, posY } = isPlaced(block.settings) ? (block.settings as unknown as Spot) : measureSpot(frame)!;
        const clamp = (value: number) => Math.min(Math.max(value, 0), 100);

        onPlace(block.id, { posX: clamp(posX + step.x), posY: clamp(posY + step.y) });
    }

    return (
        <div
            ref={refs.frame}
            className="relative min-h-0 min-w-0 flex-1 overflow-hidden bg-[#f1f1f1] max-md:order-first md:rounded-xl"
        >
            <div
                ref={refs.area}
                onPointerDown={(event) => event.target === event.currentTarget && onSelect(undefined)}
                className="size-full overflow-auto overscroll-contain scroll-smooth motion-reduce:scroll-auto"
            >
                {ready && (
                    <div
                        style={{ padding: margin }}
                        className="pointer-events-none flex w-max min-w-full justify-center"
                    >
                        <div ref={refs.sheet} className="pointer-events-auto shadow-lg ring-1 ring-black/5">
                            <div style={{ zoom }}>
                                <InvoicePaper
                                    {...paper}
                                    layout={layout}
                                    frame={(block, content) => (
                                        <BlockFrame
                                            id={block.id}
                                            type={block.type}
                                            selected={block.id === selected}
                                            zoom={zoom}
                                            onSelect={() => onSelect(block.id)}
                                            onAdd={(after, anchor) => add(block, after, anchor)}
                                            onDrag={(event, frame) => drag(block, event, frame)}
                                            onNudge={(frame, step) => nudge(block, frame, step)}
                                        >
                                            {content ?? <Placeholder type={block.type} />}
                                        </BlockFrame>
                                    )}
                                />
                            </div>
                        </div>
                    </div>
                )}
            </div>
            {ready && <ZoomBar {...bar} />}
        </div>
    );
}

interface FrameProps {
    id: string;
    type: BlockType;
    selected: boolean;
    zoom: number;
    onSelect: () => void;
    /** Adds another block before this one with 0, or after it with 1. */
    onAdd: (after: number, anchor: HTMLElement) => void;
    /** Starts dragging the block, which only the ones that can be placed anywhere on the paper do. */
    onDrag: (event: PointerEvent, frame: HTMLElement) => void;
    /** Moves the block with the arrow keys, by a number of percent of the paper. */
    onNudge: (frame: HTMLElement, step: { x: number; y: number }) => void;
    children: ReactNode;
}

const arrows: Record<string, { x: number; y: number }> = {
    ArrowLeft: { x: -1, y: 0 },
    ArrowRight: { x: 1, y: 0 },
    ArrowUp: { x: 0, y: -1 },
    ArrowDown: { x: 0, y: 1 },
};

/** The blocks get larger with the paper, but what's around them doesn't. */
function BlockFrame({ id, type, selected, zoom, onSelect, onAdd, onDrag, onNudge, children }: FrameProps) {
    const { icon, label } = blocks[type];
    const isMovable = movable.includes(type);
    const frame = useRef<HTMLDivElement>(null);

    useEffect(() => {
        // A block that's clicked on the paper is already there, even when it's too large to fit...
        if (selected && !frame.current!.contains(document.activeElement)) {
            frame.current!.scrollIntoView({ block: 'nearest' });
        }
    }, [selected]);

    function nudgeWith(event: KeyboardEvent) {
        const step = arrows[event.key];
        if (!step || !selected) return;

        event.preventDefault();
        onNudge(frame.current!, { x: step.x * (event.shiftKey ? 5 : 0.5), y: step.y * (event.shiftKey ? 5 : 0.5) });
    }

    return (
        <div
            ref={frame}
            data-frame={id}
            style={{ '--inset': `${8 * zoom}px` } as CSSProperties}
            className={`group/frame relative scroll-mx-4 scroll-my-16 ${selected ? 'z-20' : 'hover:z-10'}`}
        >
            {children}
            <button
                type="button"
                aria-label={`Edit ${label}`}
                aria-pressed={selected}
                onClick={onSelect}
                onPointerDown={isMovable ? (event) => onDrag(event, frame.current!) : undefined}
                onKeyDown={isMovable ? (event) => nudgeWith(event) : undefined}
                style={{ outlineWidth: 2 / zoom, touchAction: isMovable ? 'none' : undefined }}
                className={`${isMovable ? 'cursor-grab' : 'cursor-pointer'} absolute -inset-2 rounded-xs outline-solid transition-[outline-color,background-color] duration-100 hover:outline-[#3b82f6] focus-visible:outline-[#3b82f6] ${selected ? 'bg-[#0053ff]/4 outline-[#3b82f6]' : 'outline-transparent'}`}
            />
            <div
                aria-hidden
                style={{ zoom: 1 / zoom }}
                className={`p-partial-theme-admin-next-dark pointer-events-none absolute bottom-full -left-(--inset) mb-(--inset) flex h-6 items-center gap-1 rounded-t-md bg-[#2563eb] pr-2 pl-1 font-sans text-[12px] font-medium whitespace-nowrap text-white ${selected ? '' : 'opacity-0 group-hover/frame:opacity-100'}`}
            >
                <Icon source={icon} />
                {label}
            </div>
            {selected &&
                [0, 1].map((after) => (
                    <button
                        key={after}
                        type="button"
                        aria-label={`Add a block ${after ? 'after' : 'before'} ${label}`}
                        style={{ zoom: 1 / zoom }}
                        onClick={(event) => onAdd(after, event.currentTarget)}
                        className={`p-partial-theme-admin-next-dark focus-ring absolute left-1/2 flex size-5 -translate-x-1/2 items-center justify-center rounded-full bg-[#2563eb] transition-transform hover:scale-120 ${after ? '-bottom-(--inset) translate-y-1/2' : '-top-(--inset) -translate-y-1/2'}`}
                    >
                        <Icon source="plus" size="small" />
                    </button>
                ))}
        </div>
    );
}

const missing: Partial<Record<BlockType, string>> = {
    logo: 'Add a logo in the settings of your organization.',
    signature: 'Draw your signature in the settings of your organization.',
    stamp: 'Add your stamp in the settings of your organization.',
    text: "There's nothing to show yet.",
};

function Placeholder({ type }: { type: BlockType }) {
    return (
        <div className="flex items-center gap-2 rounded-md border border-dashed border-neutral-300 bg-neutral-50 p-3 font-sans text-[12px] leading-4 text-neutral-500">
            <Icon source={blocks[type].icon} color="subdued" />
            {missing[type]}
        </div>
    );
}
