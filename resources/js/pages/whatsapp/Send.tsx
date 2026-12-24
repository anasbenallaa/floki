import { Link, router, useForm, usePoll } from '@inertiajs/react';
import {
    Badge,
    Banner,
    BlockStack,
    Button,
    Card,
    DescriptionList,
    Drawer,
    DropZone,
    EmptyState,
    InlineStack,
    Select,
    Text,
    TextField,
} from '@xco-agency/corex-ui';
import { useState } from 'react';

import { Form } from '@/components/form';
import { Page } from '@/components/page';
import { type NumberStatus, statusLabels } from '@/lib/whatsapp';

type Kind = 'text' | 'image' | 'document';
type MessageStatus = 'pending' | 'queued' | 'sent' | 'delivered' | 'read' | 'failed';

interface NumberOption {
    id: number;
    name: string;
    phone: string | null;
    status: NumberStatus;
    client_name: string;
}

interface Media {
    mimetype?: string;
    size?: number;
    file_name?: string;
}

interface LogEntry {
    id: number;
    status: MessageStatus;
    kind: string;
    body: string;
    sender: { id: number; name: string; phone: string | null } | null;
    recipient: string;
    chat_jid: string;
    client_id: number | null;
    media: Media | null;
    error: string | null;
    failure_reason: string | null;
    message_id: string | null;
    ref: string | null;
    attempts: number | null;
    created_at: string;
    scheduled_at: string | null;
    sent_at: string;
    updated_at: string;
}

interface Props {
    numbers: NumberOption[];
    defaultNumberId: number | null;
    log: { data: LogEntry[]; current_page: number; last_page: number; total: number };
    filters: { status: string; number: string };
}

const invoiceText = 'Bonjour, veuillez trouver ci-joint votre facture. Merci.';

const templates: { value: Kind; label: string }[] = [
    { value: 'text', label: 'Message' },
    { value: 'image', label: 'Image' },
    { value: 'document', label: 'Invoice with attachment' },
];

const messageStatusLabels: Record<MessageStatus, string> = {
    pending: 'Queued',
    queued: 'Queued',
    sent: 'Sent',
    delivered: 'Delivered',
    read: 'Read',
    failed: 'Failed',
};

const messageStatusTones = {
    pending: 'warning',
    queued: 'warning',
    sent: 'info',
    delivered: 'success',
    read: 'success',
    failed: 'critical',
} as const satisfies Record<MessageStatus, 'success' | 'warning' | 'critical' | 'info'>;

function MessageStatusBadge({ status }: { status: MessageStatus }) {
    return <Badge tone={messageStatusTones[status]}>{messageStatusLabels[status] ?? status}</Badge>;
}

const dateTime = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'medium' });

function when(at: string | null) {
    return at ? dateTime.format(new Date(at)) : '—';
}

function size(bytes?: number) {
    if (!bytes) return '—';
    if (bytes < 1024) return bytes + ' B';
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';

    return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
}

function numberText(number: Pick<NumberOption, 'name' | 'phone' | 'status'>) {
    return [number.name, number.phone ? '+' + number.phone : null, statusLabels[number.status]]
        .filter(Boolean)
        .join(' · ');
}

function kindLabel(entry: LogEntry) {
    if (entry.kind === 'text') return 'Message';
    if (entry.kind === 'image') return 'Image';
    if (entry.kind === 'document') return 'Document';

    return entry.kind.charAt(0).toUpperCase() + entry.kind.slice(1);
}

function snippet(entry: LogEntry) {
    if (entry.body) return entry.body;
    if (entry.media?.file_name) return entry.media.file_name;

    return kindLabel(entry);
}

