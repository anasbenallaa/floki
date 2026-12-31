import { Banner, Card } from '@xco-agency/corex-ui';

import type { StripeStatus } from '@/lib/transactions';

/** What the last Stripe webhook event did, and how many Stripe drafts wait for a category. */
export function StripeCard({ stripe }: { stripe: StripeStatus }) {
    const { report, lastEventAt } = stripe;

    return (
        <Card heading="Stripe sync">
            <div className="flex flex-col gap-2 text-[13px] leading-5 text-neutral-500">
                <p>
                    {stripe.connected
                        ? 'Payments, payouts, and refunds are added automatically via webhook.'
                        : 'Set STRIPE_WEBHOOK_SECRET on the server to receive Stripe webhooks.'}
                </p>
                {stripe.connected && !stripe.hasApiKey && (
                    <p>Set STRIPE_API_KEY (read-only) to also record Stripe processing fees automatically.</p>
                )}
                {lastEventAt && (
                    <p>
                        Last event:{' '}
                        {new Date(lastEventAt).toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'short' })}
                    </p>
                )}
                {report?.error ? (
                    <Banner tone="critical" heading="The last webhook failed">
                        {report.error}
                    </Banner>
                ) : (
                    report && (
                        <p>
                            Last event ({report.eventType}): added {report.added}
                            {report.drafts > 0 && `, with ${report.drafts} in drafts to categorize`}
                        </p>
                    )
                )}
                {stripe.openDrafts > 0 && (
                    <p>
                        {stripe.openDrafts === 1
                            ? '1 Stripe transaction in drafts to categorize.'
                            : `${stripe.openDrafts} Stripe transactions in drafts to categorize.`}
                    </p>
                )}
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
        </Card>
    );
}
