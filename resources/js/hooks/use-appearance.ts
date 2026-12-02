import { useSyncExternalStore } from 'react';

export type Appearance = 'light' | 'dark' | 'system';

const listeners = new Set<() => void>();

function storedAppearance(): Appearance {
    const appearance = localStorage.getItem('appearance');

    return appearance === 'light' || appearance === 'dark' ? appearance : 'system';
}

function applyAppearance() {
    const appearance = storedAppearance();
    const dark =
        appearance === 'dark' || (appearance === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches);

    document.documentElement.classList.toggle('dark', dark);
    document.documentElement.style.colorScheme = dark ? 'dark' : 'light';
}

function setAppearance(appearance: Appearance) {
    localStorage.setItem('appearance', appearance);
    applyAppearance();
    listeners.forEach((listener) => listener());
}

function subscribe(listener: () => void) {
    listeners.add(listener);

    return () => listeners.delete(listener);
}

export function followSystemAppearance() {
    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', applyAppearance);
}

export function useAppearance() {
    const appearance = useSyncExternalStore(subscribe, storedAppearance, () => 'system' as const);

    return { appearance, setAppearance };
}
