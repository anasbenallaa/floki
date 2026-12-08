import { router } from '@inertiajs/react';
import { Banner, BlockStack, Button, Card, Clickable, EmptyState, Icon } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { useConfirm, visit } from '@/components/confirm-dialog';
import { Page } from '@/components/page';
import { NameModal } from '@/components/whatsapp/name-modal';
import { NumberStatusBadge } from '@/components/whatsapp/number-status';
import { chatTime, type WhatsappClient, type WhatsappNumber } from '@/lib/whatsapp';

interface Props {
    clients: WhatsappClient[];
    /** Whether Floki knows where Wasla is, and the secret that both share. */
    isConnected: boolean;
}

type Editing =
    | { kind: 'new-client' }
    | { kind: 'rename'; client: WhatsappClient }
    | { kind: 'new-number'; client: WhatsappClient };

export default function Clients({ clients, isConnected }: Props) {
    const [editing, setEditing] = useState<Editing>();
    const close = () => setEditing(undefined);
    const confirm = useConfirm();

    function remove(client: WhatsappClient) {
        confirm({
            title: `Delete ${client.name}?`,
            message: 'Its API keys stop working.',
            danger: true,
            confirmLabel: 'Delete',
            onConfirm: () => visit((callbacks) => router.delete(`/whatsapp/clients/${client.id}`, callbacks)),
        });
    }

    return (
        <Page
            heading="Numbers"
            backTo={null}
            inlineSize="small"
            primaryAction={{
                label: 'New client',
                phoneIcon: 'plus',
                onClick: () => setEditing({ kind: 'new-client' }),
            }}
        >
            <BlockStack gap="base">
                {!isConnected && (
                    <Banner tone="warning" heading="Floki isn't connected to Wasla yet">
                        Set WASLA_SECRET to the secret that Wasla has too, and WASLA_URL to Wasla's address on the
                        server's network if it isn't http://wasla:8000.
                    </Banner>
                )}
                <Banner tone="info">
                    WhatsApp only sends the past chats of a number when it's linked. Numbers that were linked before, in
                    Wasla or elsewhere, have to scan the QR code again to bring their chats here. If nothing arrives or
                    nothing sends,{' '}
                    <a className="underline" href="/whatsapp/diagnostics">
                        run the diagnostics
                    </a>
                    .
                </Banner>
                {clients.length === 0 ? (
                    <Card>
                        <EmptyState
                            heading="No clients yet"
                            action={<Button onClick={() => setEditing({ kind: 'new-client' })}>Add a client</Button>}
                        >
                            A client is a system that sends WhatsApp messages, like a shop. It has its own numbers and
                            API keys, and never sees the chats of another one.
                        </EmptyState>
                    </Card>
                ) : (
                    clients.map((client) => (
                        <Card
                            key={client.id}
                            heading={client.name}
                            actions={
                                <div className="flex gap-1">
                                    <Button
                                        variant="tertiary"
                                        icon="edit"
                                        accessibilityLabel={`Rename ${client.name}`}
                                        onClick={() => setEditing({ kind: 'rename', client })}
                                    />
                                    <Button
                                        variant="tertiary"
                                        icon="delete"
                                        accessibilityLabel={`Delete ${client.name}`}
                                        onClick={() => remove(client)}
                                    />
                                    <Button icon="plus" onClick={() => setEditing({ kind: 'new-number', client })}>
                                        Number
                                    </Button>
                                </div>
                            }
                        >
                            {client.numbers.length === 0 ? (
                                <div className="px-1 py-2 text-[13px] text-neutral-500">
                                    No numbers yet. Add one, then scan its QR code with WhatsApp on the phone.
                                </div>
                            ) : (
                                <ul className="-m-1.5">
                                    {client.numbers.map((number) => (
                                        <li key={number.id}>
                                            <NumberRow number={number} />
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </Card>
                    ))
                )}
            </BlockStack>
            <NameModal
                open={editing?.kind === 'new-client'}
                onClose={close}
                heading="New client"
                action="Add client"
                url="/whatsapp/clients"
                label="Name"
                placeholder="Simac Shoes"
            />
            <NameModal
                open={editing?.kind === 'rename'}
                onClose={close}
                heading="Rename client"
                action="Save"
                url={editing?.kind === 'rename' ? `/whatsapp/clients/${editing.client.id}` : ''}
                method="patch"
                label="Name"
                initial={editing?.kind === 'rename' ? editing.client.name : ''}
            />
            <NameModal
                open={editing?.kind === 'new-number'}
                onClose={close}
                heading={editing?.kind === 'new-number' ? `New number for ${editing.client.name}` : 'New number'}
                action="Add and show the QR code"
                url={editing?.kind === 'new-number' ? `/whatsapp/clients/${editing.client.id}/numbers` : ''}
                label="Name"
                placeholder="Support"
                details="To tell the number apart. The phone number comes from WhatsApp once it's linked."
            />
        </Page>
    );
}

function NumberRow({ number }: { number: WhatsappNumber }) {
    const detail = number.phone ? `+${number.phone}` : 'Not linked yet';

    return (
        <Clickable href={`/whatsapp/numbers/${number.id}`} borderRadius="base" inlineSize="fill">
            <div className="flex items-center gap-3 p-2.5">
                <span className="flex size-9 shrink-0 items-center justify-center rounded-[10px] border border-neutral-200 bg-white">
                    <Icon source="mobile" color="subdued" />
                </span>
                <div className="min-w-0 flex-1 text-[13px] leading-5">
                    <div className="flex min-w-0 items-center gap-2">
                        <span className="truncate font-medium text-neutral-950">{number.name}</span>
                        <NumberStatusBadge status={number.status} />
                    </div>
                    <div className="truncate text-neutral-500">
                        {detail}
                        {number.display_name && ` · ${number.display_name}`}
                        {number.last_seen_at && ` · seen ${chatTime(number.last_seen_at)}`}
                    </div>
                </div>
                <Icon source="chevron-right" color="subdued" />
            </div>
        </Clickable>
    );
}
