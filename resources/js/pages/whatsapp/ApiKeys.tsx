import { router, useForm, usePage } from '@inertiajs/react';
import {
    Banner,
    BlockStack,
    Button,
    Card,
    Drawer,
    EmptyState,
    Icon,
    Modal,
    Select,
    Text,
    TextField,
} from '@xco-agency/corex-ui';
import { useEffect, useState } from 'react';

import { RoundButton } from '@/components/assistant/parts';
import { useConfirm, visit } from '@/components/confirm-dialog';
import { CopyButton } from '@/components/copy-button';
import { Form } from '@/components/form';
import { Page } from '@/components/page';
import { chatTime } from '@/lib/whatsapp';

interface ApiKey {
    id: number;
    client_id: number;
    client_name: string;
    name: string;
    prefix: string;
    last_used_at: string | null;
    created_at: string;
}

interface Props {
    apiKeys: ApiKey[];
    clients: { id: number; name: string }[];
}

export default function ApiKeys({ apiKeys, clients }: Props) {
    const { flash, url } = usePage();
    const query = url.split('?')[1]?.split('#')[0] ?? '';
    const docsOpen = new URLSearchParams(query).get('docs') === '1';
    const [adding, setAdding] = useState(false);
    const [created, setCreated] = useState<string>();
    const confirm = useConfirm();

    useEffect(() => {
        if (typeof flash.apiKey === 'string') setCreated(flash.apiKey);
    }, [flash]);

    function setDocsOpen(open: boolean) {
        const next = new URL(window.location.href);
        if (open) next.searchParams.set('docs', '1');
        else next.searchParams.delete('docs');

        router.replace({
            url: next.pathname + next.search + next.hash,
            preserveScroll: true,
            preserveState: true,
            preserveFlash: true,
        });
    }

    function revoke(key: ApiKey) {
        confirm({
            title: `Revoke ${key.name}?`,
            message: "Systems that use it can't send anymore.",
            danger: true,
            confirmLabel: 'Revoke',
            onConfirm: () => visit((callbacks) => router.delete(`/whatsapp/api-keys/${key.id}`, callbacks)),
        });
    }

    return (
        <Page
            heading="API keys"
            backTo={null}
            inlineSize="small"
            secondaryActions={[
                {
                    label: 'API docs',
                    icon: 'book-open',
                    showOnMobile: true,
                    onClick: () => setDocsOpen(true),
                },
            ]}
            primaryAction={
                clients.length > 0
                    ? { label: 'New API key', phoneIcon: 'plus', onClick: () => setAdding(true) }
                    : undefined
            }
        >
            <BlockStack gap="base">
                {apiKeys.length === 0 ? (
                    <Card>
                        <EmptyState
                            heading="No API keys yet"
                            action={
                                clients.length > 0 ? (
                                    <Button onClick={() => setAdding(true)}>Make an API key</Button>
                                ) : (
                                    <Button href="/whatsapp/clients">Add a client first</Button>
                                )
                            }
                        >
                            An API key lets another system of yours send WhatsApp messages through Floki, from the
                            numbers of one client only.
                        </EmptyState>
                    </Card>
                ) : (
                    <Card padding="none">
                        <ul className="p-1.5">
                            {apiKeys.map((key) => (
                                <li key={key.id} className="flex items-center gap-3 p-2.5">
                                    <span className="flex size-9 shrink-0 items-center justify-center rounded-[10px] border border-neutral-200 bg-white">
                                        <Icon source="key" color="subdued" />
                                    </span>
                                    <div className="min-w-0 flex-1 text-[13px] leading-5">
                                        <div className="truncate font-medium text-neutral-950">
                                            {key.name}{' '}
                                            <span className="font-normal text-neutral-500">· {key.client_name}</span>
                                        </div>
                                        <div className="truncate text-neutral-500">
                                            <code>{key.prefix}…</code> ·{' '}
                                            {key.last_used_at ? `used ${chatTime(key.last_used_at)}` : 'never used'}
                                        </div>
                                    </div>
                                    <Button variant="tertiary" tone="critical" onClick={() => revoke(key)}>
                                        Revoke
                                    </Button>
                                </li>
                            ))}
                        </ul>
                    </Card>
                )}
            </BlockStack>
            <Drawer open={docsOpen} onOpenChange={setDocsOpen} swipeable={false} responsive={false}>
                <Drawer.Content className="whatsapp-api-docs" width="36rem">
                    <Drawer.Header close={<RoundButton icon="x" label="Close" onClick={() => setDocsOpen(false)} />}>
                        <Drawer.Title>WhatsApp API</Drawer.Title>
                    </Drawer.Header>
                    <Drawer.Body>
                        <BlockStack gap="base">
                            <Card heading="Sending a message">
                                <BlockStack gap="small">
                                    <Text color="subdued">
                                        Post to /api/whatsapp/messages with the key. Leave out the number when the
                                        client has only one, and add reply_to with WhatsApp's ID of a message to quote
                                        it.
                                    </Text>
                                    <CodeBlock>
                                        {`curl -X POST ${window.location.origin}/api/whatsapp/messages \\
  -H "Authorization: Bearer flk_…" \\
  -H "Content-Type: application/json" \\
  -d '{"number": "floki-…", "to": "+212 600 000000", "text": "Your order shipped"}'`}
                                    </CodeBlock>
                                </BlockStack>
                            </Card>
                            <Card heading="Sending a file">
                                <BlockStack gap="small">
                                    <Text color="subdued">
                                        Send a photo, video, audio, document or sticker as multipart/form-data with the
                                        file in file. Its type follows from its content (add type to say it, and
                                        ptt=true for a voice note in Ogg/Opus), and caption is its text. Photos go as
                                        JPEG or PNG up to 16 MB, videos as MP4 up to 64 MB, audio up to 16 MB, documents
                                        up to 100 MB and stickers as WebP up to 500 KB.
                                    </Text>
                                    <CodeBlock>
                                        {`curl -X POST ${window.location.origin}/api/whatsapp/messages \\
  -H "Authorization: Bearer flk_…" \\
  -F to="+212 600 000000" -F caption="Your invoice" -F file=@invoice.pdf`}
                                    </CodeBlock>
                                    <Text color="subdued">
                                        Or as JSON, with the file as base64 in media.data (or media.url, for a public
                                        URL that Floki allows):
                                    </Text>
                                    <CodeBlock>
                                        {`curl -X POST ${window.location.origin}/api/whatsapp/messages \\
  -H "Authorization: Bearer flk_…" -H "Content-Type: application/json" \\
  -d '{"to": "+212 600 000000", "media": {"mimetype": "application/pdf", "file_name": "invoice.pdf",
       "caption": "Your invoice", "data": "'"$(base64 -w0 invoice.pdf)"'"}}'`}
                                    </CodeBlock>
                                </BlockStack>
                            </Card>
                            <Card heading="Reading chats and files">
                                <BlockStack gap="small">
                                    <Text color="subdued">
                                        Mark a chat read on WhatsApp (blue ticks), either some messages by their
                                        WhatsApp ID in message_ids or, without them, everything that came in and wasn't
                                        marked yet. Download the file of a message that came in by its WhatsApp ID (or
                                        Floki's ID). Floki doesn't keep files: it decrypts and streams them from
                                        WhatsApp on demand.
                                    </Text>
                                    <CodeBlock>
                                        {`curl -X POST ${window.location.origin}/api/whatsapp/chats/212600000000@s.whatsapp.net/read \\
  -H "Authorization: Bearer flk_…"

curl -OJ ${window.location.origin}/api/whatsapp/messages/3EB0…/media \\
  -H "Authorization: Bearer flk_…"`}
                                    </CodeBlock>
                                </BlockStack>
                            </Card>
                        </BlockStack>
                    </Drawer.Body>
                </Drawer.Content>
            </Drawer>
            <NewApiKey open={adding} onClose={() => setAdding(false)} clients={clients} />
            <Modal
                heading="Copy the API key now"
                open={created !== undefined}
                onClose={() => setCreated(undefined)}
                primaryAction={{ content: 'Done', onAction: () => setCreated(undefined) }}
            >
                <BlockStack gap="base">
                    <Banner tone="warning">Floki only keeps a hash of it, so it can't show it again.</Banner>
                    <TextField label="API key" value={created ?? ''} readOnly>
                        <CopyButton slot="accessory" name="API key" value={created ?? ''} />
                    </TextField>
                </BlockStack>
            </Modal>
        </Page>
    );
}

function CodeBlock({ children }: { children: string }) {
    return (
        <div className="min-w-0 overflow-hidden rounded-lg bg-neutral-950">
            <div className="flex items-center justify-between px-3 pt-1.5">
                <span className="font-mono text-[11px] leading-5 text-neutral-400">cURL</span>
                <div className="whatsapp-api-copy">
                    <CopyButton name="command" value={children} />
                </div>
            </div>
            <pre className="overflow-x-auto p-3 pt-1 text-[12px] leading-5 text-neutral-100">{children}</pre>
        </div>
    );
}

function NewApiKey({ open, onClose, clients }: { open: boolean; onClose: () => void; clients: Props['clients'] }) {
    const form = useForm({ client_id: String(clients[0]?.id ?? ''), name: '' });
    const complete = form.data.client_id !== '' && form.data.name.trim() !== '';

    function close() {
        onClose();
        form.resetAndClearErrors();
    }

    function submit() {
        if (complete) form.post('/whatsapp/api-keys', { onSuccess: close });
    }

    return (
        <Modal
            heading="New API key"
            open={open}
            onClose={close}
            primaryAction={{ content: 'Make API key', disabled: !complete, loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: close }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <Select
                    label="Client"
                    details="The key sends from this client's numbers only."
                    options={clients.map(({ id, name }) => ({ value: String(id), label: name }))}
                    value={form.data.client_id}
                    onChange={(id: string) => form.setData('client_id', id)}
                    error={form.errors.client_id}
                />
                <TextField
                    label="Name"
                    placeholder="Shopify app"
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
