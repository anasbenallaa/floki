import { router, useHttp, usePage } from '@inertiajs/react';
import { Button, Spinner } from '@xco-agency/corex-ui';
import { type ReactNode, useRef, useState } from 'react';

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
        } catch (error) {
            if (!(error instanceof Error && error.name === 'HttpCancelledError')) setFailed(true);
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

    return (
        <div
            ref={panel}
            id="alerts"
            popover="auto"
            role="dialog"
            aria-labelledby="alerts-heading"
            onBeforeToggle={(event) => event.newState === 'open' && refresh()}
            className="inset-auto bottom-18 left-3 my-1.25 max-h-[min(34rem,100%-1rem)] w-95 max-w-[calc(100vw-1.5rem)] flex-col overflow-hidden rounded-2xl bg-white text-[13px] leading-5 text-neutral-600 shadow-xl ring-1 ring-black/10 [position-anchor:--alerts] open:flex supports-[position-area:top]:inset-auto max-md:mx-3 max-md:[position-area:bottom_span-all] md:[position-area:top_span-right]"
        >
            <div className="flex h-13 shrink-0 items-center gap-2 px-3">
                <h2 id="alerts-heading" className="flex-1 text-base font-medium text-black">
                    Alerts
                </h2>
                <Button
                    variant="tertiary"
                    icon={unreadOnly ? 'filter-active' : 'filter'}
                    accessibilityLabel={unreadOnly ? 'Show all alerts' : 'Show only unread alerts'}
                    onClick={() => void load(!unreadOnly)}
                />
                <Button variant="tertiary" icon="check-circle" disabled={unread === 0} onClick={markAllAsRead}>
                    Mark all as read
                </Button>
            </div>

            {list ? (
                <div
                    key={String(unreadOnly)}
                    className="min-h-0 overflow-y-auto overscroll-contain transition-opacity duration-150 starting:opacity-0"
                >
                    <ul>
                        {list.alerts.map((alert) => (
                            <li key={alert.id} className="border-b border-neutral-200">
                                <AlertItem alert={alert} onOpen={() => open(alert)} />
                            </li>
                        ))}
                    </ul>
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
                        ) : unreadOnly ? (
                            'No unread alerts'
                        ) : (
                            'No alerts yet'
                        )}
                    </Footer>
                </div>
            ) : (
                <Footer>
                    {failed ? (
                        <Button variant="tertiary" onClick={() => void load(false)}>
                            Couldn't load alerts. Try again
                        </Button>
                    ) : (
                        <Spinner size="base" accessibilityLabel="Loading alerts" />
                    )}
                </Footer>
            )}
        </div>
    );
}

function AlertItem({ alert, onOpen }: { alert: Alert; onOpen: () => void }) {
    return (
        <button
            type="button"
            onClick={onOpen}
            className="flex w-full gap-3 px-3 py-4 text-left outline-none hover:bg-neutral-50 focus-visible:bg-neutral-100"
        >
            <span
                className={`mt-1.5 size-2 shrink-0 rounded-[3px] bg-[#00207f] transition-opacity ${alert.read_at ? 'opacity-0' : ''}`}
            />
            <span className="flex min-w-0 flex-col wrap-break-word">
                <span className="mb-1">
                    {!alert.read_at && <span className="sr-only">Unread. </span>}
                    {alert.category} · {formatDate(alert.created_at)}
                </span>
                <span className="font-semibold text-black">{alert.title}</span>
                <span>{alert.description}</span>
            </span>
        </button>
    );
}

function Footer({ children }: { children: ReactNode }) {
    return <div className="flex min-h-12 items-center justify-center py-2 font-semibold">{children}</div>;
}

function formatDate(value: string) {
    const date = new Date(value);
    const thisYear = date.getFullYear() === new Date().getFullYear();
    const day = date.toLocaleDateString('en-US', {
        month: 'short',
        day: 'numeric',
        year: thisYear ? undefined : 'numeric',
    });

    return `${day} at ${date.toLocaleTimeString('en-US', { hour: 'numeric', minute: '2-digit' })}`;
}
