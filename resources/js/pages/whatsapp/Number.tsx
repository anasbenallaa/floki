import { router, useForm, usePoll } from '@inertiajs/react';
import { Banner, BlockStack, Button, Card, Spinner, Text, TextField } from '@xco-agency/corex-ui';
import { useEffect, useState } from 'react';

import { useConfirm, visit } from '@/components/confirm-dialog';
import { Page } from '@/components/page';
import { NameModal } from '@/components/whatsapp/name-modal';
import { NumberStatusBadge } from '@/components/whatsapp/number-status';
import { chatTime, type WhatsappNumber } from '@/lib/whatsapp';

interface Linking extends WhatsappNumber {
    client_name: string;
    qr: string | null;
    qr_image: string | null;
    qr_expires_at: string | null;
    /** The code to type on the phone, when the number is linked with its phone number instead of the QR code. */
    pair_code: string | null;
    /** Why Wasla couldn't be asked about the number just now. */
    problem: string | null;
    /** When Wasla last posted anything about this number to Floki, or null if it never has. */
    last_event_at: string | null;
}

const seconds = 1000;

export default function NumberPage({ number }: { number: Linking }) {
    const [renaming, setRenaming] = useState(false);
    const [busy, setBusy] = useState(false);
    const confirm = useConfirm();
    const isLinked = number.status === 'connected';
    const poll = usePoll(3 * seconds, { only: ['number'] }, { autoStart: false, mode: 'rest', background: 'pause' });

    // Only a number that waits to be linked can change by itself...
    useEffect(() => {
        if (isLinked) poll.stop();
        else poll.start();

        return poll.stop;
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [isLinked]);

    function pair() {
        router.post(
            `/whatsapp/numbers/${number.id}/pairing`,
            {},
            { onStart: () => setBusy(true), onFinish: () => setBusy(false) },
        );
    }

    function unlink() {
        confirm({
            title: `Unlink ${number.name} from WhatsApp?`,
            message: 'Its chats stay here.',
            danger: true,
            confirmLabel: 'Unlink',
            onConfirm: () => visit((callbacks) => router.delete(`/whatsapp/numbers/${number.id}/pairing`, callbacks)),
        });
    }

    function remove() {
        confirm({
            title: `Delete ${number.name}?`,
            message: "It's unlinked from WhatsApp, and its chats are deleted from Floki.",
            danger: true,
            confirmLabel: 'Delete',
            onConfirm: () => visit((callbacks) => router.delete(`/whatsapp/numbers/${number.id}`, callbacks)),
        });
    }

    return (
        <Page
            heading={number.name}
            accessory={<NumberStatusBadge status={number.status} />}
            backTo={{ label: 'Numbers', href: '/whatsapp/clients' }}
            inlineSize="small"
            secondaryActions={[
                { label: 'Rename', icon: 'edit', onClick: () => setRenaming(true) },
                { label: 'Delete', icon: 'delete', tone: 'critical', onClick: remove },
            ]}
            primaryAction={isLinked ? { label: 'Open chats', href: `/whatsapp/chats/${number.id}` } : undefined}
        >
            <BlockStack gap="base">
                {number.problem && (
                    <Banner tone="critical" heading="Floki can't reach Wasla">
                        {number.problem}
                    </Banner>
                )}
                {!number.problem && !number.last_event_at && number.status !== 'pending' && (
                    <Banner tone="warning" heading="Wasla hasn't sent anything to Floki about this number">
                        Chats and delivery updates reach Floki as webhooks from Wasla, and none has arrived. Check that
                        Wasla's FLOKI_WEBHOOK_URL reaches Floki, and that WASLA_SECRET is the same in both.{' '}
                        <a className="underline" href="/whatsapp/diagnostics">
                            Run the diagnostics
                        </a>
                        .
                    </Banner>
                )}
                {number.error && !isLinked && <Banner tone="warning">WhatsApp said: {number.error}</Banner>}
                <Card heading={isLinked ? 'Linked' : 'Link with WhatsApp'}>
                    {isLinked ? (
                        <Linked number={number} onUnlink={unlink} />
                    ) : (
                        <Scan number={number} busy={busy} onPair={pair} />
                    )}
                </Card>
                <Card heading="Sending from other systems">
                    <Text color="subdued">
                        Systems of {number.client_name} send from this number with one of its API keys, naming it by{' '}
                        <code className="rounded bg-neutral-100 px-1 py-0.5 text-[12px]">{number.session_id}</code>
                        {number.phone && ` or +${number.phone}`}.
                    </Text>
                </Card>
            </BlockStack>
            <NameModal
                open={renaming}
                onClose={() => setRenaming(false)}
                heading="Rename number"
                action="Save"
                url={`/whatsapp/numbers/${number.id}`}
                method="patch"
                label="Name"
                initial={number.name}
            />
        </Page>
    );
}

function Scan({ number, busy, onPair }: { number: Linking; busy: boolean; onPair: () => void }) {
    const waiting = number.status === 'pairing' || number.status === 'connecting';
    const [byPhone, setByPhone] = useState(Boolean(number.pair_code));

    if (byPhone) return <PairByPhone number={number} onQR={() => setByPhone(false)} />;

    return (
        <div className="flex flex-col items-center gap-4 py-2 text-center sm:flex-row sm:items-start sm:text-left">
            <div className="flex size-56 shrink-0 items-center justify-center rounded-2xl border border-neutral-200 bg-white p-2">
                {number.qr_image ? (
                    <img src={number.qr_image} alt="QR code to link the number" className="size-full" />
                ) : waiting ? (
                    <Spinner accessibilityLabel="Waiting for the QR code" />
                ) : (
                    <span className="px-4 text-[13px] text-neutral-500">No QR code yet</span>
                )}
            </div>
            <div className="flex flex-col gap-3 text-[13px] leading-5">
                <ol className="list-decimal space-y-1 pl-4 text-neutral-700">
                    <li>Open WhatsApp on the phone of the number.</li>
                    <li>Tap Settings, then Linked devices, then Link a device.</li>
                    <li>Point the phone at this QR code.</li>
                </ol>
                <Text color="subdued">
                    {number.status === 'connecting'
                        ? 'Scanned. WhatsApp is linking the number…'
                        : 'The QR code changes every few seconds, and this page follows it. Its past chats arrive right after it is linked.'}
                </Text>
                <div className="flex flex-wrap gap-2">
                    <Button icon="refresh" loading={busy} onClick={onPair}>
                        {number.qr_image ? 'New QR code' : 'Show the QR code'}
                    </Button>
                    <Button variant="tertiary" icon="phone" onClick={() => setByPhone(true)}>
                        Link with phone number instead
                    </Button>
                </div>
            </div>
        </div>
    );
}

/** Links a number with a code that WhatsApp shows for its phone number, for when the QR code can't be scanned. */
function PairByPhone({ number, onQR }: { number: Linking; onQR: () => void }) {
    const form = useForm({ phone: number.phone ? `+${number.phone}` : '' });

    function submit() {
        form.post(`/whatsapp/numbers/${number.id}/pairing`, { preserveScroll: true });
    }

    return (
        <div className="flex flex-col gap-4 py-2 text-[13px] leading-5">
            {number.pair_code ? (
                <div className="flex flex-col items-center gap-2 rounded-2xl border border-neutral-200 bg-white p-5">
                    <span className="text-neutral-500">Pairing code</span>
                    <span className="font-mono text-3xl font-semibold tracking-[0.2em] text-neutral-950">
                        {number.pair_code}
                    </span>
                </div>
            ) : null}
            <ol className="list-decimal space-y-1 pl-4 text-neutral-700">
                <li>Open WhatsApp on the phone of the number.</li>
                <li>Tap Settings, then Linked devices, then Link a device.</li>
                <li>Tap Link with phone number instead, and type the pairing code.</li>
            </ol>
            <div className="flex flex-col gap-2 sm:flex-row sm:items-end">
                <div className="flex-1">
                    <TextField
                        label="Phone number of the WhatsApp account"
                        placeholder="+212 600 000000"
                        value={form.data.phone}
                        onChange={(phone) => form.setData('phone', phone)}
                        error={form.errors.phone}
                        autoComplete="off"
                    />
                </div>
                <Button variant="primary" loading={form.processing} disabled={!form.data.phone.trim()} onClick={submit}>
                    {number.pair_code ? 'New pairing code' : 'Get a pairing code'}
                </Button>
            </div>
            <div>
                <Button variant="tertiary" icon="camera" onClick={onQR}>
                    Scan a QR code instead
                </Button>
            </div>
        </div>
    );
}

function Linked({ number, onUnlink }: { number: Linking; onUnlink: () => void }) {
    const rows = [
        ['Phone', number.phone ? `+${number.phone}` : '—'],
        ['WhatsApp name', number.display_name ?? '—'],
        ['Client', number.client_name],
        ['Last connected', number.last_seen_at ? chatTime(number.last_seen_at) : '—'],
    ];

    return (
        <div className="flex flex-col gap-4">
            <dl className="grid grid-cols-[auto_1fr] gap-x-6 gap-y-2 text-[13px] leading-5">
                {rows.map(([label, value]) => (
                    <div key={label} className="contents">
                        <dt className="text-neutral-500">{label}</dt>
                        <dd className="text-neutral-950">{value}</dd>
                    </div>
                ))}
            </dl>
            <div>
                <Button tone="critical" icon="exit" onClick={onUnlink}>
                    Unlink from WhatsApp
                </Button>
            </div>
        </div>
    );
}
