import { useForm } from '@inertiajs/react';
import { InlineError, Modal, Text } from '@xco-agency/corex-ui';

import type { Account } from '@/lib/accounts';

interface Props {
    account?: Account;
    onClose: () => void;
}

export function DeleteAccount({ account, onClose }: Props) {
    const form = useForm({});
    const isUsed = account?.has_transactions ?? false;

    function submit() {
        if (account) {
            form.delete(`/settings/llc/accounts/${account.id}`, { preserveScroll: true, onSuccess: onClose });
        }
    }

    return (
        <Modal
            heading={isUsed ? `${account?.name} can't be deleted` : `Delete ${account?.name ?? 'account'}?`}
            open={account !== undefined}
            onClose={onClose}
            primaryAction={
                isUsed
                    ? { content: 'OK', onAction: onClose }
                    : { content: 'Delete', destructive: true, loading: form.processing, onAction: submit }
            }
            secondaryActions={isUsed ? [] : [{ content: 'Cancel', onAction: onClose }]}
        >
            <Text>
                {isUsed
                    ? 'Its transactions would be gone from the books. Turn off Active in its settings instead, so it no longer shows up for new transactions.'
                    : "The account is only deleted here. This can't be undone."}
            </Text>
            <InlineError message={(form.errors as Record<string, string>).account} />
        </Modal>
    );
}
