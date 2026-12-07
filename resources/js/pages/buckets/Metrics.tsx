import { router } from '@inertiajs/react';
import { Banner, BlockStack, Button, Card, EmptyState, Segment, Skeleton, Text } from '@xco-agency/corex-ui';

import { BucketTabs } from '@/components/buckets/bucket-tabs';
import { Breadcrumbs } from '@/components/buckets/breadcrumbs';
import { MetricChart } from '@/components/buckets/metric-chart';
import { Page } from '@/components/page';
import { type BucketMetrics, formatSize, type MetricsPeriod, metricsURL, type OpenedStorage } from '@/lib/buckets';
import { cloudflareTokensView } from '@/lib/vault';

interface Props {
    storage: OpenedStorage;
    bucket: string;
    period: MetricsPeriod;
    /** Loads after the page, and is null for storage that has no metrics. */
    metrics?: BucketMetrics | null;
}

const periods: { value: MetricsPeriod; label: string }[] = [
    { value: 'day', label: '24 hours' },
    { value: 'week', label: '7 days' },
    { value: 'month', label: '30 days' },
];

const count = (value: number) => value.toLocaleString();

export default function Metrics({ storage, bucket, period, metrics }: Props) {
    function show(period: MetricsPeriod) {
        router.get(metricsURL(storage.ref, bucket), { period }, { preserveState: true, preserveScroll: true });
    }

    return (
        <Page
            heading="Buckets"
            accessory={<Breadcrumbs storage={storage.ref} bucket={bucket} folder="" />}
            inlineSize="large"
        >
            <div className="flex flex-col gap-4 max-md:pt-2 md:pr-3">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <BucketTabs storage={storage.ref} bucket={bucket} current="metrics" />
                    {storage.hasMetrics && (
                        <Segment options={periods} value={period} onChange={show} accessibilityLabel="Period" />
                    )}
                </div>
                {!storage.hasMetrics ? (
                    <Card>
                        <EmptyState
                            heading="Metrics come from Cloudflare"
                            action={<Button href={cloudflareTokensView.href}>Open the Cloudflare tokens</Button>}
                        >
                            This bucket opens with a storage key. Add a Cloudflare token with Account Analytics Read to
                            the vault, and its buckets come with their metrics.
                        </EmptyState>
                    </Card>
                ) : !metrics ? (
                    <Loading />
                ) : (
                    <Shown metrics={metrics} />
                )}
            </div>
        </Page>
    );
}

function Shown({ metrics }: { metrics: BucketMetrics }) {
    const { parts, partLength } = metrics;
    const chart = { parts, partLength };

    return (
        <BlockStack gap="base">
            {metrics.problem && (
                <Banner tone="critical" heading="The metrics couldn't be read">
                    {metrics.problem}
                </Banner>
            )}
            <div className="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-6">
                <Figure label="Storage" value={metrics.storage === null ? '–' : formatSize(metrics.storage)} />
                <Figure label="Objects" value={metrics.objects === null ? '–' : count(metrics.objects)} />
                <Figure label="Data retrieved" value={formatSize(metrics.retrieved)} />
                <Figure label="Class A operations" value={count(metrics.classA)} />
                <Figure label="Class B operations" value={count(metrics.classB)} />
                <Figure label="Errors" value={count(metrics.errors)} />
            </div>
            <div className="grid gap-4 lg:grid-cols-2">
                <Card heading="Storage">
                    <MetricChart
                        {...chart}
                        kind="line"
                        label="Storage over time"
                        values={parts.map(({ storage }) => storage)}
                        format={formatSize}
                    />
                </Card>
                <Card heading="Data retrieved">
                    <MetricChart
                        {...chart}
                        kind="bars"
                        label="Data retrieved over time"
                        values={parts.map(({ retrieved }) => retrieved)}
                        format={formatSize}
                    />
                    <Text color="subdued" variant="bodySm">
                        Cloudflare leaves out the transfers under 100 KB.
                    </Text>
                </Card>
                <Card heading="Class A operations">
                    <MetricChart
                        {...chart}
                        kind="bars"
                        label="Class A operations over time"
                        values={parts.map(({ classA }) => classA)}
                        format={(value) => `${count(value)} operations`}
                        formatTick={count}
                    />
                </Card>
                <Card heading="Class B operations">
                    <MetricChart
                        {...chart}
                        kind="bars"
                        label="Class B operations over time"
                        values={parts.map(({ classB }) => classB)}
                        format={(value) => `${count(value)} operations`}
                        formatTick={count}
                    />
                </Card>
                <Card heading="Errors">
                    <MetricChart
                        {...chart}
                        kind="bars"
                        label="Errors over time"
                        values={parts.map(({ errors }) => errors)}
                        format={(value) => `${count(value)} errors`}
                        formatTick={count}
                    />
                </Card>
                <Card heading="Errors by status">
                    {metrics.byStatus.length === 0 ? (
                        <Text color="subdued">No request failed in this period.</Text>
                    ) : (
                        <ul className="flex flex-col gap-2 text-[13px] leading-5">
                            {metrics.byStatus.map(({ status, requests }) => (
                                <li key={status} className="flex items-center gap-3">
                                    <span className="w-12 font-medium text-neutral-950 tabular-nums">{status}</span>
                                    <span className="h-1.5 min-w-0 flex-1 overflow-hidden rounded-full bg-neutral-100">
                                        <span
                                            style={{ width: `${(requests / metrics.errors) * 100}%` }}
                                            className="block h-full rounded-full bg-red-600"
                                        />
                                    </span>
                                    <span className="w-14 text-right text-neutral-500 tabular-nums">
                                        {count(requests)}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>
            </div>
        </BlockStack>
    );
}

function Figure({ label, value }: { label: string; value: string }) {
    return (
        <Card>
            <div className="text-[13px] leading-5">
                <div className="truncate text-neutral-500">{label}</div>
                <div className="truncate text-[20px] leading-7 font-semibold text-neutral-950 tabular-nums">
                    {value}
                </div>
            </div>
        </Card>
    );
}

function Loading() {
    return (
        <div className="grid gap-4 lg:grid-cols-2">
            {[1, 2, 3, 4].map((card) => (
                <Card key={card}>
                    <BlockStack gap="base">
                        <Skeleton blockSize={20} />
                        <Skeleton blockSize={140} />
                    </BlockStack>
                </Card>
            ))}
        </div>
    );
}
