import { Link } from '@inertiajs/react';
import { memo } from 'react';

import { CardFrame, CardLoading, CardNote } from '@/components/dashboard/card-grid';
import { RecentStatuses } from '@/components/status-bar';
import { StatusDot } from '@/components/status-dot';
import { formatUptime, statusLabels, summarizeUptime, type Uptime } from '@/lib/uptime';
import { useLiveUptime } from '@/lib/use-live-uptime';

const shown = 6;

export const UptimeCard = memo(function UptimeCard({ isConnected, uptime }: { isConnected: boolean; uptime?: Uptime }) {
    return (
        <CardFrame id="uptime" description="Servers and websites, live" href="/uptime">
            {isConnected ? (
                <LiveMonitors uptime={uptime} />
            ) : (
                <CardNote>
                    Connect Uptime Kuma to watch your servers and websites here.{' '}
                    <Link href="/uptime" className="focus-ring rounded-sm text-neutral-950 underline">
                        See how
                    </Link>
                </CardNote>
            )}
        </CardFrame>
    );
});

/** Asks again every few seconds while the card is on the page. */
function LiveMonitors({ uptime }: { uptime?: Uptime }) {
    useLiveUptime(['uptime']);

    if (!uptime) return <CardLoading />;
    if (uptime.problem) return <CardNote>{uptime.problem} This card keeps trying.</CardNote>;
    if (uptime.monitors.length === 0) {
        return <CardNote>No monitors yet. Add the servers and websites to watch in Uptime Kuma.</CardNote>;
    }

    const { monitors, checkedAt } = uptime;

    return (
        <>
            <div className="flex items-center gap-3 text-[13px] leading-5">
                <span className="size-2.5 shrink-0">
                    <StatusDot status={monitors[0].status} live />
                </span>
                <div className="min-w-0">
                    <div role="status" className="truncate font-medium text-neutral-950">
                        {summarizeUptime(monitors)}
                    </div>
                    <div className="text-neutral-500 tabular-nums">
                        Updated at {new Date(checkedAt).toLocaleTimeString()}
                    </div>
                </div>
            </div>
            <ul className="-mx-2 flex flex-col text-[13px] leading-5">
                {monitors.slice(0, shown).map(({ id, type, name, status, recent, dayUptime }) => (
                    <li key={id}>
                        <Link
                            href={`/uptime/${type}/${encodeURIComponent(id)}`}
                            className="focus-ring flex items-center gap-3 rounded-lg px-2 py-1.5 hover:bg-neutral-50"
                        >
                            <span className="size-2 shrink-0">
                                <StatusDot status={status} />
                            </span>
                            <span className="min-w-0 flex-1 truncate text-neutral-950">
                                {name}
                                <span className="sr-only">, {statusLabels[status]}</span>
                            </span>
                            <span className="w-20 shrink-0 @max-xs:hidden">
                                <RecentStatuses statuses={recent} />
                            </span>
                            <span
                                title="Uptime in the last 24 hours"
                                className="w-14 shrink-0 text-right text-neutral-500 tabular-nums"
                            >
                                {formatUptime(dayUptime)}
                            </span>
                        </Link>
                    </li>
                ))}
            </ul>
            {monitors.length > shown && (
                <Link
                    href="/uptime"
                    className="focus-ring -mt-2 self-start rounded-sm text-[13px] leading-5 text-neutral-500 hover:text-neutral-950"
                >
                    {monitors.length - shown} more monitors
                </Link>
            )}
        </>
    );
}
