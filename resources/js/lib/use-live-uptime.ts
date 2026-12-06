import { router, usePoll } from '@inertiajs/react';
import { useRef } from 'react';

import type { Uptime } from '@/lib/uptime';

const seconds = 1000;

/** Reloads the props of the monitors every few seconds, while the page is in sight. */
export function useLiveUptime(only: string[]) {
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

    // What the app last said may be wrong by now...
    function forget() {
        router.replaceProp('uptime', {
            monitors: [],
            problem: "This app isn't answering, so your server or your internet connection may be down.",
            checkedAt: '',
        } satisfies Uptime);

        return false;
    }

    usePoll(
        10 * seconds,
        {
            only,
            onCancelToken: ({ cancel }) => {
                // Browsers wait minutes for a server that's off...
                timer.current = setTimeout(() => {
                    cancel();
                    forget();
                }, 8 * seconds);
            },
            onNetworkError: forget,
            onHttpException: forget,
            onFinish: () => clearTimeout(timer.current),
        },
        { mode: 'rest', background: 'pause' },
    );
}
