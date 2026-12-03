import { useForm } from '@inertiajs/react';
import { Button, EmailField, Link, PasswordField, Text, TextField } from '@xco-agency/corex-ui';

import { Form } from '@/components/form';

export default function Register() {
    const form = useForm({ name: '', email: '', password: '', password_confirmation: '' });

    return (
        <Form
            processing={form.processing}
            onSubmit={() => form.post('/register', { onError: () => form.reset('password', 'password_confirmation') })}
        >
            <TextField
                label="Name"
                value={form.data.name}
                onChange={(name) => form.setData('name', name)}
                error={form.errors.name}
                autoComplete="name"
                required
            />
            <EmailField
                label="Email address"
                value={form.data.email}
                onChange={(email) => form.setData('email', email)}
                error={form.errors.email}
                autoComplete="username"
                required
            />
            <PasswordField
                label="Password"
                value={form.data.password}
                onChange={(password) => form.setData('password', password)}
                error={form.errors.password}
                autoComplete="new-password"
                required
            />
            <PasswordField
                label="Confirm password"
                value={form.data.password_confirmation}
                onChange={(confirmation) => form.setData('password_confirmation', confirmation)}
                error={form.errors.password_confirmation}
                autoComplete="new-password"
                required
            />
            <Button type="submit" variant="primary" inlineSize="fill" loading={form.processing}>
                Create account
            </Button>
            <Text color="subdued">
                Already have an account? <Link href="/login">Log in</Link>
            </Text>
        </Form>
    );
}

Register.layout = { title: 'Create an account', description: 'Enter your details below to create your account' };
