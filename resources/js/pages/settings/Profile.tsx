import { useForm, usePage } from '@inertiajs/react';
import { Banner, BlockStack, Card, EmailField, Link, PasswordField, TextField } from '@xco-agency/corex-ui';

import { EditForm } from '@/components/edit-form';
import { Page } from '@/components/page';
import { ProfilePhoto } from '@/components/profile-photo';

export default function Profile() {
    const { user } = usePage().props.auth;
    const form = useForm({ name: user?.name ?? '', email: user?.email ?? '', current_password: '' });
    const emailChanged = form.data.email.trim().toLowerCase() !== user?.email;

    function save() {
        form.patch('/settings/profile', {
            preserveScroll: true,
            // Resetting any later, in onFinish, would leave the form with unsaved changes...
            onSuccess: () => form.reset('current_password'),
        });
    }

    return (
        <Page heading="Profile" inlineSize="small">
            <BlockStack gap="base">
                {user?.email_verified_at === null && (
                    <Banner heading="Your email address is unverified" tone="warning">
                        <Link href="/email/verify">Verify it</Link> to use the dashboard.
                    </Banner>
                )}
                {user && <ProfilePhoto user={user} />}
                <Card heading="Profile" tooltip="Update your name and email address.">
                    <EditForm form={form} onSave={save}>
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
                        {emailChanged && (
                            <PasswordField
                                label="Current password"
                                details="Confirm your password to change your email address."
                                value={form.data.current_password}
                                onChange={(password) => form.setData('current_password', password)}
                                error={form.errors.current_password}
                                autoComplete="current-password"
                                required
                            />
                        )}
                    </EditForm>
                </Card>
            </BlockStack>
        </Page>
    );
}
