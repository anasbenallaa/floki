import { router, useForm } from '@inertiajs/react';
import { Button, InlineStack, Link, Text } from '@xco-agency/corex-ui';

import { Form } from '@/components/form';

export default function VerifyEmail({ email }: { email: string }) {
    const form = useForm({});

    return (
        <Form processing={form.processing} onSubmit={() => form.post('/email/verification-notification')}>
            <Text>We sent a link to {email}.</Text>
            <Button type="submit" variant="primary" inlineSize="fill" loading={form.processing}>
                Resend verification email
            </Button>
            <InlineStack gap="base">
                <Link href="/settings/profile">Change email</Link>
                <Link onClick={() => router.post('/logout')}>Log out</Link>
            </InlineStack>
        </Form>
    );
}

VerifyEmail.layout = {
    title: 'Verify your email',
    description: 'Click the link we emailed you to finish setting up your account',
};
