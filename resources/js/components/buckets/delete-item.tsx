import { router } from '@inertiajs/react';
import { useState } from 'react';

import { ConfirmDialog } from '@/components/confirm-dialog';

export interface Deleting {
    kind: 'file' | 'folder';
    name: string;
    /** Where it's deleted, like /buckets/1/backups/files?path=photos/cat.jpg. */
    href: string;
}

export function DeleteItem({ item, onClose }: { item?: Deleting; onClose: () => void }) {
    const [processing, setProcessing] = useState(false);

    function submit() {
        if (!item) return;

        router.delete(item.href, {
            preserveScroll: true,
            // The folder starts over from its first page, and its infinite scroll with it.
            preserveState: 'errors',
            onStart: () => setProcessing(true),
            onFinish: () => setProcessing(false),
            onSuccess: onClose,
        });
    }

    return (
        <ConfirmDialog
            title={`Delete ${item?.name ?? 'this'}?`}
            open={item !== undefined}
            onClose={onClose}
            danger
            confirmLabel="Delete"
            loading={processing}
            onConfirm={submit}
            message={
                item?.kind === 'folder'
                    ? "Everything in the folder is deleted from the bucket. This can't be undone."
                    : "The file is deleted from the bucket. This can't be undone."
            }
        />
    );
}
