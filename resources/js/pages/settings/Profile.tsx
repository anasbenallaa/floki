import { Form, Link, usePage } from '@inertiajs/react';

import { DeleteAccount } from '@/components/delete-account';
import { FormField } from '@/components/form-field';
import { SubmitButton } from '@/components/submit-button';
import { Alert, AlertAction, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { FieldGroup } from '@/components/ui/field';

export default function Profile() {
    const { user } = usePage().props.auth;

    return (
        <>
            {user?.email_verified_at === null && (
                <Alert>
                    <AlertTitle>Your email address is unverified</AlertTitle>
                    <AlertDescription>Verify it to use the dashboard.</AlertDescription>
                    <AlertAction>
                        <Link href="/email/verify" className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                            Verify
                        </Link>
                    </AlertAction>
                </Alert>
            )}
            <Card>
                <CardHeader>
                    <CardTitle>Profile</CardTitle>
                    <CardDescription>Update your name and email address.</CardDescription>
                </CardHeader>
                <CardContent>
                    <Form action="/settings/profile" method="patch" options={{ preserveScroll: true }}>
                        {({ errors, processing }) => (
                            <FieldGroup>
                                <FormField
                                    name="name"
                                    label="Name"
                                    error={errors.name}
                                    defaultValue={user?.name}
                                    autoComplete="name"
                                    required
                                />
                                <FormField
                                    name="email"
                                    type="email"
                                    label="Email address"
                                    error={errors.email}
                                    defaultValue={user?.email}
                                    autoComplete="username"
                                    required
                                />
                                <SubmitButton className="self-start" processing={processing}>
                                    Save
                                </SubmitButton>
                            </FieldGroup>
                        )}
                    </Form>
                </CardContent>
            </Card>
            <DeleteAccount />
        </>
    );
}

Profile.layout = { breadcrumbs: [{ title: 'Profile settings', href: '/settings/profile' }] };
