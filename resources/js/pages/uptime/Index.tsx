import { Link, router, usePoll } from '@inertiajs/react';
import { BlockStack, Card, EmptyState, Skeleton } from '@xco-agency/corex-ui';
import { useRef } from 'react';

import { MonitorDetails } from '@/components/monitor-details';
import { Page } from '@/components/page';
import { StatusBadge } from '@/components/status-badge';
import { RecentStatuses } from '@/components/status-bar';
import { StatusDot } from '@/components/status-dot';
import {
    formatUptime,
    groupMonitors,
    type History,
    keepMonitors,
    type Monitor,
    type Period,
    type Status,
    typeLabel,
    type Uptime,
} from '@/lib/uptime';

interface Props {
    /** Empty for all monitors. */
    type: string;
    /** The ID of the monitor that's open, with its history. */
    monitor: string | null;
    period: Period | null;
    history: History | null;
    uptime?: Uptime;
}

const seconds = 1000;

export default function UptimePage({ type, monitor: id, period, history, uptime }: Props) {
    useLiveUptime();

    const monitor = uptime?.monitors.find((monitor) => monitor.id === id);
    const backToType = { label: typeLabel(type), href: `/uptime/${type}`, visit: uptime && keepMonitors };

    return (
        <Page
            heading={id !== null ? (monitor?.name ?? 'Monitor') : type ? typeLabel(type) : 'Uptime'}
            backTo={id === null ? undefined : backToType}
        >
            {!uptime ? (
                <Loading />
            ) : uptime.problem ? (
                <Card>
                    <EmptyState heading="Status unknown">{uptime.problem} This page keeps trying.</EmptyState>
                </Card>
            ) : id === null ? (
                <Monitors
                    type={type}
                    monitors={uptime.monitors.filter((monitor) => !type || monitor.type === type)}
                    checkedAt={uptime.checkedAt}
                />
            ) : monitor && period && history ? (
                <MonitorDetails monitor={monitor} period={period} history={history} checkedAt={uptime.checkedAt} />
            ) : (
                <Card>
                    <EmptyState heading="Monitor not found">It was paused or deleted in Uptime Kuma.</EmptyState>
                </Card>
            )}
        </Page>
    );
}

function useLiveUptime() {
    const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

    // What the app last said may be wrong by now...
    function forget() {
        router.replaceProp('uptime', {
            monitors: [],
            problem: "This app isn't answering, so your server or your internet connection may be down.",
            checkedAt: '',
        } satisfies Uptime);

        return false;
    }

    usePoll(
        10 * seconds,
        {
            only: ['uptime', 'history'],
            onCancelToken: ({ cancel }) => {
                // Browsers wait minutes for a server that's off...
                timer.current = setTimeout(() => {
                    cancel();
                    forget();
                }, 8 * seconds);
            },
            onNetworkError: forget,
            onHttpException: forget,
            onFinish: () => clearTimeout(timer.current),
        },
        { mode: 'rest', background: 'pause' },
    );
}

function Monitors({ type, monitors, checkedAt }: { type: string; monitors: Monitor[]; checkedAt: string }) {
    if (monitors.length === 0) {
        return (
            <Card>
                <EmptyState heading={type ? 'No monitors of this type' : 'No monitors yet'}>
                    Add the servers and websites to watch in Uptime Kuma, and they show up here.
                </EmptyState>
            </Card>
        );
    }

    return (
        <BlockStack gap="base">
            <Summary monitors={monitors} checkedAt={checkedAt} />
            {type ? (
                <MonitorList monitors={monitors} />
            ) : (
                groupMonitors(monitors)
                    .sort((a, b) => Number(isUp(a.monitors)) - Number(isUp(b.monitors)))
                    .map((group) => (
                        <MonitorList key={group.heading} heading={group.heading} monitors={group.monitors} />
                    ))
            )}
        </BlockStack>
    );
}

function isUp(monitors: Monitor[]) {
    return monitors.every(({ status }) => status === 'up');
}

function Summary({ monitors, checkedAt }: { monitors: Monitor[]; checkedAt: string }) {
    return (
        <Card>
            <div className="flex items-center gap-3">
                <span className="size-2.5 shrink-0">
                    <StatusDot status={monitors[0].status} live />
                </span>
                <div className="min-w-0 flex-1 text-[13px] leading-5">
                    <div role="status" className="truncate font-medium text-neutral-950">
                        {summarize(monitors)}
                    </div>
                    <div className="text-neutral-500 tabular-nums">
                        Live, updated at {new Date(checkedAt).toLocaleTimeString()}
                    </div>
                </div>
            </div>
        </Card>
    );
}

const states: Record<Status, string> = {
    up: 'up',
    down: 'down',
    pending: 'being checked again',
    maintenance: 'in maintenance',
};

/** Tells about the worst status, which is the one of the first monitor. */
function summarize(monitors: Monitor[]) {
    const { name, status } = monitors[0];
    const count = monitors.filter((monitor) => monitor.status === status).length;

    if (count === 1) return `${name} is ${states[status]}`;

    return `${count === monitors.length ? 'All' : `${count} of`} ${monitors.length} are ${states[status]}`;
}

function MonitorList({ heading, monitors }: { heading?: string; monitors: Monitor[] }) {
    return (
        <Card padding="none" gap="none">
            {heading && (
                <h2 className="px-4 pt-3.5 pb-1 text-[13px] leading-5 font-semibold text-neutral-950">{heading}</h2>
            )}
            <ul className="divide-y divide-neutral-100">
                {monitors.map((monitor) => (
                    <MonitorRow key={monitor.id} {...monitor} />
                ))}
            </ul>
        </Card>
    );
}

function MonitorRow({ id, name, type, address, status, recent, dayUptime }: Monitor) {
    return (
        <li>
            <Link
                href={`/uptime/${type}/${encodeURIComponent(id)}`}
                {...keepMonitors}
                className="focus-ring flex items-center gap-4 px-4 py-3 text-[13px] leading-5 ring-inset hover:bg-neutral-50"
            >
                <span className="min-w-0 flex-1">
                    <span className="block truncate font-medium text-neutral-950">{name}</span>
                    <span className="block truncate text-neutral-500">{address || typeLabel(type)}</span>
                </span>
                <span className="w-30 max-sm:hidden lg:w-45">
                    <RecentStatuses statuses={recent} />
                </span>
                <span className="w-16 text-right tabular-nums max-sm:hidden">
                    <span className="block text-neutral-500">24 hours</span>
                    <span className="block text-neutral-950">{formatUptime(dayUptime)}</span>
                </span>
                <span className="flex w-24 shrink-0 justify-end">
                    <StatusBadge status={status} />
                </span>
            </Link>
        </li>
    );
}

function Loading() {
    return (
        <Card>
            <BlockStack gap="base">
                {[1, 2, 3, 4].map((row) => (
                    <Skeleton key={row} blockSize={20} />
                ))}
            </BlockStack>
        </Card>
    );
}
