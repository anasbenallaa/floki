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

/** The spot of a box that has been moved on its paper, which keeps the whole box on the paper. */
export function movedSpot(paper: DOMRect, box: DOMRect, distance: { x: number; y: number }): Spot {
    const left = clamp(box.left - paper.left + distance.x, 0, Math.max(0, paper.width - box.width));
    const top = clamp(box.top - paper.top + distance.y, 0, Math.max(0, paper.height - box.height));

    return { posX: percent(left / paper.width), posY: percent(top / paper.height) };
}

/** Finds the frame that the canvas shows for a block. */
export function frameOf(id: string) {
    return document.querySelector(`[data-frame="${CSS.escape(id)}"]`) ?? undefined;
}
