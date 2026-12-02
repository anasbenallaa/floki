import { Form } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { SubmitButton } from '@/components/submit-button';
import { FieldGroup } from '@/components/ui/field';

interface Props {
    token: string;
    email: string;
}

export default function ResetPassword({ token, email }: Props) {
    return (
        <Form
            action="/reset-password"
            method="post"
            transform={(data) => ({ ...data, token })}
            resetOnError={['password', 'password_confirmation']}
        >
            {({ errors, processing }) => (
                <FieldGroup>
                    <FormField
                        name="email"
                        type="email"
                        label="Email address"
                        error={errors.email}
                        autoComplete="username"
                        defaultValue={email}
                        readOnly
                    />
                    <FormField
                        name="password"
                        type="password"
                        label="New password"
                        error={errors.password}
                        autoComplete="new-password"
                        autoFocus
                        required
                    />
                    <FormField
                        name="password_confirmation"
                        type="password"
                        label="Confirm password"
                        error={errors.password_confirmation}
                        autoComplete="new-password"
                        required
                    />
                    <SubmitButton size="lg" processing={processing}>
                        Reset password
                    </SubmitButton>
                </FieldGroup>
            )}
        </Form>
    );
}

ResetPassword.layout = { title: 'Reset password', description: 'Enter your new password below' };
