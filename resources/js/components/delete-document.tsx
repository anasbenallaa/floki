import { useForm } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';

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
        <Modal
            heading={`Delete ${document?.title ?? 'document'}?`}
            open={document !== undefined}
            onClose={onClose}
            primaryAction={{ content: 'Delete', destructive: true, loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Text>The file is deleted too. This can't be undone.</Text>
        </Modal>
    );
}
