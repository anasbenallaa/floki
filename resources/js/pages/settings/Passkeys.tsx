import { Banner, Button, Card, EmptyState, Table, Text } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { AddPasskey } from '@/components/add-passkey';
import { Page } from '@/components/page';
import { RemovePasskey } from '@/components/remove-passkey';
import { usePasskeySupport } from '@/lib/passkeys';

interface Passkey {
    id: number;
    name: string;
    added: string;
    last_used: string | null;
}

export default function Passkeys({ passkeys }: { passkeys: Passkey[] }) {
    const supported = usePasskeySupport();
    const [adding, setAdding] = useState(false);
    const [removing, setRemoving] = useState<Passkey>();

    return (
        <Page
            heading="Passkeys"
            inlineSize="small"
            primaryAction={{ label: 'Add passkey', disabled: !supported, onClick: () => setAdding(true) }}
        >
            {!supported && (
                <Banner tone="warning">This browser can't use passkeys here. Try another browser or device.</Banner>
            )}
            <Card
                heading="Your passkeys"
                description="Log in with your fingerprint, face or screen lock instead of your password."
            >
                {passkeys.length === 0 ? (
                    <EmptyState heading="No passkeys yet">Add one to log in without typing your password.</EmptyState>
                ) : (
                    <Table>
                        <Table.HeaderRow>
                            <Table.HeaderCell listSlot="primary">Name</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Added</Table.HeaderCell>
                            <Table.HeaderCell listSlot="labeled">Last used</Table.HeaderCell>
                            <Table.HeaderCell listSlot="inline">
                                <Text accessibilityVisibility="exclusive">Actions</Text>
                            </Table.HeaderCell>
                        </Table.HeaderRow>
                        <Table.Body>
                            {passkeys.map((passkey) => (
                                <Table.Row key={passkey.id}>
                                    <Table.Cell>{passkey.name}</Table.Cell>
                                    <Table.Cell>{passkey.added}</Table.Cell>
                                    <Table.Cell>{passkey.last_used ?? 'Never'}</Table.Cell>
                                    <Table.Cell>
                                        <Button
                                            variant="tertiary"
                                            tone="critical"
                                            icon="delete"
                                            accessibilityLabel={`Remove ${passkey.name}`}
                                            onClick={() => setRemoving(passkey)}
                                        />
                                    </Table.Cell>
                                </Table.Row>
                            ))}
                        </Table.Body>
                    </Table>
                )}
            </Card>
            <AddPasskey open={adding} onClose={() => setAdding(false)} />
            <RemovePasskey passkey={removing} onClose={() => setRemoving(undefined)} />
        </Page>
    );
}
