import { useForm } from '@inertiajs/react';
import { Modal, Text } from '@xco-agency/corex-ui';

import type { Account } from '@/lib/accounts';

interface Props {
    account?: Account;
    onClose: () => void;
}

export function DeleteAccount({ account, onClose }: Props) {
    const form = useForm({});

    function submit() {
        if (account) {
            form.delete(`/settings/llc/accounts/${account.id}`, { preserveScroll: true, onSuccess: onClose });
        }
    }

    return (
        <Modal
            heading={`Delete ${account?.name ?? 'account'}?`}
            open={account !== undefined}
            onClose={onClose}
            primaryAction={{ content: 'Delete', destructive: true, loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Text>The account and its balances are only deleted here. This can't be undone.</Text>
        </Modal>
    );
}
