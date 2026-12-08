import { Banner, BlockStack, Icon, type IconType, Skeleton, Text } from '@xco-agency/corex-ui';
import { type ReactNode, useState } from 'react';

import { MetricChart, Sparkline } from '@/components/buckets/metric-chart';
import { type BucketMetrics, formatSize, type MetricsPart, type MetricsPeriod } from '@/lib/buckets';

type MetricKey = 'storage' | 'objects' | 'retrieved' | 'classA' | 'classB' | 'errors';

const count = (value: number) => value.toLocaleString();

const spans: Record<MetricsPeriod, string> = {
    day: 'the last 24 hours',
    week: 'the last 7 days',
    month: 'the last 30 days',
};

interface Metric {
    key: MetricKey;
    label: string;
    icon: IconType;
    /** A line for what the bucket holds, and a bar for each part for what happened in it. */
    kind: 'line' | 'bars';
    /** What the cell and the chart show, from the parts and from the total of the period. */
    total: (metrics: BucketMetrics) => number | null;
    /** The total in the cell and the sentence under the chart. */
    figure: (value: number) => string;
    /** One part in the tooltip of the chart. */
    format: (value: number) => string;
    formatTick?: (value: number) => string;
    /** The title of the chart, and the sentence under it. */
    title: string;
    summary: (figure: string, span: string) => string;
}

const operations = (value: number) => `${count(value)} operations`;

const metrics: Metric[] = [
    {
        key: 'storage',
        figure: formatSize,
        label: 'Storage',
        icon: 'database',
        kind: 'line',
        total: ({ storage }) => storage,
        format: formatSize,
        title: 'Storage trend for selected period',
        summary: (value, span) => `The bucket holds ${value} now, and the chart shows what it held over ${span}.`,
    },
    {
        key: 'objects',
        figure: count,
        label: 'Objects',
        icon: 'file',
        kind: 'line',
        total: ({ objects }) => objects,
        format: (value) => `${count(value)} objects`,
        formatTick: count,
        title: 'Objects trend for selected period',
        summary: (value, span) =>
            `The bucket holds ${value} objects now, and the chart shows what it held over ${span}.`,
    },
    {
        key: 'retrieved',
        figure: formatSize,
        label: 'Data retrieved',
        icon: 'download',
        kind: 'bars',
        total: ({ retrieved }) => retrieved,
        format: formatSize,
        title: 'Data retrieved in selected period',
        summary: (value, span) => `${value} was downloaded from the bucket over ${span}.`,
    },
    {
        key: 'classA',
        figure: count,
        label: 'Class A operations',
        icon: 'import',
        kind: 'bars',
        total: ({ classA }) => classA,
        format: operations,
        formatTick: count,
        title: 'Class A operations in selected period',
        summary: (value, span) => `${value} operations that write or list over ${span}.`,
    },
    {
        key: 'classB',
        figure: count,
        label: 'Class B operations',
        icon: 'view',
        kind: 'bars',
        total: ({ classB }) => classB,
        format: operations,
        formatTick: count,
        title: 'Class B operations in selected period',
        summary: (value, span) => `${value} operations that read over ${span}.`,
    },
    {
        key: 'errors',
        figure: count,
        label: 'Errors',
        icon: 'alert-circle',
        kind: 'bars',
        total: ({ errors }) => errors,
        format: (value) => `${count(value)} errors`,
        formatTick: count,
        title: 'Errors in selected period',
        summary: (value, span) => `${value} requests failed over ${span}.`,
    },
];

const valuesOf = (parts: MetricsPart[], key: MetricKey) => parts.map((part) => part[key]);

interface Props {
    period: MetricsPeriod;
    /** Loads after the page. */
    metrics?: BucketMetrics | null;
    /** Waits for the metrics of another period, which are the ones shown until they arrive. */
    changing?: boolean;
}

