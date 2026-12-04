import { useEffect, useEffectEvent, useLayoutEffect, useRef, useState } from 'react';

import { useWidth } from '@/lib/use-width';

const levels = [0.25, 0.5, 0.75, 1, 1.25, 1.5, 2, 3, 4];

const between = (min: number, value: number, max: number) => Math.min(Math.max(value, min), max);

interface Point {
    clientX: number;
    clientY: number;
}

/** Zooms a sheet in an area that scrolls. Until someone does, the sheet is as large as there's room. */
export function useZoom(sheetWidth: number, margin: number) {
    const [frame, width] = useWidth();
    const area = useRef<HTMLDivElement>(null);
    const sheet = useRef<HTMLDivElement>(null);
    const fixed = useRef<Point & { x: number; y: number }>(null);
    const [chosen, setChosen] = useState<number>();
    const zoom = chosen ?? Math.min(1, (width - 2 * margin) / sheetWidth);

    /** Remembers which part of the sheet is at the point, so it can stay there. */
    function fix({ clientX, clientY }: Point) {
        const { left, top, width, height } = sheet.current!.getBoundingClientRect();

        fixed.current = { clientX, clientY, x: (clientX - left) / width, y: (clientY - top) / height };
    }

    function choose(level?: number) {
        const { left, top, width, height } = area.current!.getBoundingClientRect();

        fix({ clientX: left + width / 2, clientY: top + height / 2 });
        setChosen(level);
    }

    useLayoutEffect(() => {
        if (!fixed.current) return;

        const { clientX, clientY, x, y } = fixed.current;
        const { left, top, width, height } = sheet.current!.getBoundingClientRect();

        fixed.current = null;
        area.current!.scrollBy({
            left: left + x * width - clientX,
            top: top + y * height - clientY,
            behavior: 'instant',
        });
    }, [zoom]);

    const zoomBy = useEffectEvent((factor: number, point: Point) => {
        fix(point);
        setChosen((chosen = zoom) => between(levels[0], chosen * factor, levels[levels.length - 1]));
    });

    useEffect(() => {
        const element = area.current!;
        let scale = 1;

        function scroll(event: WheelEvent) {
            if (!event.ctrlKey && !event.metaKey) return;

            event.preventDefault();
            zoomBy(Math.exp(between(-25, -event.deltaY, 25) / 100), event);
        }

        // Safari has events of its own for a pinch, which others send as scrolling with the control key...
        function startPinch(event: Event) {
            event.preventDefault();
            scale = 1;
        }

        function pinch(event: Event) {
            const gesture = event as Event & Point & { scale: number };

            event.preventDefault();
            zoomBy(gesture.scale / scale, gesture);
            scale = gesture.scale;
        }

        element.addEventListener('wheel', scroll, { passive: false });
        element.addEventListener('gesturestart', startPinch);
        element.addEventListener('gesturechange', pinch);

        return () => {
            element.removeEventListener('wheel', scroll);
            element.removeEventListener('gesturestart', startPinch);
            element.removeEventListener('gesturechange', pinch);
        };
    }, []);

    // Pinching can end a tiny bit next to a level...
    const larger = levels.find((level) => level > zoom + 0.01);
    const smaller = levels.findLast((level) => level < zoom - 0.01);

    return {
        /** For the element around the area, the area and the sheet. */
        refs: { frame, area, sheet },
        ready: width > 0,
        zoom,
        zoomIn: larger ? () => choose(larger) : undefined,
        zoomOut: smaller ? () => choose(smaller) : undefined,
        fit: () => choose(),
    };
}
