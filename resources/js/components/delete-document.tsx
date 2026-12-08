import { useForm } from '@inertiajs/react';

import { ConfirmDialog } from '@/components/confirm-dialog';

interface Props {
    document?: { id: number; title: string };
    path: string;
    onClose: () => void;
}

export function DeleteDocument({ document, path, onClose }: Props) {
    const form = useForm({});

    function submit() {
        if (document) {
            form.delete(`${path}/documents/${document.id}`, { preserveScroll: true, onSuccess: onClose });
        }
    }

    return (
        <ConfirmDialog
            title={`Delete ${document?.title ?? 'document'}?`}
            open={document !== undefined}
            onClose={onClose}
            danger
            confirmLabel="Delete"
            loading={form.processing}
            onConfirm={submit}
            message="The file is deleted too. This can't be undone."
        />
    );
}
