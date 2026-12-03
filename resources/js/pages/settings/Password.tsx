import { useForm } from '@inertiajs/react';
import { Button, Card, InlineStack, Page, PasswordField } from '@xco-agency/corex-ui';

import { Form } from '@/components/form';

export default function Password() {
    const form = useForm({ current_password: '', password: '', password_confirmation: '' });

    return (
        <Page heading="Password" inlineSize="small">
            <Card
                heading="Update password"
                description="Use a long, random password. Changing it logs you out on your other devices."
            >
                <Form
                    processing={form.processing}
                    onSubmit={() =>
                        form.put('/settings/password', { preserveScroll: true, onFinish: () => form.reset() })
                    }
                >
                    <PasswordField
                        label="Current password"
                        value={form.data.current_password}
                        onChange={(password) => form.setData('current_password', password)}
                        error={form.errors.current_password}
                        autoComplete="current-password"
                        required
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
                    <InlineStack>
                        <Button type="submit" variant="primary" loading={form.processing}>
                            Save
                        </Button>
                    </InlineStack>
                </Form>
            </Card>
        </Page>
    );
}
