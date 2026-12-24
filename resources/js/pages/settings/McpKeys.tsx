import { router, useForm, usePage } from '@inertiajs/react';
import { Banner, BlockStack, Button, Card, EmptyState, Modal, Table, Text, TextField } from '@xco-agency/corex-ui';
import { useEffect, useState } from 'react';

import { useConfirm, visit } from '@/components/confirm-dialog';
import { CopyButton } from '@/components/copy-button';
import { Form } from '@/components/form';
import { Page } from '@/components/page';

interface McpKey {
    id: number;
    name: string;
    prefix: string;
    added: string;
    last_used: string | null;
}

export default function McpKeys({ mcpKeys, link }: { mcpKeys: McpKey[]; link: string }) {
    const { flash } = usePage();
    const [adding, setAdding] = useState(false);
    const [created, setCreated] = useState<string>();
    const confirm = useConfirm();

    useEffect(() => {
        if (typeof flash.mcpKey === 'string') setCreated(flash.mcpKey);
    }, [flash]);

    function revoke(key: McpKey) {
        confirm({
            title: `Revoke ${key.name}?`,
            message: "AI tools that use it can't open your books anymore.",
            danger: true,
            confirmLabel: 'Revoke',
            onConfirm: () => visit((callbacks) => router.delete(`/settings/mcp/${key.id}`, callbacks)),
        });
    }

    return (
        <Page
            heading="MCP keys"
            inlineSize="small"
            primaryAction={{ label: 'New key', onClick: () => setAdding(true) }}
        >
            <Card heading="MCP link">
                <BlockStack gap="small">
                    <TextField label="MCP link" labelAccessibilityVisibility="exclusive" value={link} readOnly>
                        <CopyButton slot="accessory" name="MCP link" value={link} />
                    </TextField>
                    <Text color="subdued">
                        Give an AI tool this link and a key. It sends the key as the header Authorization: Bearer
                        followed by the key. In Claude, add a custom connector and put that header under Request
                        headers. ChatGPT can't use a key.
                    </Text>
                </BlockStack>
            </Card>
            <Card
                heading="Your keys"
                tooltip="Whoever has a key can read your finances and add transactions, so keep it like a password."
            >
                {mcpKeys.length === 0 ? (
                    <EmptyState
                        heading="No keys yet"
                        action={<Button onClick={() => setAdding(true)}>Make a key</Button>}
                    >
                        A key lets Grok, Claude or another AI tool read your books and add transactions.
                    </EmptyState>
                ) : (
                    <Table>
                        <Table.HeaderRow>
                            <Table.HeaderCell listSlot="primary">Name</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Key</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Created</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Last used</Table.HeaderCell>
                            <Table.HeaderCell listSlot="inline">
                                <Text accessibilityVisibility="exclusive">Actions</Text>
                            </Table.HeaderCell>
                        </Table.HeaderRow>
                        <Table.Body>
                            {mcpKeys.map((key) => (
                                <Table.Row key={key.id}>
                                    <Table.Cell>{key.name}</Table.Cell>
                                    <Table.Cell>
                                        <code>{key.prefix}…</code>
                                    </Table.Cell>
                                    <Table.Cell>{key.added}</Table.Cell>
                                    <Table.Cell>{key.last_used ?? 'Never'}</Table.Cell>
                                    <Table.Cell>
                                        <Button variant="tertiary" tone="critical" onClick={() => revoke(key)}>
                                            Revoke
                                        </Button>
                                    </Table.Cell>
                                </Table.Row>
                            ))}
                        </Table.Body>
                    </Table>
                )}
            </Card>
            <NewKey open={adding} onClose={() => setAdding(false)} />
            <Modal
                heading="Copy the key now"
                open={created !== undefined}
                onClose={() => setCreated(undefined)}
                primaryAction={{ content: 'Done', onAction: () => setCreated(undefined) }}
            >
                <BlockStack gap="base">
                    <Banner tone="warning">Floki only keeps a hash of it, so it can't show it again.</Banner>
                    <TextField label="MCP key" value={created ?? ''} readOnly>
                        <CopyButton slot="accessory" name="MCP key" value={created ?? ''} />
                    </TextField>
                    <TextField label="MCP link" value={link} readOnly>
                        <CopyButton slot="accessory" name="MCP link" value={link} />
                    </TextField>
                </BlockStack>
            </Modal>
        </Page>
    );
}

function NewKey({ open, onClose }: { open: boolean; onClose: () => void }) {
    const form = useForm({ name: '' });
    const complete = form.data.name.trim() !== '';

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function submit() {
        if (complete) form.post('/settings/mcp', { onSuccess: close });
    }

    return (
        <Modal
            heading="New MCP key"
            open={open}
            onClose={close}
            primaryAction={{ content: 'Make key', disabled: !complete, loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <TextField
                    label="Name"
                    placeholder="Claude"
                    details="To tell where the key is used."
                    value={form.data.name}
                    onChange={(name) => form.setData('name', name)}
                    error={form.errors.name}
                    autoComplete="off"
                    required
                />
            </Form>
        </Modal>
    );
}
