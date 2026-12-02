import { Form } from '@inertiajs/react';

import { SubmitButton } from '@/components/submit-button';
import { TextLink } from '@/components/text-link';
import { FieldDescription, FieldGroup } from '@/components/ui/field';

export default function VerifyEmail({ email }: { email: string }) {
    return (
        <Form action="/email/verification-notification" method="post">
            {({ processing }) => (
                <FieldGroup>
                    <p className="text-center">
                        We sent a link to <strong className="font-medium">{email}</strong>.
                    </p>
                    <SubmitButton size="lg" processing={processing}>
                        Resend verification email
                    </SubmitButton>
                    <FieldDescription className="flex justify-center gap-4">
                        <TextLink href="/settings/profile">Change email</TextLink>
                        <TextLink href="/logout" method="post" as="button">
                            Log out
                        </TextLink>
                    </FieldDescription>
                </FieldGroup>
            )}
        </Form>
    );
}

VerifyEmail.layout = {
    title: 'Verify your email',
    description: 'Click the link we emailed you to finish setting up your account',
};
