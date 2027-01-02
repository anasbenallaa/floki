import { router, useForm } from '@inertiajs/react';
import {
    Badge,
    Banner,
    BlockStack,
    Button,
    Card,
    Checkbox,
    EmptyState,
    InlineStack,
    Modal,
    PasswordField,
    SearchField,
    Select,
    Table,
    Text,
    TextField,
} from '@xco-agency/corex-ui';
import { useState } from 'react';

import { useConfirm, visit } from '@/components/confirm-dialog';
import { Form } from '@/components/form';
import { Page } from '@/components/page';
import { hasWords } from '@/lib/search';

interface ListedMcpServer {
    id: number;
    name: string;
    url: string;
    auth_header: string;
    has_token: boolean;
    description: string;
    enabled: boolean;
    server_id: number | null;
    linked_server_name: string | null;
    last_tested: string | null;
    last_test_ok: boolean | null;
    last_test_error: string | null;
    last_tool_count: number | null;
}

interface VaultServerOption {
    id: number;
    name: string;
    host: string;
}

interface ListedAudit {
    id: number;
    server_name: string;
    tool_name: string;
    access: string;
    status: string;
    error_message: string | null;
    duration_ms: number | null;
    when: string;
}

interface Props {
    mcpServers: ListedMcpServer[];
    vaultServers: VaultServerOption[];
    auditLogs: ListedAudit[];
}

interface TestResult {
    ok: boolean;
    message: string;
    tool_count?: number;
}

function xsrfToken() {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : '';
}

