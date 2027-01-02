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
import {
    ActivityFeed,
    activityDetails,
    type ActivityEvent,
    formatActivityDate,
} from '@/components/corex/activity-feed';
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
    created_at: string;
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
            <ActivityFeed
                title="Recent activity"
                events={history.map(mobileActivity)}
                refreshOnly={['history']}
                emptyMessage="Sign-ins and security events from your mobile devices will appear here."
                limit={10}
            />
        </Page>
    );
}

function mobileActivity(entry: Activity): ActivityEvent {
    const failed = ['Failed sign-in', 'Sign-in denied', 'Wrong approval code', 'Wrong password to unlock'].includes(
        entry.event,
    );
    const success = ['Sign-in approved', 'Device added', 'Vault unlocked'].includes(entry.event);
    const warning = ['Sign-in requested', 'Device revoked', 'Secret revealed'].includes(entry.event);
    const vault = ['Vault unlocked', 'Wrong password to unlock', 'Vault locked', 'Secret revealed'].includes(
        entry.event,
    );
    const category = vault
        ? 'Vault'
        : ['API key created', 'Password changed'].includes(entry.event)
          ? 'Security'
          : 'Mobile';

    return {
        id: String(entry.id),
        at: entry.created_at,
        title: entry.event || 'Mobile activity',
        badgeText: category,
        badgeTone: failed ? 'critical' : success ? 'success' : warning ? 'warning' : 'info',
        filter: category,
        icon: failed ? 'alert-triangle' : vault ? 'lock' : category === 'Security' ? 'key' : 'mobile',
        description: entry.device ? 'From ' + entry.device : 'Unknown device',
        details: activityDetails([
            ['Device', entry.device ?? '—'],
            ['IP address', entry.ip || '—'],
            ['Time', formatActivityDate(entry.created_at)],
        ]),
        payload: {
            id: entry.id,
            event: entry.event,
            device: entry.device,
            ip: entry.ip,
            created_at: entry.created_at,
        },
    };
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
