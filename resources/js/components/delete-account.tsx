import { Form } from '@inertiajs/react';

import { FormField } from '@/components/form-field';
import { SubmitButton } from '@/components/submit-button';
import {
    AlertDialog,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
    AlertDialogTrigger,
} from '@/components/ui/alert-dialog';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

export function DeleteAccount() {
    return (
        <Card>
            <CardHeader>
                <CardTitle>Delete account</CardTitle>
                <CardDescription>Permanently delete your account and all of its data.</CardDescription>
            </CardHeader>
            <CardContent>
                <AlertDialog>
                    <AlertDialogTrigger render={<Button variant="destructive" />}>Delete account</AlertDialogTrigger>
                    <AlertDialogContent>
                        <Form
                            action="/settings/profile"
                            method="delete"
                            options={{ preserveScroll: true }}
                            resetOnError
                            className="grid gap-4"
                        >
                            {({ errors, processing }) => (
                                <>
                                    <AlertDialogHeader>
                                        <AlertDialogTitle>Delete your account?</AlertDialogTitle>
                                        <AlertDialogDescription>
                                            This can't be undone. Enter your password to confirm.
                                        </AlertDialogDescription>
                                    </AlertDialogHeader>
                                    <FormField
                                        name="password"
                                        type="password"
                                        label="Password"
                                        error={errors.password}
                                        autoComplete="current-password"
                                        required
                                    />
                                    <AlertDialogFooter>
                                        <AlertDialogCancel>Cancel</AlertDialogCancel>
                                        <SubmitButton variant="destructive" processing={processing}>
                                            Delete account
                                        </SubmitButton>
                                    </AlertDialogFooter>
                                </>
                            )}
                        </Form>
                    </AlertDialogContent>
                </AlertDialog>
            </CardContent>
        </Card>
    );
}