export default function McpServers({ mcpServers, vaultServers, auditLogs }: Props) {
    const [search, setSearch] = useState('');
    const [adding, setAdding] = useState(false);
    const [editing, setEditing] = useState<ListedMcpServer | null>(null);
    const [testingId, setTestingId] = useState<number | null>(null);
    const [testResults, setTestResults] = useState<Record<number, TestResult>>({});
    const confirm = useConfirm();

    const found = mcpServers.filter((s) =>
        hasWords(search, [s.name, s.url, s.description, s.linked_server_name ?? '']),
    );

    async function testServer(server: ListedMcpServer) {
        setTestingId(server.id);
        try {
            const response = await fetch(`/settings/mcp-servers/${server.id}/test`, {
                method: 'POST',
                credentials: 'same-origin',
                headers: {
                    Accept: 'application/json',
                    'X-Requested-With': 'XMLHttpRequest',
                    'X-XSRF-TOKEN': xsrfToken(),
                },
            });
            const data = (await response.json()) as TestResult;
            setTestResults((prev) => ({ ...prev, [server.id]: data }));
            router.reload({ only: ['mcpServers'] });
        } catch {
            setTestResults((prev) => ({
                ...prev,
                [server.id]: { ok: false, message: "The connection test couldn't be run." },
            }));
        } finally {
            setTestingId(null);
        }
    }

    function remove(server: ListedMcpServer) {
        confirm({
            title: `Remove ${server.name}?`,
            message: 'Floki AI will no longer be able to inspect or manage this MCP server.',
            danger: true,
            confirmLabel: 'Remove',
            onConfirm: () => visit((callbacks) => router.delete(`/settings/mcp-servers/${server.id}`, callbacks)),
        });
    }

    return (
        <Page
            heading="MCP servers"
            inlineSize="small"
            primaryAction={{ label: 'Add MCP server', onClick: () => setAdding(true) }}
        >
            <Card heading="Connected MCP servers">
                <BlockStack gap="base">
                    <Text color="subdued">
                        Connect remote MCP endpoints such as your Coolify instances. Floki AI discovers servers on
                        demand by their short name, runs read-only calls directly, and asks for your confirmation before
                        any write or deploy action.
                    </Text>
                    {mcpServers.length === 0 ? (
                        <EmptyState
                            heading="No MCP servers yet"
                            action={<Button onClick={() => setAdding(true)}>Add MCP server</Button>}
                        >
                            Add a Coolify or other Streamable HTTP MCP endpoint with an encrypted Bearer token.
                        </EmptyState>
                    ) : (
                        <BlockStack gap="small">
                            <SearchField
                                label="Search MCP servers"
                                labelAccessibilityVisibility="exclusive"
                                placeholder="Filter by name, URL, or linked server"
                                value={search}
                                onChange={setSearch}
                            />
                            {found.length === 0 ? (
                                <EmptyState heading="No matching MCP servers">
                                    Try another name, URL, or description.
                                </EmptyState>
                            ) : (
                                <BlockStack gap="small">
                                    {found.map((server) => {
                                        const live = testResults[server.id];
                                        return (
                                            <div key={server.id} className="rounded-xl border border-neutral-200 p-3">
                                                <BlockStack gap="small">
                                                    <div className="flex flex-wrap items-start justify-between gap-2">
                                                        <div className="min-w-0 flex-1">
                                                            <div className="flex flex-wrap items-center gap-1.5">
                                                                <span className="font-mono text-sm font-semibold text-neutral-950">
                                                                    {server.name}
                                                                </span>
                                                                <Badge tone={server.enabled ? 'success' : 'neutral'}>
                                                                    {server.enabled ? 'Enabled' : 'Disabled'}
                                                                </Badge>
                                                                {server.has_token && (
                                                                    <Badge tone="neutral">Token saved</Badge>
                                                                )}
                                                                {server.linked_server_name && (
                                                                    <Badge>{server.linked_server_name}</Badge>
                                                                )}
                                                                {server.last_test_ok === true &&
                                                                    server.last_tool_count !== null && (
                                                                        <Badge tone="success">
                                                                            {server.last_tool_count} tools
                                                                        </Badge>
                                                                    )}
                                                                {server.last_test_ok === false && (
                                                                    <Badge tone="critical">Test failed</Badge>
                                                                )}
                                                            </div>
                                                            <p className="mt-0.5 truncate font-mono text-xs text-neutral-500">
                                                                {server.url}
                                                            </p>
                                                            {server.description && (
                                                                <p className="mt-1 text-xs text-neutral-700">
                                                                    {server.description}
                                                                </p>
                                                            )}
                                                            {server.last_tested && (
                                                                <p className="mt-1 text-xs text-neutral-500">
                                                                    Last tested {server.last_tested}
                                                                    {server.last_test_error
                                                                        ? ` — ${server.last_test_error}`
                                                                        : ''}
                                                                </p>
                                                            )}
                                                        </div>
                                                        <InlineStack gap="small">
                                                            <Button
                                                                variant="secondary"
                                                                loading={testingId === server.id}
                                                                onClick={() => void testServer(server)}
                                                            >
                                                                Test
                                                            </Button>
                                                            <Button
                                                                variant="tertiary"
                                                                onClick={() => setEditing(server)}
                                                            >
                                                                Edit
                                                            </Button>
                                                            <Button
                                                                variant="tertiary"
                                                                tone="critical"
                                                                onClick={() => remove(server)}
                                                            >
                                                                Delete
                                                            </Button>
                                                        </InlineStack>
                                                    </div>
                                                    {live && (
                                                        <Banner tone={live.ok ? 'success' : 'critical'}>
                                                            {live.message}
                                                        </Banner>
                                                    )}
                                                </BlockStack>
                                            </div>
                                        );
                                    })}
                                </BlockStack>
                            )}
                        </BlockStack>
                    )}
                </BlockStack>
            </Card>

            {auditLogs.length > 0 && (
                <Card heading="Recent MCP activity">
                    <Table>
                        <Table.HeaderRow>
                            <Table.HeaderCell listSlot="primary">Server / Tool</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Access</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Status</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">When</Table.HeaderCell>
                        </Table.HeaderRow>
                        <Table.Body>
                            {auditLogs.map((entry) => (
                                <Table.Row key={entry.id}>
                                    <Table.Cell>
                                        <span className="font-mono text-xs">
                                            {entry.server_name}/{entry.tool_name}
                                        </span>
                                    </Table.Cell>
                                    <Table.Cell>
                                        <Badge tone={entry.access === 'write' ? 'warning' : 'neutral'}>
                                            {entry.access}
                                        </Badge>
                                    </Table.Cell>
                                    <Table.Cell>
                                        <Badge
                                            tone={
                                                entry.status === 'ok' || entry.status === 'confirmed'
                                                    ? 'success'
                                                    : entry.status === 'error'
                                                      ? 'critical'
                                                      : 'neutral'
                                            }
                                        >
                                            {entry.status}
                                        </Badge>
                                    </Table.Cell>
                                    <Table.Cell>{entry.when}</Table.Cell>
                                </Table.Row>
                            ))}
                        </Table.Body>
                    </Table>
                </Card>
            )}

            <McpServerModal open={adding} onClose={() => setAdding(false)} vaultServers={vaultServers} />
            {editing && (
                <McpServerModal
                    key={editing.id}
                    open
                    server={editing}
                    onClose={() => setEditing(null)}
                    vaultServers={vaultServers}
                />
            )}
        </Page>
    );
}

