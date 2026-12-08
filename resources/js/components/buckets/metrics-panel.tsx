import {
    Banner,
    BlockStack,
    Box,
    Collapsible,
    Divider,
    Grid,
    Icon,
    type IconType,
    InlineStack,
    MetricCard,
    Text,
} from '@xco-agency/corex-ui';
import { type ReactNode, useState } from 'react';

import { MetricChart } from '@/components/buckets/metric-chart';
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
    /** What the card and the chart show, from the parts and from the total of the period. */
    total: (metrics: BucketMetrics) => number | null;
    /** The total on the card and in the sentence under the chart. */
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
        total: ({ errors }) => errors,
        format: (value) => `${count(value)} errors`,
        formatTick: count,
        title: 'Errors in selected period',
        summary: (value, span) => `${value} requests failed over ${span}.`,
    },
];

const valuesOf = (parts: MetricsPart[], key: MetricKey) => parts.map((part) => part[key]);

/** The sparkline of a card, with the parts where nothing was recorded left out. */
const sparklineOf = (parts: MetricsPart[], key: MetricKey) =>
    valuesOf(parts, key).filter((value): value is number => value !== null);

/** The grid of the cards: six side by side, and fewer on smaller screens. */
const columns = 'repeat(auto-fit, minmax(9.5rem, 1fr))';

interface Props {
    period: MetricsPeriod;
    /** Loads after the page. */
    metrics?: BucketMetrics | null;
    /** Waits for the metrics of another period, which are the ones shown until they arrive. */
    changing?: boolean;
}

/**
 * What Cloudflare recorded about a bucket, as the Corex UI metrics dashboard: a card for each metric with its
 * sparkline, and under the cards the chart of the one that's pressed.
 */
export function MetricsPanel({ period, metrics: recorded, changing = false }: Props) {
    const [picked, setPicked] = useState<MetricKey>('storage');
    const metric = metrics.find(({ key }) => key === picked) ?? metrics[0];

    if (!recorded) {
        return (
            <Collapsible
                expanded
                framed
                separator
                content={
                    <Box padding="base">
                        <div className="h-48" />
                    </Box>
                }
            >
                <Grid columns={columns} gap="small">
                    {metrics.map((card) => (
                        <MetricCard key={card.key} title={card.label} icon={card.icon} expanded fetching />
                    ))}
                </Grid>
            </Collapsible>
        );
    }

    const { parts, partLength } = recorded;
    const total = metric.total(recorded);

    return (
        <BlockStack gap="base">
            {recorded.problem && (
                <Banner tone="critical" heading="The metrics couldn't be read">
                    {recorded.problem}
                </Banner>
            )}
            <div aria-busy={changing} className={`transition-opacity ${changing ? 'opacity-60' : ''}`}>
                <Collapsible
                    expanded
                    framed
                    separator
                    content={
                        <Box padding="base">
                            <BlockStack gap="300">
                                <InlineStack gap="200" alignItems="center">
                                    <Icon type={metric.icon} tone={metric.key === 'errors' ? 'critical' : 'info'} />
                                    <Text as="span">{metric.title}</Text>
                                </InlineStack>
                                <Divider />
                                <MetricChart
                                    parts={parts}
                                    partLength={partLength}
                                    kind={metric.key === 'storage' || metric.key === 'objects' ? 'line' : 'bars'}
                                    label={`${metric.label} over time`}
                                    values={valuesOf(parts, metric.key)}
                                    format={metric.format}
                                    formatTick={metric.formatTick}
                                />
                                <Text as="span" color="subdued">
                                    {total === null
                                        ? 'Nothing was recorded in this period.'
                                        : metric.summary(metric.figure(total), spans[period])}
                                </Text>
                                {metric.key === 'retrieved' && (
                                    <Text as="span" color="subdued">
                                        Cloudflare leaves out the transfers under 100 KB.
                                    </Text>
                                )}
                                {metric.key === 'errors' && (
                                    <ErrorsByStatus byStatus={recorded.byStatus} errors={recorded.errors} />
                                )}
                            </BlockStack>
                        </Box>
                    }
                >
                    <div role="group" aria-label="Metrics">
                        <Grid columns={columns} gap="small">
                            {metrics.map((card) => {
                                const value = card.total(recorded);
                                const sparkline = sparklineOf(parts, card.key);

                                return (
                                    <MetricCard
                                        key={card.key}
                                        id={`bucket-metric-${card.key}`}
                                        title={card.label}
                                        icon={card.icon}
                                        value={value === null ? '–' : card.figure(value)}
                                        expanded
                                        pressed={card.key === picked}
                                        onClick={() => setPicked(card.key)}
                                        sparklineData={sparkline.length > 0 ? sparkline : undefined}
                                    />
                                );
                            })}
                        </Grid>
                    </div>
                </Collapsible>
            </div>
        </BlockStack>
    );
}

function ErrorsByStatus({ byStatus, errors }: { byStatus: BucketMetrics['byStatus']; errors: number }): ReactNode {
    return (
        <BlockStack gap="200">
            <Divider />
            <Text as="h3" variant="headingSm">
                Errors by status
            </Text>
            {byStatus.length === 0 ? (
                <Text as="span" color="subdued">
                    No request failed in this period.
                </Text>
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
        </BlockStack>
    );
}
