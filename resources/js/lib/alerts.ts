import { router, useHttp, usePage } from '@inertiajs/react';
import { useEffect, useEffectEvent } from 'react';

export interface Alert {
    id: number;
    category: string;
    title: string;
    description: string;
    read_at: string | null;
    created_at: string;
}

interface Unread {
    count: number;
    latest: Alert[];
}

const seconds = 1000;

/**
 * Shows new alerts on the page that's open, whichever it is.
 *
 * It isn't a poll of Inertia, which reloads the page after a deployment, and that would lose unsaved changes.
 */
export function useNewAlerts(onNew: () => void) {
    const unread = usePage().props.unreadAlerts;
    const http = useHttp<Record<string, never>, Unread>({});

    const update = useEffectEvent(({ count, latest: [latest] }: Unread) => {
        if (count === unread) return;

        const added = latest ? count - unread : 0;

        router.replace({
            props: (props) => ({ ...props, unreadAlerts: count }),
            flash: added > 0 ? { toast: added === 1 ? latest.title : `${latest.title}, and ${added - 1} more` } : {},
            preserveScroll: true,
            preserveState: true,
        });

        if (added > 0) onNew();
    });

    const check = useEffectEvent(async () => {
        if (document.hidden) return;

        try {
            update(await http.get('/alerts/unread'));
        } catch {
            // The next one may work...
        }
    });

    useEffect(() => {
        const run = () => void check();
        const timer = setInterval(run, 15 * seconds);
        document.addEventListener('visibilitychange', run);

        return () => {
            clearInterval(timer);
            document.removeEventListener('visibilitychange', run);
        };
    }, []);
}