function McpServerModal({
    open,
    server,
    onClose,
    vaultServers,
}: {
    open: boolean;
    server?: ListedMcpServer;
    onClose: () => void;
    vaultServers: VaultServerOption[];
}) {
    const editing = server !== undefined;
    const form = useForm({
        name: server?.name ?? '',
        url: server?.url ?? '',
        auth_header: server?.auth_header ?? 'Authorization',
        auth_token: '',
        clear_auth_token: false,
        description: server?.description ?? '',
        enabled: server?.enabled ?? true,
        server_id: server?.server_id ? String(server.server_id) : '',
    });

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function submit() {
        form.transform((data) => ({
            ...data,
            server_id: data.server_id ? Number.parseInt(data.server_id, 10) : null,
        }));
        if (editing && server) {
            form.patch(`/settings/mcp-servers/${server.id}`, { onSuccess: close });
        } else {
            form.post('/settings/mcp-servers', { onSuccess: close });
        }
    }

    const vaultOptions = [
        { label: 'None', value: '' },
        ...vaultServers.map((vs) => ({ label: `${vs.name} (${vs.host})`, value: String(vs.id) })),
    ];

    return (
        <Modal
            heading={editing ? `Edit ${server.name}` : 'Add MCP server'}
            open={open}
            onClose={close}
            primaryAction={{
                content: editing ? 'Save changes' : 'Save MCP server',
                loading: form.processing,
                disabled: form.data.name.trim() === '' || form.data.url.trim() === '',
                onAction: submit,
            }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <BlockStack gap="small">
                    <TextField
                        label="Short name (slug)"
                        value={form.data.name}
                        placeholder="ssrv"
                        details="Used by Floki AI to address this server (lowercase letters, numbers, - or _)."
                        onChange={(value) => form.setData('name', value.toLowerCase())}
                        error={form.errors.name}
                    />
                    <TextField
                        label="MCP URL"
                        value={form.data.url}
                        placeholder="https://ssrv.nexudev.com/mcp"
                        details="HTTPS endpoint supporting MCP Streamable HTTP (or legacy SSE)."
                        onChange={(value) => form.setData('url', value)}
                        error={form.errors.url}
                    />
                    <TextField
                        label="Auth header"
                        value={form.data.auth_header}
                        placeholder="Authorization"
                        details="Defaults to Authorization (sent as Bearer <token>)."
                        onChange={(value) => form.setData('auth_header', value)}
                        error={form.errors.auth_header}
                    />
                    <PasswordField
                        label={editing && server.has_token ? 'Bearer token (••••• saved)' : 'Bearer token'}
                        value={form.data.auth_token}
                        placeholder={
                            editing && server.has_token
                                ? 'Leave blank to keep the saved token'
                                : 'Paste Coolify or MCP Bearer token'
                        }
                        details="Encrypted at rest and never shown again after saving."
                        onChange={(value) => form.setData('auth_token', value)}
                        error={form.errors.auth_token}
                    />
                    {editing && server.has_token && (
                        <Checkbox
                            label="Clear saved token"
                            checked={form.data.clear_auth_token}
                            onChange={(checked) => form.setData('clear_auth_token', checked)}
                        />
                    )}
                    <Select
                        label="Linked Vault server (optional)"
                        value={form.data.server_id}
                        options={vaultOptions}
                        onChange={(value) => form.setData('server_id', value)}
                        error={form.errors.server_id}
                    />
                    <TextField
                        label="Description (optional)"
                        value={form.data.description}
                        placeholder="Production Coolify EU-1"
                        onChange={(value) => form.setData('description', value)}
                        error={form.errors.description}
                    />
                    <Checkbox
                        label="Enabled (available to Floki AI)"
                        checked={form.data.enabled}
                        onChange={(checked) => form.setData('enabled', checked)}
                    />
                </BlockStack>
            </Form>
        </Modal>
    );
}
