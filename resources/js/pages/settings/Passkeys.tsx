import { router } from '@inertiajs/react';
import { Banner, Button, Card, EmptyState, InlineStack, Modal, Page, Table, Text } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { AddPasskey } from '@/components/add-passkey';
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
    const [processing, setProcessing] = useState(false);

    function remove() {
        if (!removing) return;

        router.delete(`/settings/passkeys/${removing.id}`, {
            preserveScroll: true,
            onStart: () => setProcessing(true),
            onSuccess: () => setRemoving(undefined),
            onFinish: () => setProcessing(false),
        });
    }

    const addButton = (
        <Button variant="primary" disabled={!supported} onClick={() => setAdding(true)}>
            Add passkey
        </Button>
    );

    return (
        <Page heading="Passkeys" inlineSize="small">
            {!supported && (
                <Banner tone="warning">This browser can't use passkeys here. Try another browser or device.</Banner>
            )}
            <Card
                heading="Your passkeys"
                description="Log in with your fingerprint, face or screen lock instead of your password."
            >
                {passkeys.length === 0 ? (
                    <EmptyState heading="No passkeys yet" action={addButton}>
                        Add one to log in without typing your password.
                    </EmptyState>
                ) : (
                    <>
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
                        <InlineStack>{addButton}</InlineStack>
                    </>
                )}
            </Card>
            <AddPasskey open={adding} onClose={() => setAdding(false)} />
            <Modal
                heading={`Remove ${removing?.name ?? 'passkey'}?`}
                open={removing !== undefined}
                onClose={() => setRemoving(undefined)}
                primaryAction={{ content: 'Remove', destructive: true, loading: processing, onAction: remove }}
                secondaryActions={[{ content: 'Cancel', onAction: () => setRemoving(undefined) }]}
            >
                <Text>
                    You won't be able to log in with this passkey any more. Your device may still list it until you
                    delete it there too.
                </Text>
            </Modal>
        </Page>
    );
}