export default function Send({ numbers, defaultNumberId, log, filters }: Props) {
    const connected = numbers.some((number) => number.status === 'connected');
    const [refreshing, setRefreshing] = useState(false);
    const [opened, setOpened] = useState<number>();

    const form = useForm<{ number_id: string; to: string; kind: Kind; text: string; file: File | null }>({
        number_id: String(defaultNumberId ?? numbers[0]?.id ?? ''),
        to: '',
        kind: 'text',
        text: '',
        file: null,
    });

    usePoll(5000, { only: ['log', 'numbers'] });

    // The log keeps changing while the drawer is open, so it shows the latest copy of the row...
    const detail = log.data.find((entry) => entry.id === opened);

    function chooseTemplate(kind: Kind) {
        form.clearErrors();
        form.setData((data) => {
            let text = data.text;
            if (kind === 'document' && (text.trim() === '' || data.kind !== 'document')) text = invoiceText;
            if (kind !== 'document' && text === invoiceText) text = '';

            return { ...data, kind, text, file: kind === 'text' ? null : data.file };
        });
    }

    function submit() {
        form.post('/whatsapp/send', {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () =>
                form.setData((data) => ({
                    ...data,
                    to: '',
                    text: data.kind === 'document' ? invoiceText : '',
                    file: null,
                })),
        });
    }

    function filter(changes: Partial<Props['filters']> & { page?: number }) {
        const next: Record<string, string | number | undefined> = { ...filters, ...changes };
        router.get(
            '/whatsapp/send',
            Object.fromEntries(Object.entries(next).filter(([, value]) => value !== '' && value !== undefined)),
            { preserveState: true, preserveScroll: true, only: ['log', 'filters'] },
        );
    }

    const selected = numbers.find((number) => String(number.id) === form.data.number_id);
    const selectedOffline = selected !== undefined && selected.status !== 'connected';
    const needsFile = form.data.kind !== 'text';

    return (
        <Page heading="Send message" backTo={null}>
            <div className="grid gap-4 xl:grid-cols-[minmax(0,26rem)_minmax(0,1fr)]">
                <BlockStack gap="base">
                    {!connected && (
                        <Banner tone="warning" heading="No number is connected">
                            Link a number to WhatsApp first:{' '}
                            <Link href="/whatsapp/clients" className="underline">
                                open Numbers
                            </Link>{' '}
                            and scan its QR code.
                        </Banner>
                    )}
                    <Card heading="New message">
                        <Form processing={form.processing} onSubmit={submit}>
                            <BlockStack gap="small">
                                <Text color="subdued">Template</Text>
                                <InlineStack gap="small">
                                    {templates.map((template) => (
                                        <Button
                                            key={template.value}
                                            variant={form.data.kind === template.value ? 'primary' : 'secondary'}
                                            onClick={() => chooseTemplate(template.value)}
                                        >
                                            {template.label}
                                        </Button>
                                    ))}
                                </InlineStack>
                            </BlockStack>
                            {numbers.length === 0 ? (
                                <Banner tone="info">
                                    You have no WhatsApp numbers yet.{' '}
                                    <Link href="/whatsapp/clients" className="underline">
                                        Add one in Numbers
                                    </Link>
                                    .
                                </Banner>
                            ) : (
                                <Select
                                    label="From"
                                    options={numbers.map((number) => ({
                                        label:
                                            numberText(number) +
                                            (number.client_name ? ' (' + number.client_name + ')' : ''),
                                        value: String(number.id),
                                    }))}
                                    value={form.data.number_id}
                                    onChange={(value) => form.setData('number_id', value)}
                                    error={form.errors.number_id}
                                />
                            )}
                            {selectedOffline && connected && (
                                <Text color="subdued">
                                    {selected.name} is {statusLabels[selected.status].toLowerCase()}. Choose a connected
                                    number.
                                </Text>
                            )}
                            <TextField
                                label="To"
                                placeholder="+212 600 000000"
                                value={form.data.to}
                                onChange={(to) => form.setData('to', to)}
                                error={form.errors.to}
                                helpText="International format, with the country code."
                                autoComplete="off"
                            />
                            {needsFile && (
                                <BlockStack gap="small">
                                    <DropZone
                                        label={form.data.kind === 'image' ? 'Image' : 'Invoice (PDF or document)'}
                                        accept={form.data.kind === 'image' ? 'image/jpeg,image/png' : undefined}
                                        error={form.errors.file}
                                        onDrop={([file]) => file && form.setData('file', file)}
                                    />
                                    {form.data.file && (
                                        <InlineStack gap="small" blockAlign="center">
                                            <Text>
                                                {form.data.file.name} · {size(form.data.file.size)}
                                            </Text>
                                            <Button variant="tertiary" onClick={() => form.setData('file', null)}>
                                                Remove
                                            </Button>
                                        </InlineStack>
                                    )}
                                </BlockStack>
                            )}
                            <TextField
                                label={needsFile ? 'Caption (optional)' : 'Message'}
                                value={form.data.text}
                                onChange={(text) => form.setData('text', text)}
                                error={form.errors.text}
                                multiline={4}
                                maxLength={4096}
                            />
                            <InlineStack align="end">
                                <Button
                                    variant="primary"
                                    loading={form.processing}
                                    disabled={!connected || selectedOffline || numbers.length === 0}
                                    onClick={submit}
                                >
                                    Send
                                </Button>
                            </InlineStack>
                        </Form>
                    </Card>
                </BlockStack>

                <Card
                    heading="Sent messages"
                    actions={
                        <Button
                            icon="refresh"
                            loading={refreshing}
                            onClick={() =>
                                router.reload({
                                    only: ['log', 'numbers'],
                                    onStart: () => setRefreshing(true),
                                    onFinish: () => setRefreshing(false),
                                })
                            }
                        >
                            Refresh
                        </Button>
                    }
                >
                    <BlockStack gap="base">
                        <div className="grid gap-2 sm:grid-cols-2">
                            <Select
                                label="Status"
                                options={[
                                    { label: 'All statuses', value: '' },
                                    { label: 'Queued', value: 'queued' },
                                    { label: 'Sent', value: 'sent' },
                                    { label: 'Delivered', value: 'delivered' },
                                    { label: 'Read', value: 'read' },
                                    { label: 'Failed', value: 'failed' },
                                ]}
                                value={filters.status}
                                onChange={(status) => filter({ status })}
                            />
                            <Select
                                label="From number"
                                options={[
                                    { label: 'All numbers', value: '' },
                                    ...numbers.map((number) => ({
                                        label: numberText(number),
                                        value: String(number.id),
                                    })),
                                ]}
                                value={filters.number}
                                onChange={(number) => filter({ number })}
                            />
                        </div>
                        {log.data.length === 0 ? (
                            <EmptyState heading="Nothing sent yet">
                                Messages sent from this page, from the API or from your phone show up here.
                            </EmptyState>
                        ) : (
                            <ul className="divide-y divide-neutral-100 text-[13px]">
                                {log.data.map((entry) => (
                                    <li key={entry.id}>
                                        <button
                                            type="button"
                                            onClick={() => setOpened(entry.id)}
                                            className="flex w-full flex-col gap-1 py-2.5 text-left hover:bg-neutral-50"
                                        >
                                            <span className="flex flex-wrap items-center gap-x-3 gap-y-1">
                                                <span className="font-medium text-neutral-950">{entry.recipient}</span>
                                                <MessageStatusBadge status={entry.status} />
                                                <span className="text-neutral-500">{kindLabel(entry)}</span>
                                                <span className="ml-auto text-neutral-500">
                                                    {when(entry.created_at)}
                                                </span>
                                            </span>
                                            <span className="flex flex-wrap gap-x-3 text-neutral-500">
                                                <span className="truncate">{snippet(entry)}</span>
                                                {entry.sender && <span>from {entry.sender.name}</span>}
                                            </span>
                                        </button>
                                    </li>
                                ))}
                            </ul>
                        )}
                        {log.last_page > 1 && (
                            <InlineStack align="space-between" blockAlign="center">
                                <Button
                                    disabled={log.current_page <= 1}
                                    onClick={() => filter({ page: log.current_page - 1 })}
                                >
                                    Newer
                                </Button>
                                <Text color="subdued">
                                    Page {log.current_page} of {log.last_page} · {log.total} messages
                                </Text>
                                <Button
                                    disabled={log.current_page >= log.last_page}
                                    onClick={() => filter({ page: log.current_page + 1 })}
                                >
                                    Older
                                </Button>
                            </InlineStack>
                        )}
                    </BlockStack>
                </Card>
            </div>

            <Drawer open={detail !== undefined} onOpenChange={(open) => !open && setOpened(undefined)}>
                <Drawer.Content width="large">
                    <Drawer.Header separator="divider">
                        <Drawer.Title>Message details</Drawer.Title>
                    </Drawer.Header>
                    <Drawer.Body>
                        {detail && (
                            <BlockStack gap="base">
                                <InlineStack gap="small" blockAlign="center">
                                    <MessageStatusBadge status={detail.status} />
                                    <Text color="subdued">{kindLabel(detail)}</Text>
                                </InlineStack>
                                {detail.status === 'failed' && (
                                    <Banner tone="critical" heading="This message failed">
                                        {detail.error ?? 'WhatsApp did not accept it.'}
                                        {detail.failure_reason && ' (' + detail.failure_reason + ')'}
                                    </Banner>
                                )}
                                <DescriptionList
                                    items={[
                                        {
                                            term: 'From',
                                            description: detail.sender
                                                ? detail.sender.name +
                                                  (detail.sender.phone ? ' · +' + detail.sender.phone : '')
                                                : '—',
                                        },
                                        { term: 'To', description: detail.recipient },
                                        { term: 'Chat', description: detail.chat_jid || '—' },
                                        {
                                            term: detail.kind === 'text' ? 'Message' : 'Caption',
                                            description: detail.body || '—',
                                        },
                                    ]}
                                />
                                {detail.media && (
                                    <DescriptionList
                                        items={[
                                            {
                                                term: 'Attachment',
                                                description: detail.media.file_name || kindLabel(detail),
                                            },
                                            { term: 'Type', description: detail.media.mimetype || '—' },
                                            { term: 'Size', description: size(detail.media.size) },
                                        ]}
                                    />
                                )}
                                <DescriptionList
                                    items={[
                                        { term: 'Queued at', description: when(detail.created_at) },
                                        { term: 'Scheduled for', description: when(detail.scheduled_at) },
                                        {
                                            term: 'Sent at',
                                            description:
                                                detail.status === 'queued' || detail.status === 'pending'
                                                    ? '—'
                                                    : when(detail.sent_at),
                                        },
                                        { term: 'Last update', description: when(detail.updated_at) },
                                        { term: 'Attempts', description: String(detail.attempts ?? 0) },
                                        { term: 'WhatsApp message ID', description: detail.message_id ?? '—' },
                                        { term: 'Internal ID', description: String(detail.id) },
                                        { term: 'Sent by', description: detail.client_id ? 'An API key' : 'Floki' },
                                    ]}
                                />
                            </BlockStack>
                        )}
                    </Drawer.Body>
                    <Drawer.Footer separator="divider">
                        <Button onClick={() => setOpened(undefined)}>Close</Button>
                    </Drawer.Footer>
                </Drawer.Content>
            </Drawer>
        </Page>
    );
}
