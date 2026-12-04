import { useForm } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';

interface Props {
    design: { id: number; name: string };
    open: boolean;
    onClose: () => void;
}

export function DeleteDesign({ design, open, onClose }: Props) {
    const form = useForm({});

    return (
        <Modal
            heading="Delete this design?"
            open={open}
            onClose={onClose}
            primaryAction={{
                content: 'Delete',
                destructive: true,
                loading: form.processing,
                onAction: () => form.delete(`/settings/invoices/${design.id}`),
            }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Text>{design.name} is deleted with all of its blocks. This can't be undone.</Text>
        </Modal>
    );
}
