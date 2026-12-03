import { usePage } from '@inertiajs/react';
import { Button } from '@xco-agency/corex-ui';
import { createContext, type ReactNode, useCallback, useContext, useEffect, useState } from 'react';

interface Changes {
    saving: boolean;
    onSave: () => void;
    onDiscard: () => void;
}

const SetChanges = createContext<(changes: Changes | null) => void>(() => {});

/** Shows the save bar for as long as there are changes. */
export function useSaveBar(changes: Changes | null) {
    const setChanges = useContext(SetChanges);

    useEffect(() => {
        if (!changes) return;

        setChanges(changes);

        return () => setChanges(null);
    }, [changes, setChanges]);
}

const shapes = {
    closed: 'h-9 -translate-y-12 rounded-[18px] opacity-0',
    changes: 'pointer-events-auto h-11 md:h-9 md:rounded-[18px] md:shadow-xl',
    toast: 'h-8.5 rounded-[18px] shadow-xl max-md:translate-y-13',
};

/** A pill at the top of the page that holds the unsaved changes, and turns into the toast once they're saved. */
export function SaveBar({ children }: { children: ReactNode }) {
    const { flash } = usePage();
    const [changes, setChanges] = useState<Changes | null>(null);
    const [toast, setToast] = useState({ message: '', open: false });
    const [unsaved, setUnsaved] = useState(false);
    const [changesRef, changesWidth] = useWidth();
    const [toastRef, toastWidth] = useWidth();
    const shown = toast.open ? 'toast' : changes ? 'changes' : 'closed';
    const width = { closed: 36, changes: changesWidth, toast: toastWidth }[shown];

    // New changes don't wait for the toast of the last ones...
    if (unsaved !== (changes !== null)) {
        setUnsaved(changes !== null);
        if (changes) setToast({ ...toast, open: false });
    }

    useEffect(() => {
        if (typeof flash.toast === 'string') setToast({ message: flash.toast, open: true });
    }, [flash]);

    useEffect(() => {
        if (!toast.open) return;

        const timer = setTimeout(() => setToast({ ...toast, open: false }), 3000);

        return () => clearTimeout(timer);
    }, [toast]);

    return (
        <SetChanges value={setChanges}>
            {/* The header of a Corex page is at 400, and covers the middle even when it's empty... */}
            <div className="p-partial-theme-admin-next-dark pointer-events-none z-401 flex justify-center max-md:fixed max-md:inset-x-0 max-md:top-0 md:sticky md:top-2 md:h-0">
                <span role="status" className="sr-only">
                    {shown === 'toast' && toast.message}
                    {shown === 'changes' && 'Unsaved changes'}
                </span>
                <div
                    style={{ width }}
                    className={`sidebar-motion relative shrink-0 overflow-hidden bg-neutral-950 text-[13px] text-[#eee] transition-[width,height,border-radius,box-shadow,opacity,translate] ${shapes[shown]}`}
                >
                    <Content ref={changesRef} shown={shown === 'changes'}>
                        <div className="flex items-center gap-1 max-md:w-screen max-md:px-3 md:pr-1 md:pl-3">
                            <span aria-hidden className="mr-auto md:pr-4">
                                Unsaved changes
                            </span>
                            <Button disabled={changes?.saving} onClick={() => changes?.onDiscard()}>
                                Discard
                            </Button>
                            <Button variant="primary" loading={changes?.saving} onClick={() => changes?.onSave()}>
                                Save
                            </Button>
                        </div>
                    </Content>
                    <Content ref={toastRef} shown={shown === 'toast'}>
                        <span aria-hidden className="px-3">
                            {toast.message}
                        </span>
                    </Content>
                </div>
            </div>
            {children}
        </SetChanges>
    );
}

interface ContentProps {
    ref: (element: HTMLElement | null) => void;
    shown: boolean;
    children: ReactNode;
}

/** Keeps its own width in the middle of the pill, which opens and closes around it. */
function Content({ ref, shown, children }: ContentProps) {
    return (
        <div
            ref={ref}
            inert={!shown}
            className={`absolute inset-y-0 left-1/2 flex w-max -translate-x-1/2 items-center whitespace-nowrap transition-opacity ${shown ? 'delay-100 duration-200' : 'opacity-0 duration-100'}`}
        >
            {children}
        </div>
    );
}

function useWidth() {
    const [width, setWidth] = useState(0);

    const ref = useCallback((element: HTMLElement | null) => {
        if (!element) return;

        const observer = new ResizeObserver(() => setWidth(element.offsetWidth));
        observer.observe(element);

        return () => observer.disconnect();
    }, []);

    return [ref, width] as const;
}
