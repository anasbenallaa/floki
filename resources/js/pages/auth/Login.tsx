import { Form } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { SubmitButton } from '@/components/submit-button';
import { TextLink } from '@/components/text-link';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldDescription, FieldGroup, FieldLabel } from '@/components/ui/field';

export default function Login() {
    return (
        <Form action="/login" method="post" resetOnError={['password']}>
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
                    <FormField
                        name="password"
                        type="password"
                        label="Password"
                        error={errors.password}
                        action={<TextLink href="/forgot-password">Forgot your password?</TextLink>}
                        autoComplete="current-password"
                        required
                    />
                    <Field orientation="horizontal">
                        <Checkbox id="remember" name="remember" />
                        <FieldLabel htmlFor="remember">Remember me</FieldLabel>
                    </Field>
                    <SubmitButton size="lg" processing={processing}>
                        Log in
                    </SubmitButton>
                    <FieldDescription className="text-center">
                        Don't have an account? <TextLink href="/register">Sign up</TextLink>
                    </FieldDescription>
                </FieldGroup>
            )}
        </Form>
    );
}

Login.layout = { title: 'Log in to your account', description: 'Enter your email and password below to log in' };
