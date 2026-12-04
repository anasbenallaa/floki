import type { PendingVisit } from '@inertiajs/core';
import { router } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';
import { useEffect, useRef, useState } from 'react';

import type { Layout } from '@/lib/invoices/layout';

interface Props {
    /** The changed layout, as long as it isn't saved. */
    layout: Layout | null;
}

/** Asks before another page is opened, as that loses the changes. */
export function UnsavedChanges({ layout }: Props) {
    const [stopped, setStopped] = useState<PendingVisit>();
    const [asking, setAsking] = useState(false);
    const leaving = useRef(false);

    useEffect(() => {
        if (!layout) return;

        const warn = (event: BeforeUnloadEvent) => event.preventDefault();
        const ask = router.on('before', ({ detail: { visit } }) => {
            const stays = `${visit.url.pathname}/`.startsWith(`${location.pathname}/`);
            // A copy of the design has the changes as well...
            const copies = 'layout' in visit.data && visit.data.layout === layout;
            if (leaving.current || visit.prefetch || stays || copies) return;

            setStopped(visit);
            setAsking(true);

            return false;
        });
        window.addEventListener('beforeunload', warn);

        return () => {
            ask();
            window.removeEventListener('beforeunload', warn);
        };
    }, [layout]);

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
            <Text>The changes to this design aren't saved yet, and leaving loses them.</Text>
        </Modal>
    );
}
