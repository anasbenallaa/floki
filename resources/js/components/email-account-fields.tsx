import { type InertiaFormProps } from '@inertiajs/react';
import { FormLayout, NumberField, PasswordField, Segment, Select, TextField } from '@xco-agency/corex-ui';

import { ConnectionTest } from '@/components/connection-test';
import { CopyButton } from '@/components/copy-button';
import { CopyablePasswordField } from '@/components/copyable-password-field';

export type EmailProvider = 'smtp' | 'resend' | 'brevo';
export type SMTPEncryption = 'starttls' | 'tls' | 'none';

export const emailProviders: { value: EmailProvider; label: string }[] = [
    { value: 'smtp', label: 'SMTP' },
    { value: 'resend', label: 'Resend' },
    { value: 'brevo', label: 'Brevo' },
];

const encryptions: { value: SMTPEncryption; label: string; port: string }[] = [
    { value: 'starttls', label: 'STARTTLS', port: '587' },
    { value: 'tls', label: 'SSL/TLS', port: '465' },
    { value: 'none', label: 'None', port: '25' },
];

export interface EmailAccountData {
    name: string;
    provider: EmailProvider;
    host: string;
    port: string;
    encryption: SMTPEncryption;
    username: string;
    password: string;
    api_key: string;
    domain: string;
    notes: string;
}

export const newEmailAccount: EmailAccountData = {
    name: '',
    provider: 'smtp',
    host: '',
    port: '587',
    encryption: 'starttls',
    username: '',
    password: '',
    api_key: '',
    domain: '',
    notes: '',
};

/** Whether the account has everything that its provider needs, to save it. */
export function isComplete({ name, provider, host, port, api_key, domain }: EmailAccountData) {
    if (name.trim() === '') return false;
    if (provider === 'smtp') return host.trim() !== '' && port.trim() !== '';
    if (provider === 'resend') return api_key !== '' && domain.trim() !== '';

    return api_key !== '';
}

/** The port goes as a number, and an empty one as nothing, for a provider that has none. */
export function toRequest(data: EmailAccountData) {
    return { ...data, port: data.port.trim() === '' ? null : Number(data.port) };
}

interface Props {
    form: InertiaFormProps<EmailAccountData>;
    /** A saved account can be copied. */
    saved?: boolean;
    /** For a page that has the test elsewhere, like in its card's header. */
    withoutConnectionTest?: boolean;
}

export function EmailAccountFields({ form, saved = false, withoutConnectionTest = false }: Props) {
    const { name, provider, host, port, encryption, username, password, api_key, domain, notes } = form.data;
    const secret = (label: string, field: 'password' | 'api_key', value: string, required: boolean) => {
        const props = {
            label,
            value,
            onChange: (secret: string) => form.setData(field, secret),
            error: form.errors[field],
            // Browsers shouldn't offer to save it as the password of this website...
            autoComplete: 'off',
            required,
        } as const;

        return saved ? (
            <CopyablePasswordField {...props} copyName={label.toLowerCase()} />
        ) : (
            <PasswordField {...props} />
        );
    };

    /** A port that came with the encryption follows it, while one the user wrote stays. */
    function encrypt(next: SMTPEncryption) {
        const isDefault = port.trim() === '' || encryptions.some((choice) => choice.port === port.trim());
        form.setData((data) => ({
            ...data,
            encryption: next,
            port: isDefault ? encryptions.find((choice) => choice.value === next)!.port : data.port,
        }));
    }

    return (
        <>
            <TextField
                label="Name"
                placeholder="Nexudev mail"
                value={name}
                onChange={(name) => form.setData('name', name)}
                error={form.errors.name}
                autoComplete="off"
                required
            />
            <Segment
                label="Provider"
                inlineSize="fill"
                options={emailProviders}
                value={provider}
                onChange={(provider) => form.setData('provider', provider)}
            />
            {provider === 'smtp' && (
                <>
                    <FormLayout.Group>
                        <TextField
                            label="Host"
                            placeholder="smtp.example.com"
                            value={host}
                            onChange={(host) => form.setData('host', host)}
                            error={form.errors.host}
                            autoComplete="off"
                            required
                        >
                            {saved && <CopyButton slot="accessory" name="host" value={host} />}
                        </TextField>
                        <NumberField
                            label="Port"
                            inputMode="numeric"
                            value={port}
                            onChange={(port) => form.setData('port', port)}
                            error={form.errors.port}
                            required
                        />
                    </FormLayout.Group>
                    <Select
                        label="Encryption"
                        options={encryptions.map(({ value, label, port }) => ({
                            value,
                            label: `${label} (port ${port})`,
                        }))}
                        value={encryption}
                        onChange={encrypt}
                        error={form.errors.encryption}
                    />
                    <TextField
                        label="Username (optional)"
                        value={username}
                        onChange={(username) => form.setData('username', username)}
                        error={form.errors.username}
                        autoComplete="off"
                    >
                        {saved && <CopyButton slot="accessory" name="username" value={username} />}
                    </TextField>
                    {secret('Password (optional)', 'password', password, false)}
                </>
            )}
            {provider !== 'smtp' && secret('API key', 'api_key', api_key, true)}
            {provider === 'resend' && (
                <TextField
                    label="Domain"
                    placeholder="example.com"
                    details="The domain verified with Resend, that the email is sent from."
                    value={domain}
                    onChange={(domain) => form.setData('domain', domain)}
                    error={form.errors.domain}
                    autoComplete="off"
                    required
                >
                    {saved && <CopyButton slot="accessory" name="domain" value={domain} />}
                </TextField>
            )}
            {!withoutConnectionTest && <EmailAccountConnectionTest data={form.data} />}
            <TextField
                label="Notes (optional)"
                details="Anything that helps you use this account, like the addresses it sends from."
                multiline={3}
                value={notes}
                onChange={(notes) => form.setData('notes', notes)}
                error={form.errors.notes}
            />
        </>
    );
}

/** Tries the account as it's written, before it's saved, without sending any email. */
export function EmailAccountConnectionTest({ data, inHeader }: { data: EmailAccountData; inHeader?: boolean }) {
    const { name: _name, notes: _notes, ...credentials } = toRequest(data);

    return <ConnectionTest url="/vault/email-accounts/connection" credentials={credentials} inHeader={inHeader} />;
}
