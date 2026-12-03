import { type ReactNode, useEffect, useRef } from 'react';

import { Form } from '@/components/form';
import { useSaveBar } from '@/components/save-bar';

interface Props {
    form: { isDirty: boolean; processing: boolean; errors: object; resetAndClearErrors: () => void };
    onSave: () => void;
    children: ReactNode;
}

/** A form without a button of its own: changing it brings up the save bar. */
export function EditForm({ form, onSave, children }: Props) {
    const container = useRef<HTMLDivElement>(null);

    useSaveBar(form.isDirty ? { saving: form.processing, onSave, onDiscard: () => form.resetAndClearErrors() } : null);

    // The save bar is at the top, so the field that's wrong may be anywhere on a long page...
    useEffect(() => {
        const fields = container.current!.querySelectorAll<HTMLElement & { error?: string }>('*');

        [...fields].find((field) => field.error)?.focus();
    }, [form.errors]);

    return (
        <div ref={container}>
            <Form processing={form.processing} onSubmit={() => form.isDirty && onSave()}>
                {children}
            </Form>
        </div>
    );
}
