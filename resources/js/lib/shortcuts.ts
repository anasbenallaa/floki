import { useEffect, useEffectEvent } from 'react';

const isApple = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.userAgent);

export const commandKey = isApple ? '⌘' : 'Ctrl';

export function useShortcut(key: string, onPress: () => void, { shift = false } = {}) {
    const press = useEffectEvent(onPress);

    useEffect(() => {
        function listen(event: KeyboardEvent) {
            if (event.defaultPrevented || event.shiftKey !== shift || event.altKey) return;

            if (event.key.toLowerCase() === key && (isApple ? event.metaKey : event.ctrlKey)) {
                event.preventDefault();
                press();
            }
        }

        document.addEventListener('keydown', listen);

        return () => document.removeEventListener('keydown', listen);
    }, [key, shift]);
}
