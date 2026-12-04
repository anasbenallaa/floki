import { router } from '@inertiajs/react';
import { BlockStack, Card, Segment, Table, Text } from '@xco-agency/corex-ui';

import { ResponseChart } from '@/components/response-chart';
import { StatusBadge } from '@/components/status-badge';
import { StatusBar } from '@/components/status-bar';
import { StatusDot } from '@/components/status-dot';
import {
    type Change,
    formatResponseTime,
    formatUptime,
    type History,
    type Monitor,
    type Period,
    typeLabel,
} from '@/lib/uptime';

const periods: { value: Period; label: string; start: string }[] = [
    { value: 'hour', label: '1 hour', start: '1 hour ago' },
    { value: 'day', label: '24 hours', start: '24 hours ago' },
    { value: 'week', label: '7 days', start: '7 days ago' },
];

interface Props {
    monitor: Monitor;
    period: Period;
    history: History;
    checkedAt: string;
}

export function MonitorDetails({ monitor, period, history, checkedAt }: Props) {
    function show(period: Period) {
        router.get(
            window.location.pathname,
            { period },
            { only: ['period', 'history'], preserveState: true, preserveScroll: true, replace: true },
        );
    }

    return (
        <BlockStack gap="base">
            <div className="flex items-center justify-between gap-4">
                <p className="truncate text-[13px] text-neutral-500">{monitor.address || typeLabel(monitor.type)}</p>
                <div className="shrink-0">
                    <Segment options={periods} value={period} onChange={show} accessibilityLabel="Period" />
                </div>
            </div>
            <Card>
                <div className="flex items-start gap-6 max-sm:flex-col-reverse max-sm:gap-3">
                    <div className="w-full min-w-0 sm:flex-1">
                        <StatusBar parts={history.parts} partLength={history.partLength} />
                        <div className="mt-2 flex items-center justify-between gap-2 text-[12px] leading-4 text-neutral-500 tabular-nums">
                            {periods.find(({ value }) => value === period)?.start}
                            <span className="flex items-center gap-2">
                                <span className="size-2 shrink-0">
                                    <StatusDot status={monitor.status} live />
                                </span>
                                Live, {new Date(checkedAt).toLocaleTimeString()}
                            </span>
                        </div>
                    </div>
                    {/* As high as the bar, which is larger than badges can be... */}
                    <div role="status" className="[zoom:1.6]">
                        <StatusBadge status={monitor.status} />
                    </div>
                </div>
            </Card>
            <Card>
                <dl className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5">
                    <Figure label="Response" period="Now" value={formatResponseTime(monitor.responseTime)} />
                    <Figure
                        label="Average response"
                        period="24 hours"
                        value={formatResponseTime(monitor.dayResponseTime)}
                    />
                    <Figure label="Uptime" period="24 hours" value={formatUptime(monitor.dayUptime)} />
                    <Figure label="Uptime" period="30 days" value={formatUptime(monitor.monthUptime)} />
                    <Figure label="Uptime" period="1 year" value={formatUptime(monitor.yearUptime)} />
                </dl>
            </Card>
            <Card heading="Response time">
                {history.parts.some(({ responseTime }) => responseTime !== null) ? (
                    <ResponseChart parts={history.parts} partLength={history.partLength} />
                ) : (
                    <Text color="subdued">There were no responses in this period.</Text>
                )}
            </Card>
            <Changes changes={history.changes} now={checkedAt} />
        </BlockStack>
    );
}

function Figure({ label, period, value }: { label: string; period: string; value: string }) {
    return (
        <div>
            <dt className="text-[13px] leading-5">
                <span className="block font-medium text-neutral-950">{label}</span>
                <span className="block text-neutral-500">{period}</span>
            </dt>
            <dd className="mt-1 text-xl font-semibold text-neutral-950">{value}</dd>
        </div>
    );
}

function Changes({ changes, now }: { changes: Change[]; now: string }) {
    return (
        <Card heading="Status changes">
            {changes.length === 0 ? (
                <Text color="subdued">This app records the status every 30 seconds, and starts with the next one.</Text>
            ) : (
                <Table>
                    <Table.HeaderRow>
                        <Table.HeaderCell listSlot="primary">Status</Table.HeaderCell>
                        <Table.HeaderCell listSlot="labeled">Since</Table.HeaderCell>
                        <Table.HeaderCell listSlot="labeled">Lasted</Table.HeaderCell>
                    </Table.HeaderRow>
                    <Table.Body>
                        {changes.map(({ status, at, until }) => (
                            <Table.Row key={at}>
                                <Table.Cell>
                                    <StatusBadge status={status} />
                                </Table.Cell>
                                <Table.Cell>
                                    {new Date(at).toLocaleString(undefined, {
                                        dateStyle: 'medium',
                                        timeStyle: 'short',
                                    })}
                                </Table.Cell>
                                <Table.Cell>
                                    {duration(at, until ?? now)}
                                    {!until && ' so far'}
                                </Table.Cell>
                            </Table.Row>
                        ))}
                    </Table.Body>
                </Table>
            )}
        </Card>
    );
}

const units = [
    { unit: 'day', length: 86400 },
    { unit: 'hour', length: 3600 },
    { unit: 'minute', length: 60 },
    { unit: 'second', length: 1 },
];

/** The two largest units, like 2 hours 5 minutes. */
function duration(from: string, to: string) {
    const seconds = Math.max(0, Math.round((new Date(to).getTime() - new Date(from).getTime()) / 1000));
    const largest = units.findIndex(({ length }) => seconds >= length);

    if (largest === -1) return 'Less than a second';

    return units
        .slice(largest, largest + 2)
        .map(({ unit, length }, index) => ({
            unit,
            count: Math.floor((index === 0 ? seconds : seconds % units[largest].length) / length),
        }))
        .filter(({ count }) => count > 0)
        .map(({ unit, count }) => count.toLocaleString(undefined, { style: 'unit', unit, unitDisplay: 'long' }))
        .join(' ');
}
