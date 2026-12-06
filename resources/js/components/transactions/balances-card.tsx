import { Button, Card, InlineStack } from '@xco-agency/corex-ui';

import { AccountList } from '@/components/accounts/accounts-card';
import type { Account, Rates } from '@/lib/accounts';

/** What the accounts of LLC settings hold, by the transactions. */
export function BalancesCard({ accounts, rates }: { accounts: Account[]; rates?: Rates }) {
    return (
        <Card heading="Balances">
            {accounts.length > 0 ? (
                <AccountList accounts={accounts} rates={rates} compact />
            ) : (
                <p className="text-[13px] leading-5 text-neutral-500">
                    The banks and payment processors of the company show up here once they're in LLC settings.
                </p>
            )}
            <InlineStack>
                <Button href="/settings/llc">{accounts.length > 0 ? 'Change accounts' : 'Add accounts'}</Button>
            </InlineStack>
        </Card>
    );
}
