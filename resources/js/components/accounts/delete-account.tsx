import { useForm } from '@inertiajs/react';
import { InlineError } from '@xco-agency/corex-ui';

import { ConfirmDialog } from '@/components/confirm-dialog';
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
        <ConfirmDialog
            title={isUsed ? `${account?.name} can't be deleted` : `Delete ${account?.name ?? 'account'}?`}
            open={account !== undefined}
            onClose={onClose}
            danger={!isUsed}
            confirmLabel={isUsed ? 'OK' : 'Delete'}
            hideCancel={isUsed}
            loading={form.processing}
            onConfirm={isUsed ? onClose : submit}
            message={
                isUsed
                    ? 'Its transactions would be gone from the books. Turn off Active in its settings instead, so it no longer shows up for new transactions.'
                    : "The account is only deleted here. This can't be undone."
            }
        >
            <InlineError message={(form.errors as Record<string, string>).account} />
        </ConfirmDialog>
    );
}
