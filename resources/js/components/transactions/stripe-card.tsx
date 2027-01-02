import {
    ActivityFeed,
    activityDetails,
    type ActivityEvent,
    formatActivityDate,
} from '@/components/corex/activity-feed';
import type { StripeStatus } from '@/lib/transactions';

/** Recent Stripe webhook events, and how many Stripe drafts wait for a category. */
export function StripeCard({ stripe }: { stripe: StripeStatus }) {
    const history =
        stripe.history ??
        (stripe.report
            ? [{ id: 0, createdAt: stripe.lastEventAt ?? '', eventId: undefined, report: stripe.report }]
            : []);

    const events: ActivityEvent[] = history.map(({ id, createdAt, eventId, report }) => ({
        id: String(id),
        at: createdAt || null,
        title: report.error ? 'Stripe webhook failed' : 'Stripe event processed',
        badgeText: report.error ? 'Failed' : 'Stripe',
        badgeTone: report.error ? 'critical' : report.skipped?.length ? 'warning' : 'success',
        filter: report.error ? 'Failed' : 'Processed',
        icon: report.error ? 'alert-triangle' : 'payment',
        description: report.error || report.eventType,
        details: activityDetails([
            ['Event', eventId || report.eventType],
            ['Added', report.error ? null : report.added],
            ['Drafts to categorize', report.drafts > 0 ? report.drafts : null],
            ...(report.skipped ?? []).map((line): [string, string] => ['Not added', line]),
            ['Time', formatActivityDate(createdAt)],
        ]),
        payload: { eventId: eventId ?? null, createdAt, ...report },
    }));

    return (
        <ActivityFeed
            title="Stripe sync"
            events={events}
            refreshOnly={['ledger']}
            limit={2}
            emptyMessage="No Stripe webhook events recorded yet."
            before={
                <div className="flex flex-col gap-2 text-[13px] leading-5 text-neutral-500">
                    <p>
                        {stripe.connected
                            ? 'Payments, payouts, and refunds are added automatically via webhook.'
                            : 'Set STRIPE_WEBHOOK_SECRET on the server to receive Stripe webhooks.'}
                    </p>
                    {stripe.connected && !stripe.hasApiKey && (
                        <p>Set STRIPE_API_KEY (read-only) to also record Stripe processing fees automatically.</p>
                    )}
                    {stripe.openDrafts > 0 && (
                        <p>
                            {stripe.openDrafts === 1
                                ? '1 Stripe transaction in drafts to categorize.'
                                : stripe.openDrafts + ' Stripe transactions in drafts to categorize.'}
                        </p>
                    )}
                </div>
            }
        />
    );
}
