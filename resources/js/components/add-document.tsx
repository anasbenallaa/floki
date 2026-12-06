import { useForm } from '@inertiajs/react';
import { DropZone, FormLayout, Modal, NumberField, Text, TextField } from '@xco-agency/corex-ui';
import { useMemo } from 'react';

import { ComboboxField } from '@/components/combobox-field';
import type { DocumentType } from '@/components/documents-card';
import { Form } from '@/components/form';
import { findIn } from '@/lib/search';

interface Props {
    types: DocumentType[];
    path: string;
    open: boolean;
    onClose: () => void;
}

export function AddDocument({ types, path, open, onClose }: Props) {
    const form = useForm({
        type: types[0].value,
        year: String(new Date().getFullYear()),
        title: '',
        file: null as File | null,
    });
    const findTypes = useMemo(() => findIn(types), [types]);

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function choose(file: File) {
        form.clearErrors('file');
        form.setData('file', file);
    }

    function submit() {
        form.post(`${path}/documents`, { preserveScroll: true, onSuccess: close });
    }

    return (
        <Modal
            heading="Add a document"
            open={open}
            onClose={close}
            primaryAction={{ content: 'Add', loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <FormLayout.Group>
                    <ComboboxField
                        label="Type"
                        find={findTypes}
                        value={form.data.type}
                        onChange={(type) => form.setData('type', type)}
                        error={form.errors.type}
                    />
                    <NumberField
                        label="Year"
                        inputMode="numeric"
                        value={form.data.year}
                        onChange={(year) => form.setData('year', year)}
                        error={form.errors.year}
                    />
                </FormLayout.Group>
                <TextField
                    label="Title (optional)"
                    details="Without one, the type is the title."
                    value={form.data.title}
                    onChange={(title) => form.setData('title', title)}
                    error={form.errors.title}
                    autoComplete="off"
                />
                <DropZone
                    label="File"
                    accept=".pdf,.jpg,.jpeg,.png,.webp"
                    onDrop={([file]) => file && choose(file)}
                    onDropRejected={() => form.setError('file', 'Choose a PDF, JPG, PNG or WebP file.')}
                    error={form.errors.file}
                />
                <Text color="subdued" aria-live="polite">
                    {form.data.file?.name ?? 'Up to 10 MB.'}
                </Text>
            </Form>
        </Modal>
    );
}
