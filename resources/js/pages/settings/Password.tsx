import { Form } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { SubmitButton } from '@/components/submit-button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { FieldGroup } from '@/components/ui/field';

export default function Password() {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Update password</CardTitle>
                <CardDescription>
                    Use a long, random password. Changing it logs you out on your other devices.
                </CardDescription>
            </CardHeader>
            <CardContent>
                <Form
                    action="/settings/password"
                    method="put"
                    options={{ preserveScroll: true }}
                    resetOnError
                    resetOnSuccess
                >
                    {({ errors, processing }) => (
                        <FieldGroup>
                            <FormField
                                name="current_password"
                                type="password"
                                label="Current password"
                                error={errors.current_password}
                                autoComplete="current-password"
                                required
                            />
                            <FormField
                                name="password"
                                type="password"
                                label="New password"
                                error={errors.password}
                                autoComplete="new-password"
                                required
                            />
                            <FormField
                                name="password_confirmation"
                                type="password"
                                label="Confirm password"
                                error={errors.password_confirmation}
                                autoComplete="new-password"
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
    );
}

Password.layout = { breadcrumbs: [{ title: 'Password settings', href: '/settings/password' }] };
