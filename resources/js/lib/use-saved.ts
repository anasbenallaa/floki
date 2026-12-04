import { useState } from 'react';

/** State that the browser keeps for the next visit. */
export function useSaved<T>(key: string, initial: T) {
    const [value, setValue] = useState<T>(() => {
        const saved = typeof window === 'undefined' ? null : localStorage.getItem(key);

        return saved === null ? initial : JSON.parse(saved);
    });

    function save(value: T) {
        localStorage.setItem(key, JSON.stringify(value));
        setValue(value);
    }

    return [value, save] as const;
}
