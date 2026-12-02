import { Form } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { SubmitButton } from '@/components/submit-button';
import { TextLink } from '@/components/text-link';
import { FieldDescription, FieldGroup } from '@/components/ui/field';

export default function Register() {
    return (
        <Form action="/register" method="post" resetOnError={['password', 'password_confirmation']}>
            {({ errors, processing }) => (
                <FieldGroup>
                    <FormField
                        name="name"
                        label="Name"
                        error={errors.name}
                        autoComplete="name"
                        placeholder="Full name"
                        autoFocus
                        required
                    />
                    <FormField
                        name="email"
                        type="email"
                        label="Email address"
                        error={errors.email}
                        autoComplete="username"
                        placeholder="email@example.com"
                        required
                    />
                    <FormField
                        name="password"
                        type="password"
                        label="Password"
                        error={errors.password}
                        autoComplete="new-password"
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
                        Create account
                    </SubmitButton>
                    <FieldDescription className="text-center">
                        Already have an account? <TextLink href="/login">Log in</TextLink>
                    </FieldDescription>
                </FieldGroup>
            )}
        </Form>
    );
}

Register.layout = { title: 'Create an account', description: 'Enter your details below to create your account' };
