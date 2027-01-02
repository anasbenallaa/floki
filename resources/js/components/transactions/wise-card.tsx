import { router } from '@inertiajs/react';
import { Button, InlineStack } from '@xco-agency/corex-ui';
import { useState } from 'react';

import {
    ActivityFeed,
    activityDetails,
    type ActivityEvent,
    formatActivityDate,
} from '@/components/corex/activity-feed';
import { formatMoney } from '@/lib/money';
import type { WiseStatus } from '@/lib/transactions';

/** Recent syncs with Wise, with a button to sync now. */
export function WiseCard({ wise }: { wise: WiseStatus }) {
    const [syncing, setSyncing] = useState(false);

    function sync() {
        router.post(
            '/income/llc/wise-sync',
            {},
            { preserveScroll: true, onStart: () => setSyncing(true), onFinish: () => setSyncing(false) },
        );
    }

    const history =
        wise.history ??
        (wise.report ? [{ id: 0, createdAt: wise.syncedAt ?? '', eventId: undefined, report: wise.report }] : []);

    const events: ActivityEvent[] = history.map(({ id, createdAt, report }, index) => ({
        id: String(id),
        at: createdAt || null,
        title: report.error ? 'Wise sync failed' : 'Wise transactions synced',
        badgeText: report.error ? 'Failed' : 'Wise',
        badgeTone: report.error ? 'critical' : report.skipped?.length ? 'warning' : 'success',
        filter: report.error ? 'Failed' : 'Synced',
        icon: report.error ? 'alert-triangle' : 'transfer-in',
        description: report.error || 'Read new transactions from Wise.',
        details: activityDetails([
            ['Added', report.error ? null : report.added],
            ['Drafts to categorize', report.drafts > 0 ? report.drafts : null],
            ...(index === 0 ? (report.balances ?? []) : []).map((balance): [string, string] => [
                balance.account,
                formatMoney(balance.wise, balance.currency) +
                    ' in Wise' +
                    (balance.wise !== balance.floki
                        ? ', ' + formatMoney(balance.floki, balance.currency) + ' here'
                        : ''),
            ]),
            ...(report.skipped ?? []).map((line): [string, string] => ['Not added', line]),
            ['Time', formatActivityDate(createdAt)],
        ]),
        payload: { createdAt, ...report },
    }));

    return (
        <ActivityFeed
            title="Wise sync"
            description={
                wise.connected
                    ? 'New transactions are added every 3 days.'
                    : 'Set WISE_API_TOKEN on the server to add new transactions from Wise.'
            }
            events={events}
            refreshOnly={['ledger']}
            limit={2}
            emptyMessage="No Wise syncs recorded yet."
        >
            <InlineStack>
                <Button onClick={sync} disabled={!wise.connected || syncing} loading={syncing}>
                    Force sync
                </Button>
            </InlineStack>
        </ActivityFeed>
    );
}
