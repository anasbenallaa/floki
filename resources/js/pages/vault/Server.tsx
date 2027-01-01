import { router, useForm } from '@inertiajs/react';
import { Badge, BlockStack, Button, Card, InlineStack, Text } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { ConfirmDialog } from '@/components/confirm-dialog';
import { DeleteServer } from '@/components/delete-server';
import { EditForm } from '@/components/edit-form';
import { Page } from '@/components/page';
import { type ServerAuthType, type ServerFormData, ServerFields } from '@/components/server-fields';
import { serversView } from '@/lib/vault';

interface AuditSession {
    id: number;
    remote_ip: string | null;
    status: string;
    failure_reason: string | null;
    started_at: string;
    ended_at: string | null;
    duration_seconds: number | null;
}

interface OpenedServer {
    id: number;
    name: string;
    tag: string | null;
    host: string;
    port: number;
    username: string;
    auth_type: ServerAuthType;
    has_password: boolean;
    has_private_key: boolean;
    has_passphrase: boolean;
    host_key_fingerprint: string | null;
    host_key_algorithm: string | null;
    host_key_pinned_at: string | null;
    last_connected_at: string | null;
    notes: string | null;
    sessions: AuditSession[];
}

export default function Server({ server, tags }: { server: OpenedServer; tags: string[] }) {
    const [deleting, setDeleting] = useState(false);
    const [resettingHostKey, setResettingHostKey] = useState(false);
    const [resetLoading, setResetLoading] = useState(false);

    const form = useForm<ServerFormData>({
        name: server.name,
        tag: server.tag ?? '',
        host: server.host,
        port: String(server.port),
        username: server.username,
        auth_type: server.auth_type,
        password: '',
        private_key: '',
        passphrase: '',
        clear_passphrase: false,
        notes: server.notes ?? '',
    });

    function save() {
        form.transform((data) => ({
            ...data,
            port: Number.parseInt(data.port, 10) || 22,
        }));
        form.patch(`/vault/servers/${server.id}`, {
            preserveScroll: true,
            onSuccess: () => {
                form.setData('password', '');
                form.setData('private_key', '');
                form.setData('passphrase', '');
                form.setData('clear_passphrase', false);
            },
        });
    }

    function resetHostKey() {
        setResetLoading(true);
        router.delete(`/vault/servers/${server.id}/host-key`, {
            preserveScroll: true,
            onFinish: () => {
                setResetLoading(false);
                setResettingHostKey(false);
            },
        });
    }

    return (
        <Page
            heading={server.name}
            inlineSize="small"
            backTo={serversView}
            primaryAction={{ label: 'Connect', href: `/vault/servers/${server.id}/terminal` }}
            secondaryActions={[{ label: 'Delete', tone: 'critical', onClick: () => setDeleting(true) }]}
        >
            <BlockStack gap="base">
                <Card heading="SSH server">
                    <EditForm form={form} onSave={save}>
                        <ServerFields
                            form={form}
                            tags={tags}
                            saved
                            hasPassword={server.has_password}
                            hasPrivateKey={server.has_private_key}
                            hasPassphrase={server.has_passphrase}
                        />
                    </EditForm>
                </Card>

                <Card
                    heading="Host key pinning"
                    description="The server's SSH host key is pinned on first connection (TOFU). Connections are refused if the key changes unexpectedly."
                >
                    {server.host_key_fingerprint ? (
                        <BlockStack gap="small-200">
                            <div className="rounded-lg border border-neutral-200 bg-neutral-50 px-3 py-2 font-mono text-xs break-all text-neutral-800">
                                {server.host_key_fingerprint}
                            </div>
                            <InlineStack gap="small-200" alignItems="center" justifyContent="space-between">
                                <Text color="subdued">
                                    {server.host_key_algorithm ?? 'SSH key'}
                                    {server.host_key_pinned_at
                                        ? ` · pinned ${new Date(server.host_key_pinned_at).toLocaleString()}`
                                        : ''}
                                </Text>
                                <Button tone="critical" variant="tertiary" onClick={() => setResettingHostKey(true)}>
                                    Reset host key
                                </Button>
                            </InlineStack>
                        </BlockStack>
                    ) : (
                        <Text color="subdued">
                            Not pinned yet. The fingerprint will be recorded automatically on your first terminal
                            connection.
                        </Text>
                    )}
                </Card>

                <Card heading="Recent terminal sessions" description="Audit log of connections to this server.">
                    {server.sessions.length === 0 ? (
                        <Text color="subdued">No terminal sessions recorded yet.</Text>
                    ) : (
                        <ul className="divide-y divide-neutral-100 text-[13px]">
                            {server.sessions.map((s) => (
                                <li key={s.id} className="flex flex-wrap items-center justify-between gap-2 py-2">
                                    <div className="min-w-0">
                                        <div className="flex items-center gap-2">
                                            <Badge tone={statusTone(s.status)}>{formatStatus(s.status)}</Badge>
                                            <span className="text-neutral-700">
                                                {new Date(s.started_at).toLocaleString()}
                                            </span>
                                        </div>
                                        {s.failure_reason && (
                                            <p className="mt-0.5 text-xs text-red-700">{s.failure_reason}</p>
                                        )}
                                    </div>
                                    <div className="text-right text-xs text-neutral-500">
                                        {s.duration_seconds != null && (
                                            <span>{formatDuration(s.duration_seconds)}</span>
                                        )}
                                        {s.remote_ip && <span className="ml-2 font-mono">{s.remote_ip}</span>}
                                    </div>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>
            </BlockStack>

            <DeleteServer server={server} open={deleting} onClose={() => setDeleting(false)} />
            <ConfirmDialog
                title="Reset pinned host key?"
                open={resettingHostKey}
                onClose={() => setResettingHostKey(false)}
                danger
                confirmLabel="Reset host key"
                loading={resetLoading}
                onConfirm={resetHostKey}
                message="Only reset this if you reinstalled or re-keyed the server. The next connection will pin the new host key."
            />
        </Page>
    );
}

function statusTone(status: string): 'success' | 'critical' | 'warning' | 'neutral' {
    if (status === 'connected' || status === 'closed') return 'success';
    if (status === 'host_key_mismatch' || status === 'failed') return 'critical';
    return 'neutral';
}

function formatStatus(status: string): string {
    switch (status) {
        case 'host_key_mismatch':
            return 'Host key mismatch';
        case 'connected':
            return 'Connected';
        case 'closed':
            return 'Closed';
        case 'failed':
            return 'Failed';
        default:
            return 'Connecting';
    }
}

function formatDuration(seconds: number): string {
    if (seconds < 60) return `${seconds}s`;
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    if (mins < 60) return `${mins}m ${secs}s`;
    const hrs = Math.floor(mins / 60);
    return `${hrs}h ${mins % 60}m`;
}
