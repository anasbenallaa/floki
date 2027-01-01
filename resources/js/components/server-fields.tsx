import { type InertiaFormProps } from '@inertiajs/react';
import { Checkbox, PasswordField, Select, TextField } from '@xco-agency/corex-ui';

import { CopyButton } from '@/components/copy-button';
import { TagField } from '@/components/tag-field';

export type ServerAuthType = 'password' | 'private_key';

export interface ServerFormData {
    name: string;
    tag: string;
    host: string;
    port: string;
    username: string;
    auth_type: ServerAuthType;
    password: string;
    private_key: string;
    passphrase: string;
    clear_passphrase: boolean;
    notes: string;
}

interface Props {
    form: InertiaFormProps<ServerFormData>;
    tags: string[];
    saved?: boolean;
    hasPassword?: boolean;
    hasPrivateKey?: boolean;
    hasPassphrase?: boolean;
}

export function ServerFields({
    form,
    tags,
    saved = false,
    hasPassword = false,
    hasPrivateKey = false,
    hasPassphrase = false,
}: Props) {
    const { name, tag, host, port, username, auth_type, password, private_key, passphrase, clear_passphrase, notes } =
        form.data;

    return (
        <>
            <TextField
                label="Name"
                placeholder="Production VPS"
                value={name}
                onChange={(value) => form.setData('name', value)}
                error={form.errors.name}
                autoComplete="off"
                required
            />
            <TagField
                tags={tags}
                value={tag}
                onChange={(value) => form.setData('tag', value)}
                error={form.errors.tag}
            />
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                <div className="sm:col-span-2">
                    <TextField
                        label="Host / IP"
                        placeholder="203.0.113.10"
                        value={host}
                        onChange={(value) => form.setData('host', value)}
                        error={form.errors.host}
                        autoComplete="off"
                        required
                    >
                        {saved && <CopyButton slot="accessory" name="host" value={host} />}
                    </TextField>
                </div>
                <TextField
                    label="Port"
                    placeholder="22"
                    value={port}
                    onChange={(value) => form.setData('port', value)}
                    error={form.errors.port}
                    autoComplete="off"
                    required
                />
            </div>
            <TextField
                label="Username"
                placeholder="root"
                value={username}
                onChange={(value) => form.setData('username', value)}
                error={form.errors.username}
                autoComplete="off"
                required
            >
                {saved && <CopyButton slot="accessory" name="username" value={username} />}
            </TextField>
            <Select
                label="Authentication"
                options={[
                    { label: 'Password', value: 'password' },
                    { label: 'SSH private key', value: 'private_key' },
                ]}
                value={auth_type}
                onChange={(value) => form.setData('auth_type', value as ServerAuthType)}
                error={form.errors.auth_type}
            />
            {auth_type === 'password' ? (
                <PasswordField
                    label={saved ? 'New password (optional)' : 'Password'}
                    placeholder={saved && hasPassword ? '••••• saved — leave blank to keep existing' : undefined}
                    details={
                        saved && hasPassword
                            ? '••••• saved. Passwords are write-only and never shown again. Enter a new password to replace it.'
                            : 'Encrypted at rest and never shown again after saving.'
                    }
                    value={password}
                    onChange={(value) => form.setData('password', value)}
                    error={form.errors.password}
                    autoComplete="new-password"
                    required={!saved || !hasPassword}
                />
            ) : (
                <>
                    <TextField
                        label={saved ? 'New private key (optional)' : 'Private key (PEM / OpenSSH)'}
                        placeholder={
                            saved && hasPrivateKey
                                ? '••••• saved — leave blank to keep existing'
                                : '-----BEGIN OPENSSH PRIVATE KEY-----'
                        }
                        details={
                            saved && hasPrivateKey
                                ? '••••• saved. Private keys are write-only and never shown again. Paste a new key to replace it.'
                                : 'Encrypted at rest and never shown again after saving.'
                        }
                        multiline={4}
                        value={private_key}
                        onChange={(value) => form.setData('private_key', value)}
                        error={form.errors.private_key}
                        autoComplete="off"
                        required={!saved || !hasPrivateKey}
                    />
                    <PasswordField
                        label={saved ? 'New key passphrase (optional)' : 'Key passphrase (optional)'}
                        placeholder={
                            saved && hasPassphrase
                                ? '••••• saved — leave blank to keep existing'
                                : 'Only if key is encrypted'
                        }
                        details={
                            saved && hasPassphrase
                                ? '••••• saved. Leave blank to keep existing, or enter a new passphrase to replace it.'
                                : 'Optional passphrase if your private key is encrypted.'
                        }
                        value={passphrase}
                        onChange={(value) => {
                            form.setData('passphrase', value);
                            if (value !== '' && clear_passphrase) form.setData('clear_passphrase', false);
                        }}
                        error={form.errors.passphrase}
                        autoComplete="new-password"
                    />
                    {saved && hasPassphrase && (
                        <Checkbox
                            label="Remove saved passphrase"
                            checked={clear_passphrase}
                            onChange={(checked) => {
                                form.setData('clear_passphrase', checked);
                                if (checked) form.setData('passphrase', '');
                            }}
                        />
                    )}
                </>
            )}
            <TextField
                label="Notes (optional)"
                details="Operational notes for this server (region, provider, services)."
                multiline={3}
                value={notes}
                onChange={(value) => form.setData('notes', value)}
                error={form.errors.notes}
            />
        </>
    );
}
