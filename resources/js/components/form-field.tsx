import type { ComponentProps, ReactNode } from 'react';

import { PasswordInput } from '@/components/password-input';
import { Field, FieldError, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

interface Props extends ComponentProps<typeof Input> {
    name: string;
    label: string;
    error?: string;
    /** Shown opposite the label, such as a link. */
    action?: ReactNode;
}

export function FormField({ name, label, error, action, type = 'text', ...props }: Props) {
    const control = {
        id: name,
        name,
        'aria-invalid': error ? true : undefined,
        'aria-describedby': error ? `${name}-error` : undefined,
        ...props,
    };

    return (
        <Field data-invalid={error ? true : undefined}>
            <div className="flex items-center justify-between">
                <FieldLabel htmlFor={name}>{label}</FieldLabel>
                {action}
            </div>
            {type === 'password' ? <PasswordInput {...control} /> : <Input type={type} {...control} />}
            <FieldError id={`${name}-error`}>{error}</FieldError>
        </Field>
    );
}
