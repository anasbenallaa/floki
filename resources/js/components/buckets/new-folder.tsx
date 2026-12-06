import { useForm } from '@inertiajs/react';
import { Modal, TextField } from '@xco-agency/corex-ui';

import { Form } from '@/components/form';
import { useDialogFocus } from '@/lib/use-dialog-focus';

interface Props {
    /** Where folders are made, like /buckets/1/backups/folders. */
    href: string;
    /** The folder that the new one goes in. */
    folder: string;
    open: boolean;
    onClose: () => void;
}

export function NewFolder({ href, folder, open, onClose }: Props) {
    const form = useForm({ folder, name: '' });
    const nameField = useDialogFocus(open);

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function submit() {
        form.transform((data) => ({ ...data, folder }));
        form.post(href, { onSuccess: close });
    }

    return (
        <Modal
            heading="New folder"
            open={open}
            onClose={close}
            primaryAction={{ content: 'Make folder', loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <TextField
                    ref={nameField}
                    label="Name"
                    value={form.data.name}
                    onChange={(name) => form.setData('name', name)}
                    error={form.errors.name}
                    maxLength={255}
                    autoComplete="off"
                    required
                />
            </Form>
        </Modal>
    );
}
