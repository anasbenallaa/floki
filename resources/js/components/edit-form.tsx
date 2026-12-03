import type { ReactNode } from 'react';

import { Form } from '@/components/form';
import { useSaveBar } from '@/components/save-bar';

interface Props {
    form: { isDirty: boolean; processing: boolean; resetAndClearErrors: () => void };
    onSave: () => void;
    children: ReactNode;
}

/** A form without a button of its own: changing it brings up the save bar. */
export function EditForm({ form, onSave, children }: Props) {
    useSaveBar(form.isDirty ? { saving: form.processing, onSave, onDiscard: () => form.resetAndClearErrors() } : null);

    return (
        <Form processing={form.processing} onSubmit={() => form.isDirty && onSave()}>
            {children}
        </Form>
    );
}
