import { useEffect, useRef } from 'react';

/** Returns a ref for the field that has the focus once a dialog opens. */
export function useDialogFocus(open: boolean) {
    const field = useRef<HTMLElement>(null);

    useEffect(() => {
        if (!open) return;

        // The dialog can't have the focus before it's shown...
        const frame = requestAnimationFrame(() => field.current?.focus());

        return () => cancelAnimationFrame(frame);
    }, [open]);

    return field;
}
