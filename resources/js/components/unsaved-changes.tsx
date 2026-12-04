import type { PendingVisit } from '@inertiajs/core';
import { router } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';
import { useEffect, useEffectEvent, useRef, useState } from 'react';

interface Props {
    /** What has the changes, like "this design". */
    of: string;
    changed: boolean;
    /** Whether a visit to another page takes the changes along. */
    keeps?: (visit: PendingVisit) => boolean;
}

/** Asks before another page is opened, as that loses the changes. */
export function UnsavedChanges({ of, changed, keeps }: Props) {
    const [stopped, setStopped] = useState<PendingVisit>();
    const [asking, setAsking] = useState(false);
    const leaving = useRef(false);

    const ask = useEffectEvent((visit: PendingVisit) => {
        const stays = `${visit.url.pathname}/`.startsWith(`${location.pathname}/`);
        if (leaving.current || visit.prefetch || stays || keeps?.(visit)) return;

        setStopped(visit);
        setAsking(true);

        return false;
    });

    useEffect(() => {
        if (!changed) return;

        const warn = (event: BeforeUnloadEvent) => event.preventDefault();
        const stopAsking = router.on('before', ({ detail }) => ask(detail.visit));
        window.addEventListener('beforeunload', warn);

        return () => {
            stopAsking();
            window.removeEventListener('beforeunload', warn);
        };
    }, [changed]);

    function leave() {
        setAsking(false);
        leaving.current = true;
        router.visit(stopped!.url, stopped);
        leaving.current = false;
    }

    return (
        <Modal
            heading="Leave without saving?"
            open={asking}
            onClose={() => setAsking(false)}
            primaryAction={{ content: 'Leave', destructive: true, onAction: leave }}
            secondaryActions={[{ content: 'Keep editing', onAction: () => setAsking(false) }]}
        >
            <Text>The changes to {of} aren't saved yet, and leaving loses them.</Text>
        </Modal>
    );
}
