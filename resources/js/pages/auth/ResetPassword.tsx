import { useForm } from '@inertiajs/react';
import { Button, EmailField, PasswordField } from '@xco-agency/corex-ui';

import { Form } from '@/components/form';

interface Props {
    token: string;
    email: string;
}

export default function ResetPassword({ token, email }: Props) {
    const form = useForm({ token, email, password: '', password_confirmation: '' });

    return (
        <Form
            processing={form.processing}
            onSubmit={() =>
                form.post('/reset-password', { onError: () => form.reset('password', 'password_confirmation') })
            }
        >
            <EmailField
                label="Email address"
                value={form.data.email}
                error={form.errors.email}
                autoComplete="username"
                readOnly
            />
            <PasswordField
                label="New password"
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
                Reset password
            </Button>
        </Form>
    );
}

ResetPassword.layout = { title: 'Reset password', description: 'Enter your new password below' };
