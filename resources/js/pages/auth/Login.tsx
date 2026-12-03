import { useForm } from '@inertiajs/react';
import { Button, Checkbox, EmailField, Link, PasswordField, Text } from '@xco-agency/corex-ui';

import { Form } from '@/components/form';
import { PasskeyLogin } from '@/components/passkey-login';

export default function Login() {
    const form = useForm({ email: '', password: '', remember: false });

    return (
        <Form
            processing={form.processing}
            onSubmit={() => form.post('/login', { onError: () => form.reset('password') })}
        >
            <EmailField
                label="Email address"
                value={form.data.email}
                onChange={(email) => form.setData('email', email)}
                error={form.errors.email}
                autoComplete="username webauthn"
                required
            />
            <PasswordField
                label="Password"
                value={form.data.password}
                onChange={(password) => form.setData('password', password)}
                error={form.errors.password}
                autoComplete="current-password"
                required
            />
            <Link href="/forgot-password">Forgot your password?</Link>
            <Checkbox
                label="Remember me"
                checked={form.data.remember}
                onChange={(remember) => form.setData('remember', remember)}
            />
            <Button type="submit" variant="primary" inlineSize="fill" loading={form.processing}>
                Log in
            </Button>
            <PasskeyLogin remember={form.data.remember} />
            <Text color="subdued">
                Don't have an account? <Link href="/register">Sign up</Link>
            </Text>
        </Form>
    );
}

Login.layout = { title: 'Log in to your account', description: 'Enter your email and password below to log in' };
