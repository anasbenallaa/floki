import { Form } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { SubmitButton } from '@/components/submit-button';
import { TextLink } from '@/components/text-link';
import { FieldDescription, FieldGroup } from '@/components/ui/field';

export default function ForgotPassword() {
    return (
        <Form action="/forgot-password" method="post">
            {({ errors, processing }) => (
                <FieldGroup>
                    <FormField
                        name="email"
                        type="email"
                        label="Email address"
                        error={errors.email}
                        autoComplete="username"
                        placeholder="email@example.com"
                        autoFocus
                        required
                    />
                    <SubmitButton size="lg" processing={processing}>
                        Email password reset link
                    </SubmitButton>
                    <FieldDescription className="text-center">
                        Or, return to <TextLink href="/login">log in</TextLink>
                    </FieldDescription>
                </FieldGroup>
            )}
        </Form>
    );
}

ForgotPassword.layout = {
    title: 'Forgot password',
    description: 'Enter your email to receive a password reset link',
};
