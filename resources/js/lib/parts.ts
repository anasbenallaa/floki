import { type KeyboardEvent, type PointerEvent, useState } from 'react';

import type { Part } from '@/lib/uptime';

/**
 * Lets the pointer and the arrow keys pick one of the parts that fill an element from left to right, or whichever the
 * position means, from 0 to 1.
 */
export function usePickedPart(parts: unknown[], indexAt = (position: number) => Math.floor(position * parts.length)) {
    const [picked, setPicked] = useState<number>();
    const clear = () => setPicked(undefined);
    const pick = (index: number) => setPicked(Math.min(Math.max(index, 0), parts.length - 1));

    function point(event: PointerEvent<HTMLElement>) {
        const { left, width } = event.currentTarget.getBoundingClientRect();

        pick(indexAt((event.clientX - left) / width));
    }

    return {
        // Another period may have fewer parts...
        picked: picked !== undefined && picked < parts.length ? picked : undefined,
        picking: {
            role: 'group',
            tabIndex: 0,
            onPointerDown: point,
            onPointerMove: point,
            // After a tap, it stays until the next one...
            onPointerLeave: (event: PointerEvent) => event.pointerType === 'mouse' && clear(),
            onPointerCancel: clear,
            onBlur: clear,
            onKeyDown(event: KeyboardEvent) {
                const step = { ArrowLeft: -1, ArrowRight: 1 }[event.key];

                if (step) {
                    event.preventDefault();
                    pick((picked ?? parts.length) + step);
                }
            },
        },
    };
}

const time = new Intl.DateTimeFormat(undefined, { hour: 'numeric', minute: '2-digit' });
const dateAndTime = new Intl.DateTimeFormat(undefined, {
    month: 'short',
    day: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
});

export function partTime({ startsAt }: Part, length: number) {
    const start = new Date(startsAt);

    if (length <= 60) return time.format(start);

    return dateAndTime.formatRange(start, new Date(start.getTime() + length * 1000));
}
