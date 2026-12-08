import { useForm } from '@inertiajs/react';
import { Modal, TextField } from '@xco-agency/corex-ui';
import { useEffect } from 'react';

import { Form } from '@/components/form';

interface Props {
    open: boolean;
    onClose: () => void;
    heading: string;
    action: string;
    /** Where the name goes, with the method that sends it there. */
    url: string;
    method?: 'post' | 'patch';
    label: string;
    placeholder?: string;
    details?: string;
    initial?: string;
}

/** A modal that asks for a name, which is all that a client or a number needs. */
export function NameModal({
    open,
    onClose,
    heading,
    action,
    url,
    method = 'post',
    label,
    placeholder,
    details,
    initial = '',
}: Props) {
    const form = useForm({ name: initial });
    const complete = form.data.name.trim() !== '';

    useEffect(() => {
        if (open) form.setData('name', initial);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [open, initial]);

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function submit() {
        if (complete) form.submit(method, url, { onSuccess: close });
    }

    return (
        <Modal
            heading={heading}
            open={open}
            onClose={close}
            primaryAction={{ content: action, disabled: !complete, loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <TextField
                    label={label}
                    placeholder={placeholder}
                    details={details}
                    value={form.data.name}
                    onChange={(name) => form.setData('name', name)}
                    error={form.errors.name}
                    autoComplete="off"
                    required
                />
            </Form>
        </Modal>
    );
}
