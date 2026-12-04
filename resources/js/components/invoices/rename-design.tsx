import { useForm } from '@inertiajs/react';
import { Modal, TextField } from '@xco-agency/corex-ui';

import { Form } from '@/components/form';

interface Props {
    design: { id: number; name: string };
    open: boolean;
    onClose: () => void;
}

export function RenameDesign({ design, open, onClose }: Props) {
    const form = useForm({ name: design.name });

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function submit() {
        form.patch(`/settings/invoices/${design.id}`, {
            onSuccess: () => {
                form.setDefaults();
                onClose();
            },
        });
    }

    return (
        <Modal
            heading="Rename design"
            open={open}
            onClose={close}
            primaryAction={{ content: 'Rename', loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <TextField
                    label="Name"
                    value={form.data.name}
                    onChange={(name) => form.setData('name', name)}
                    error={form.errors.name}
                    maxLength={100}
                    autoComplete="off"
                />
            </Form>
        </Modal>
    );
}
