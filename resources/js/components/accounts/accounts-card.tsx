import { Badge, Button, Card, EmptyState, InlineStack } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { AccountDialog } from '@/components/accounts/account-dialog';
import { AccountLogo } from '@/components/accounts/account-logo';
import { DeleteAccount } from '@/components/accounts/delete-account';
import {
    type Account,
    balanceInDollars,
    balanceOf,
    groupAccounts,
    providers,
    type Rates,
    totalInDollars,
} from '@/lib/accounts';
import { formatDate } from '@/lib/dates';
import { formatMoney } from '@/lib/money';

interface Props {
    accounts: Account[];
    rates?: Rates;
}

export function AccountsCard({ accounts, rates }: Props) {
    const [dialog, setDialog] = useState<{ key: number; account?: Account; open: boolean }>({ key: 0, open: false });
    const [deleting, setDeleting] = useState<Account>();

    const open = (account?: Account) => setDialog({ key: dialog.key + 1, account, open: true });
    const close = () => setDialog({ ...dialog, open: false });

    const addButton = <Button onClick={() => open()}>Add account</Button>;

    return (
        <Card
            heading="Banks and payment processors"
            description="Where the company keeps its money, with one account for every currency."
        >
            {accounts.length === 0 ? (
                <EmptyState heading="No accounts yet" action={addButton}>
                    Add the banks and payment processors of your company to see their balances here.
                </EmptyState>
            ) : (
                <>
                    <div className="flex flex-col gap-3">
                        {groupAccounts(accounts).map((group) => (
                            <AccountGroup key={group[0].id} accounts={group} rates={rates} onEdit={open} />
                        ))}
                    </div>
                    <InlineStack>{addButton}</InlineStack>
                </>
            )}
            <AccountDialog
                key={dialog.key}
                account={dialog.account}
                open={dialog.open}
                onClose={close}
                onDelete={(account) => {
                    close();
                    setDeleting(account);
                }}
            />
            <DeleteAccount account={deleting} onClose={() => setDeleting(undefined)} />
        </Card>
    );
}

interface GroupProps extends Props {
    onEdit: (account: Account) => void;
}

/** Two or more accounts of a provider share its logo and have a total. */
function AccountGroup({ accounts, rates, onEdit }: GroupProps) {
    const [{ provider, type }] = accounts;
    const isShared = provider !== null && accounts.length > 1;
    const total = totalInDollars(accounts, rates);
    const isExact = accounts.every(({ currency }) => currency === 'USD');

    return (
        <section className="rounded-xl border border-neutral-200 text-[13px] leading-5">
            {isShared && (
                <header className="flex items-center gap-3 border-b border-neutral-200 p-3">
                    <AccountLogo provider={provider} type={type} />
                    <h3 className="flex-1 font-semibold text-neutral-950">{providers[provider].name}</h3>
                    {total !== undefined && (
                        <p className="text-neutral-500">
                            Combined {!isExact && '≈ '}
                            <span className="font-semibold text-neutral-950 tabular-nums">
                                {formatMoney(total, 'USD')}
                            </span>
                        </p>
                    )}
                </header>
            )}
            <ul className="divide-y divide-neutral-200">
                {accounts.map((account) => (
                    <li key={account.id} className="flex items-center gap-3 p-3">
                        {!isShared && <AccountLogo provider={provider} type={type} />}
                        <AccountDetails account={account} rates={rates} />
                        <Button
                            variant="tertiary"
                            icon="edit"
                            accessibilityLabel={`Edit ${account.name}`}
                            onClick={() => onEdit(account)}
                        />
                    </li>
                ))}
            </ul>
        </section>
    );
}

function AccountDetails({ account, rates }: { account: Account; rates?: Rates }) {
    const dollars = account.currency === 'USD' ? undefined : balanceInDollars(account, rates);

    return (
        <>
            <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                    <span className="font-medium break-words text-neutral-950">{account.name}</span>
                    <Badge>{account.type === 'bank' ? 'Bank' : 'Processor'}</Badge>
                    {!account.is_active && <Badge>Inactive</Badge>}
                </div>
                <p className="text-neutral-500">
                    {account.statement_on
                        ? `Statement of ${formatDate(account.statement_on)}`
                        : 'No statement balance entered'}
                </p>
            </div>
            <div className="text-right tabular-nums">
                <p className="font-semibold text-neutral-950">{formatMoney(balanceOf(account), account.currency)}</p>
                {dollars !== undefined && <p className="text-neutral-500">≈ {formatMoney(dollars, 'USD')}</p>}
            </div>
        </>
    );
}
