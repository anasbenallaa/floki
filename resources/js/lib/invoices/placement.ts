/** Where a block that's placed freely has its top left corner, in percent of the paper. */
export interface Spot {
    posX: number;
    posY: number;
}

const clamp = (value: number, min: number, max: number) => Math.min(Math.max(value, min), max);

const percent = (fraction: number) => Math.round(clamp(fraction * 100, 0, 100) * 100) / 100;

/** Where the frame of a block is on its paper right now, whatever the zoom is. */
export function measureSpot(frame: Element): Spot | undefined {
    const paper = frame.closest('[data-paper]');
    if (!paper) return;

    const { left, top, width, height } = paper.getBoundingClientRect();
    const box = frame.getBoundingClientRect();

    return { posX: percent((box.left - left) / width), posY: percent((box.top - top) / height) };
}

/** Where a block is held, and how large it is, in fractions of its paper, which stay the same when the zoom changes. */
export interface Grip {
    x: number;
    y: number;
    width: number;
    height: number;
}

export function gripOf(paper: DOMRect, box: DOMRect, pointer: { x: number; y: number }): Grip {
    return {
        x: (pointer.x - box.left) / paper.width,
        y: (pointer.y - box.top) / paper.height,
        width: box.width / paper.width,
        height: box.height / paper.height,
    };
}

/** The spot of a block that's held and moved to the pointer, which keeps the whole block on the paper. */
export function draggedSpot(paper: DOMRect, grip: Grip, pointer: { x: number; y: number }): Spot {
    const left = clamp((pointer.x - paper.left) / paper.width - grip.x, 0, Math.max(0, 1 - grip.width));
    const top = clamp((pointer.y - paper.top) / paper.height - grip.y, 0, Math.max(0, 1 - grip.height));

    return { posX: percent(left), posY: percent(top) };
}

/** Finds the frame that the canvas shows for a block. */
export function frameOf(id: string) {
    return document.querySelector(`[data-frame="${CSS.escape(id)}"]`) ?? undefined;
}
