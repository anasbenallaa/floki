import { useRef, useState } from 'react';

interface History<T> {
    past: T[];
    present: T;
    future: T[];
}

const limit = 100;

/** Keeps the earlier values, so changes can be undone. */
export function useHistory<T>(initial: T) {
    const [history, setHistory] = useState<History<T>>({ past: [], present: initial, future: [] });
    const last = useRef({ key: '', at: 0 });

    /** Quick changes with the same key, like those of a slider, are undone together. */
    function change(next: T, key = '') {
        const { past, present } = history;
        const continues = key !== '' && last.current.key === key && Date.now() - last.current.at < 1000;

        last.current = { key, at: Date.now() };
        if (next !== present) {
            setHistory({ past: continues ? past : [...past, present].slice(-limit), present: next, future: [] });
        }
    }

    function undo() {
        const { past, present, future } = history;
        if (past.length === 0) return;

        last.current.key = '';
        setHistory({ past: past.slice(0, -1), present: past[past.length - 1], future: [present, ...future] });
    }

    function redo() {
        const { past, present, future } = history;
        if (future.length === 0) return;

        last.current.key = '';
        setHistory({ past: [...past, present], present: future[0], future: future.slice(1) });
    }

    return {
        present: history.present,
        change,
        undo: history.past.length > 0 ? undo : undefined,
        redo: history.future.length > 0 ? redo : undefined,
    };
}
