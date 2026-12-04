import { useCallback, useState } from 'react';

export function useWidth() {
    const [width, setWidth] = useState(0);

    const ref = useCallback((element: HTMLElement | null) => {
        if (!element) return;

        const observer = new ResizeObserver(() => setWidth(element.offsetWidth));
        observer.observe(element);

        return () => observer.disconnect();
    }, []);

    return [ref, width] as const;
}
