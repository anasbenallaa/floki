import { useForm } from '@inertiajs/react';
import { Card, PasswordField } from '@xco-agency/corex-ui';

import { EditForm } from '@/components/edit-form';
import { Page } from '@/components/page';

export default function Password() {
    const form = useForm({ current_password: '', password: '', password_confirmation: '' });

    function save() {
        form.put('/settings/password', {
            preserveScroll: true,
            // Resetting any later, in onFinish, would leave the form with unsaved changes...
            onSuccess: () => form.reset(),
            onError: () => form.reset(),
        });
    }

    return (
        <Page heading="Password" inlineSize="small">
            <Card
                heading="Update password"
                description="Use a long, random password. Changing it logs you out on your other devices."
            >
                <EditForm form={form} onSave={save}>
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
                </EditForm>
            </Card>
        </Page>
    );
}
