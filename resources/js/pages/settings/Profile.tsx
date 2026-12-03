import { useForm, usePage } from '@inertiajs/react';
import { Banner, BlockStack, Button, Card, EmailField, InlineStack, Link, Page, TextField } from '@xco-agency/corex-ui';

import { DeleteAccount } from '@/components/delete-account';
import { Form } from '@/components/form';
import { ProfilePhoto } from '@/components/profile-photo';

export default function Profile() {
    const { user } = usePage().props.auth;
    const form = useForm({ name: user?.name ?? '', email: user?.email ?? '' });

    return (
        <Page heading="Profile" inlineSize="small">
            <BlockStack gap="base">
                {user?.email_verified_at === null && (
                    <Banner heading="Your email address is unverified" tone="warning">
                        <Link href="/email/verify">Verify it</Link> to use the dashboard.
                    </Banner>
                )}
                {user && <ProfilePhoto user={user} />}
                <Card heading="Profile" description="Update your name and email address.">
                    <Form
                        processing={form.processing}
                        onSubmit={() => form.patch('/settings/profile', { preserveScroll: true })}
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
                        <InlineStack>
                            <Button type="submit" variant="primary" loading={form.processing}>
                                Save
                            </Button>
                        </InlineStack>
                    </Form>
                </Card>
                <DeleteAccount />
            </BlockStack>
        </Page>
    );
}
