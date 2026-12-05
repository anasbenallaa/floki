import type { InertiaFormProps } from '@inertiajs/react';
import { BlockStack, Button, InlineStack, PasswordField, TextField } from '@xco-agency/corex-ui';

import { CopyButton } from '@/components/copy-button';
import { CopyablePasswordField } from '@/components/copyable-password-field';

export interface LoginData {
    websites: string[];
    username: string;
    password: string;
    notes: string;
}

interface Props {
    form: InertiaFormProps<LoginData>;
    /** A saved login can be copied. */
    saved?: boolean;
}

export function LoginFields({ form, saved = false }: Props) {
    const { websites, username, password, notes } = form.data;

    function setWebsites(websites: string[]) {
        form.clearErrors();
        form.setData('websites', websites);
    }

    return (
        <>
            <BlockStack gap="small-200">
                {websites.map((website, index) => (
                    <TextField
                        key={index}
                        label="Website"
                        icon="key"
                        placeholder="example.com"
                        value={website}
                        onChange={(website) => form.setData('websites', websites.with(index, website))}
                        error={form.errors[`websites.${index}`]}
                        autoComplete="off"
                        required
                    >
                        {websites.length > 1 && (
                            <Button
                                slot="accessory"
                                variant="tertiary"
                                icon="x"
                                accessibilityLabel={`Remove ${website || 'website'}`}
                                onClick={() => setWebsites(websites.toSpliced(index, 1))}
                            />
                        )}
                    </TextField>
                ))}
                <InlineStack>
                    <Button icon="plus" onClick={() => setWebsites([...websites, ''])}>
                        Add website
                    </Button>
                </InlineStack>
            </BlockStack>
            <TextField
                label="Username or email (optional)"
                placeholder="name@example.com"
                value={username}
                onChange={(username) => form.setData('username', username)}
                error={form.errors.username}
                autoComplete="off"
            >
                {saved && <CopyButton slot="accessory" name="username" value={username} />}
            </TextField>
            {saved ? (
                <CopyablePasswordField
                    label="Password"
                    value={password}
                    onChange={(password) => form.setData('password', password)}
                    error={form.errors.password}
                    autoComplete="new-password"
                    required
                />
            ) : (
                <PasswordField
                    label="Password"
                    value={password}
                    onChange={(password) => form.setData('password', password)}
                    error={form.errors.password}
                    autoComplete="new-password"
                    required
                />
            )}
            <TextField
                label="Notes (optional)"
                details="Anything that helps you use this login."
                multiline={3}
                value={notes}
                onChange={(notes) => form.setData('notes', notes)}
                error={form.errors.notes}
            />
        </>
    );
}
