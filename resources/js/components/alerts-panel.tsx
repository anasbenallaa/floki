import { router, useHttp, usePage } from '@inertiajs/react';
import { Button, Spinner } from '@xco-agency/corex-ui';
import { type ReactNode, useRef, useState } from 'react';

import {
    ActivityFeed,
    activityDetails,
    type ActivityEvent,
    formatActivityDate,
} from '@/components/corex/activity-feed';
import { type Alert, useNewAlerts } from '@/lib/alerts';

interface AlertPage {
    data: Alert[];
    next_cursor: string | null;
}

interface List {
    alerts: Alert[];
    nextCursor: string | null;
    unreadOnly: boolean;
}

export function AlertsPanel() {
    const unread = usePage().props.unreadAlerts;
    const panel = useRef<HTMLDivElement>(null);
    const http = useHttp<Record<string, never>, AlertPage>({});
    const [list, setList] = useState<List>();
    const [failed, setFailed] = useState(false);
    const unreadOnly = list?.unreadOnly ?? false;

    async function load(unreadOnly: boolean, shown?: List) {
        const query = new URLSearchParams({ unread: String(unreadOnly) });
        if (shown?.nextCursor) query.set('cursor', shown.nextCursor);

        http.cancel();
        setFailed(false);

        try {
            const page = await http.get(`/alerts?${query}`);

            setList({
                alerts: [...(shown?.alerts ?? []), ...page.data],
                nextCursor: page.next_cursor,
                unreadOnly,
            });
            return true;
        } catch (error) {
            if (!(error instanceof Error && error.name === 'HttpCancelledError')) {
                setFailed(true);
                return false;
            }
            return true;
        }
    }

    function refresh() {
        void load(unreadOnly);
        router.reload({ only: ['unreadAlerts'] });
    }

    useNewAlerts(() => {
        if (panel.current?.matches(':popover-open')) void load(unreadOnly);
    });

    function markAllAsRead() {
        router.post(
            '/alerts/read',
            {},
            {
                only: ['unreadAlerts'],
                preserveScroll: true,
                preserveState: true,
                onSuccess: () => void load(unreadOnly),
            },
        );
    }

    function open(alert: Alert) {
        panel.current?.hidePopover();
        router.patch(`/alerts/${alert.id}`);
    }

    const markAll = (
        <Button variant="tertiary" icon="check-circle" disabled={unread === 0} onClick={markAllAsRead}>
            Mark all as read
        </Button>
    );

    return (
        <div
            ref={panel}
            id="alerts"
            popover="auto"
            role="dialog"
            aria-labelledby="alerts-heading"
            onBeforeToggle={(event) => event.newState === 'open' && refresh()}
            className="inset-auto bottom-18 left-3 my-1.25 max-h-[min(38rem,100%-1rem)] w-[32rem] max-w-[calc(100vw-1.5rem)] flex-col overflow-hidden rounded-2xl bg-white text-[13px] leading-5 text-neutral-600 shadow-xl ring-1 ring-black/10 [position-anchor:--alerts] open:flex supports-[position-area:top]:inset-auto max-md:mx-3 max-md:[position-area:bottom_span-all] md:[position-area:top_span-right]"
        >
            {list ? (
                <div
                    key={String(unreadOnly)}
                    className="min-h-0 overflow-y-auto overscroll-contain p-4 transition-opacity duration-150 starting:opacity-0"
                >
                    <ActivityFeed
                        embedded
                        title="Alerts"
                        titleId="alerts-heading"
                        events={list.alerts.map((alert) => alertActivity(alert, () => open(alert)))}
                        onRefresh={async () => {
                            const ok = await load(unreadOnly);
                            router.reload({ only: ['unreadAlerts'] });
                            if (!ok) throw new Error('Could not load alerts');
                        }}
                        headerActions={markAll}
                        serverFilter={{
                            value: unreadOnly ? 'unread' : 'all',
                            options: [
                                { label: 'All alerts', value: 'all' },
                                { label: 'Unread', value: 'unread' },
                            ],
                            onChange: (value) => void load(value === 'unread'),
                        }}
                        emptyMessage="No alerts yet"
                    >
                        <Footer>
                            {failed ? (
                                <Button variant="tertiary" onClick={() => void load(unreadOnly)}>
                                    Couldn't load alerts. Try again
                                </Button>
                            ) : list.nextCursor ? (
                                <Button
                                    variant="tertiary"
                                    loading={http.processing}
                                    onClick={() => void load(unreadOnly, list)}
                                >
                                    Show more
                                </Button>
                            ) : list.alerts.length > 0 ? (
                                'No more alerts'
                            ) : null}
                        </Footer>
                    </ActivityFeed>
                </div>
            ) : (
                <>
                    <div className="flex h-13 shrink-0 items-center gap-2 px-3">
                        <h2 id="alerts-heading" className="flex-1 text-base font-medium text-black">
                            Alerts
                        </h2>
                        {markAll}
                    </div>
                    <Footer>
                        {failed ? (
                            <Button variant="tertiary" onClick={() => void load(false)}>
                                Couldn't load alerts. Try again
                            </Button>
                        ) : (
                            <Spinner size="base" accessibilityLabel="Loading alerts" />
                        )}
                    </Footer>
                </>
            )}
        </div>
    );
}

const alertIcons: Record<string, ActivityEvent['icon']> = {
    Security: 'shield-check-mark',
    Account: 'person',
    Uptime: 'status-active',
    Invoices: 'file',
    Filings: 'calendar',
};

function alertActivity(alert: Alert, onOpen: () => void): ActivityEvent {
    const download = alert.category === 'Invoices' && alert.title.startsWith('Invoices PDF ready');
    const failed = /failed|went down|is down/i.test(alert.title);

    return {
        id: String(alert.id),
        at: alert.created_at,
        title: alert.title,
        badgeText: alert.category,
        badgeTone: failed
            ? 'critical'
            : alert.category === 'Uptime' || download
              ? 'success'
              : alert.category === 'Filings'
                ? 'warning'
                : 'info',
        icon: failed ? 'alert-triangle' : (alertIcons[alert.category] ?? 'notification'),
        description: alert.description,
        details: activityDetails([
            ['Status', alert.read_at ? 'Read' : 'Unread'],
            ['Received', formatActivityDate(alert.created_at)],
        ]),
        actions: [{ label: download ? 'Download PDF' : 'Open', variant: 'secondary', onClick: onOpen }],
    };
}

function Footer({ children }: { children: ReactNode }) {
    if (children === null) return null;
    return <div className="flex min-h-12 items-center justify-center py-2 font-semibold">{children}</div>;
}