/** What Cloudflare recorded about a bucket: a cell for each metric with its shape, and the chart of the one picked. */
export function MetricsPanel({ period, metrics: recorded, changing = false }: Props) {
    const [picked, setPicked] = useState<MetricKey>('storage');
    const metric = metrics.find(({ key }) => key === picked) ?? metrics[0];

    if (!recorded) return <Loading />;

    const { parts, partLength } = recorded;
    const total = metric.total(recorded);

    return (
        <BlockStack gap="base">
            {recorded.problem && (
                <Banner tone="critical" heading="The metrics couldn't be read">
                    {recorded.problem}
                </Banner>
            )}
            <section
                aria-busy={changing}
                className={`overflow-hidden rounded-xl border border-neutral-200 bg-white transition-opacity ${changing ? 'opacity-60' : ''}`}
            >
                {/* Phones scroll along the cells, as there's no room to put them side by side... */}
                <div
                    role="group"
                    aria-label="Metrics"
                    className="flex snap-x overflow-x-auto overscroll-x-contain border-b border-neutral-200"
                >
                    {metrics.map((cell) => {
                        const value = cell.total(recorded);
                        const isPicked = cell.key === picked;

                        return (
                            <button
                                key={cell.key}
                                type="button"
                                aria-pressed={isPicked}
                                onClick={(event) => {
                                    setPicked(cell.key);
                                    event.currentTarget.scrollIntoView({
                                        block: 'nearest',
                                        inline: 'nearest',
                                        behavior: 'smooth',
                                    });
                                }}
                                className={`focus-ring flex min-w-40 flex-1 shrink-0 snap-start flex-col gap-1 border-r border-neutral-200 p-3 text-left transition-colors last:border-r-0 sm:p-4 ${isPicked ? 'bg-neutral-100' : 'hover:bg-neutral-50'}`}
                            >
                                <span className="flex items-center gap-1.5 text-[13px] leading-5 text-neutral-500">
                                    <Icon source={cell.icon} color="subdued" />
                                    <span className="truncate">{cell.label}</span>
                                </span>
                                <span className="truncate text-[20px] leading-7 font-semibold text-neutral-950 tabular-nums">
                                    {value === null ? '–' : cell.figure(value)}
                                </span>
                                <Sparkline values={valuesOf(parts, cell.key)} kind={cell.kind} />
                            </button>
                        );
                    })}
                </div>
                <div className="flex flex-col gap-3 p-4">
                    <Text variant="headingSm" as="h2">
                        {metric.title}
                    </Text>
                    <MetricChart
                        parts={parts}
                        partLength={partLength}
                        kind={metric.kind}
                        label={`${metric.label} over time`}
                        values={valuesOf(parts, metric.key)}
                        format={metric.format}
                        formatTick={metric.formatTick}
                    />
                    <Text color="subdued" variant="bodySm">
                        {total === null
                            ? 'Nothing was recorded in this period.'
                            : metric.summary(metric.figure(total), spans[period])}
                    </Text>
                    {metric.key === 'retrieved' && (
                        <Text color="subdued" variant="bodySm">
                            Cloudflare leaves out the transfers under 100 KB.
                        </Text>
                    )}
                    {metric.key === 'errors' && (
                        <ErrorsByStatus byStatus={recorded.byStatus} errors={recorded.errors} />
                    )}
                </div>
            </section>
        </BlockStack>
    );
}

function ErrorsByStatus({ byStatus, errors }: { byStatus: BucketMetrics['byStatus']; errors: number }): ReactNode {
    return (
        <div className="flex flex-col gap-2 border-t border-neutral-200 pt-3">
            <Text variant="headingSm" as="h3">
                Errors by status
            </Text>
            {byStatus.length === 0 ? (
                <Text color="subdued">No request failed in this period.</Text>
            ) : (
                <ul className="flex flex-col gap-2 text-[13px] leading-5">
                    {byStatus.map(({ status, requests }) => (
                        <li key={status} className="flex items-center gap-3">
                            <span className="w-12 font-medium text-neutral-950 tabular-nums">{status}</span>
                            <span className="h-1.5 min-w-0 flex-1 overflow-hidden rounded-full bg-neutral-100">
                                <span
                                    style={{ width: `${(requests / errors) * 100}%` }}
                                    className="block h-full rounded-full bg-red-600"
                                />
                            </span>
                            <span className="w-14 text-right text-neutral-500 tabular-nums">{count(requests)}</span>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}

function Loading() {
    return (
        <div className="overflow-hidden rounded-xl border border-neutral-200 bg-white">
            <div className="flex border-b border-neutral-200">
                {metrics.map(({ key }) => (
                    <div key={key} className="min-w-40 flex-1 border-r border-neutral-200 p-4 last:border-r-0">
                        <BlockStack gap="base">
                            <Skeleton blockSize={16} />
                            <Skeleton blockSize={28} />
                        </BlockStack>
                    </div>
                ))}
            </div>
            <div className="p-4">
                <Skeleton blockSize={180} />
            </div>
        </div>
    );
}
