import { router, useForm } from '@inertiajs/react';
import {
    Banner,
    BlockStack,
    Button,
    Card,
    EmptyState,
    InlineStack,
    Table,
    Text,
    TextField,
} from '@xco-agency/corex-ui';

import { useConfirm, visit } from '@/components/confirm-dialog';
import { Form } from '@/components/form';
import { Page } from '@/components/page';

interface Device {
    id: number;
    name: string;
    ip: string;
    added: string;
    last_used: string;
}

interface Activity {
    id: number;
    event: string;
    device: string | null;
    ip: string;
    when: string;
}

interface Props {
    devices: Device[];
    waiting: Device[];
    history: Activity[];
}

export default function MobileDevices({ devices, waiting, history }: Props) {
    const confirm = useConfirm();

    function revoke(device: Device) {
        confirm({
            title: `Revoke ${device.name}?`,
            message: 'This phone is signed out right away and has to be approved again.',
            danger: true,
            confirmLabel: 'Revoke',
            onConfirm: () => visit((callbacks) => router.delete(`/settings/devices/${device.id}`, callbacks)),
        });
    }

    return (
        <Page heading="Mobile devices" inlineSize="small">
            {waiting.map((request) => (
                <Request key={request.id} request={request} />
            ))}
            <Card heading="Signed-in devices">
                {devices.length === 0 ? (
                    <EmptyState heading="No devices yet">
                        Sign in from the Floki app on your iPhone, then approve it here.
                    </EmptyState>
                ) : (
                    <Table>
                        <Table.HeaderRow>
                            <Table.HeaderCell listSlot="primary">Device</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Last used</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">IP address</Table.HeaderCell>
                            <Table.HeaderCell listSlot="inline">
                                <Text accessibilityVisibility="exclusive">Actions</Text>
                            </Table.HeaderCell>
                        </Table.HeaderRow>
                        <Table.Body>
                            {devices.map((device) => (
                                <Table.Row key={device.id}>
                                    <Table.Cell>{device.name}</Table.Cell>
                                    <Table.Cell>{device.last_used}</Table.Cell>
                                    <Table.Cell>{device.ip}</Table.Cell>
                                    <Table.Cell>
                                        <Button variant="tertiary" tone="critical" onClick={() => revoke(device)}>
                                            Revoke
                                        </Button>
                                    </Table.Cell>
                                </Table.Row>
                            ))}
                        </Table.Body>
                    </Table>
                )}
            </Card>
            {history.length > 0 && (
                <Card heading="Recent activity">
                    <Table>
                        <Table.HeaderRow>
                            <Table.HeaderCell listSlot="primary">Event</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Device</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">IP address</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">When</Table.HeaderCell>
                        </Table.HeaderRow>
                        <Table.Body>
                            {history.map((entry) => (
                                <Table.Row key={entry.id}>
                                    <Table.Cell>{entry.event}</Table.Cell>
                                    <Table.Cell>{entry.device ?? '—'}</Table.Cell>
                                    <Table.Cell>{entry.ip}</Table.Cell>
                                    <Table.Cell>{entry.when}</Table.Cell>
                                </Table.Row>
                            ))}
                        </Table.Body>
                    </Table>
                </Card>
            )}
        </Page>
    );
}

function Request({ request }: { request: Device }) {
    const form = useForm({ code: '' });
    const path = `/settings/devices/requests/${request.id}`;
    const complete = /^\d{6}$/.test(form.data.code);

    function submit() {
        if (complete) form.put(path);
    }

    return (
        <Card heading={`${request.name} wants to sign in`}>
            <Form processing={form.processing} onSubmit={submit}>
                <BlockStack gap="base">
                    <Banner tone="warning">
                        Your password was used from {request.ip} ({request.added}). Approve only if this phone is in
                        your hand. Otherwise deny it and change your password.
                    </Banner>
                    <TextField
                        label="Code shown on the phone"
                        value={form.data.code}
                        onChange={(code) => form.setData('code', code)}
                        error={form.errors.code}
                        autoComplete="off"
                        required
                    />
                    <InlineStack gap="200">
                        <Button variant="primary" disabled={!complete} loading={form.processing} onClick={submit}>
                            Approve
                        </Button>
                        <Button tone="critical" onClick={() => router.delete(path)}>
                            Deny
                        </Button>
                    </InlineStack>
                </BlockStack>
            </Form>
        </Card>
    );
}
