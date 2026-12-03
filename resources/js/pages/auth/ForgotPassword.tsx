import { useForm } from '@inertiajs/react';
import { Button, EmailField, Link, Text } from '@xco-agency/corex-ui';

import { Form } from '@/components/form';

export default function ForgotPassword() {
    const form = useForm({ email: '' });

    return (
        <Form processing={form.processing} onSubmit={() => form.post('/forgot-password')}>
            <EmailField
                label="Email address"
                value={form.data.email}
                onChange={(email) => form.setData('email', email)}
                error={form.errors.email}
                autoComplete="username"
                required
            />
            <Button type="submit" variant="primary" inlineSize="fill" loading={form.processing}>
                Email password reset link
            </Button>
            <Text color="subdued">
                Or, return to <Link href="/login">log in</Link>
            </Text>
        </Form>
    );
}

ForgotPassword.layout = {
    title: 'Forgot password',
    description: 'Enter your email to receive a password reset link',
};
