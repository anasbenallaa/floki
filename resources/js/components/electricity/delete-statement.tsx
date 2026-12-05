import { useForm } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';

import { type ElectricityStatement, monthLabel } from '@/lib/electricity';

interface Props {
    statement: ElectricityStatement;
    open: boolean;
    onClose: () => void;
}

export function DeleteElectricityStatement({ statement, open, onClose }: Props) {
    const form = useForm<{ status?: string }>({});

    return (
        <Modal
            heading={`Delete the receipt of ${monthLabel(statement)}?`}
            open={open}
            onClose={onClose}
            primaryAction={{
                content: 'Delete',
                destructive: true,
                loading: form.processing,
                onAction: () => form.delete(`/electricity/${statement.id}`, { preserveScroll: true }),
            }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <div className="flex flex-col gap-2">
                <Text>The reading and its receipt are deleted. This can't be undone.</Text>
                {form.errors.status && <p className="text-red-700">{form.errors.status}</p>}
            </div>
        </Modal>
    );
}
