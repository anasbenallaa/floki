import { router } from '@inertiajs/react';
import { Banner, Button, Card, InlineStack } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { formatMoney } from '@/lib/money';
import type { WiseStatus } from '@/lib/transactions';

/** What the last sync with Wise did, with a button to sync now. */
export function WiseCard({ wise }: { wise: WiseStatus }) {
    const [syncing, setSyncing] = useState(false);
    const { report, syncedAt } = wise;

    function sync() {
        router.post(
            '/income/llc/wise-sync',
            {},
            { preserveScroll: true, onStart: () => setSyncing(true), onFinish: () => setSyncing(false) },
        );
    }

    return (
        <Card heading="Wise sync">
            <div className="flex flex-col gap-2 text-[13px] leading-5 text-neutral-500">
                <p>
                    {wise.connected
                        ? 'New transactions are added every 3 days.'
                        : 'Set WISE_API_TOKEN on the server to add new transactions from Wise.'}
                </p>
                {syncedAt && (
                    <p>
                        Last sync:{' '}
                        {new Date(syncedAt).toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'short' })}
                    </p>
                )}
                {report?.error ? (
                    <Banner tone="critical" heading="The last sync failed">
                        {report.error}
                    </Banner>
                ) : (
                    report && (
                        <p>
                            Added: {report.added}
                            {report.drafts > 0 && `, with ${report.drafts} in drafts to categorize`}
                        </p>
                    )
                )}
                {report?.balances.map((balance) => (
                    <p key={balance.account}>
                        {balance.account}: {formatMoney(balance.wise, balance.currency)} in Wise
                        {balance.wise !== balance.floki && `, ${formatMoney(balance.floki, balance.currency)} here`}
                    </p>
                ))}
                {report && report.skipped.length > 0 && (
                    <div>
                        <p>Not added:</p>
                        <ul className="list-disc pl-4">
                            {report.skipped.map((line, index) => (
                                <li key={index}>{line}</li>
                            ))}
                        </ul>
                    </div>
                )}
            </div>
            <InlineStack>
                <Button onClick={sync} disabled={!wise.connected || syncing} loading={syncing}>
                    Force sync
                </Button>
            </InlineStack>
        </Card>
    );
}
