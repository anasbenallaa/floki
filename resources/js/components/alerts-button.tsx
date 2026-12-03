import { usePage } from '@inertiajs/react';
import { Icon } from '@xco-agency/corex-ui';

export function AlertsButton() {
    const unread = usePage().props.unreadAlerts;

    return (
        <button
            type="button"
            popoverTarget="alerts"
            aria-label={unread > 0 ? `Alerts, ${unread} unread` : 'Alerts'}
            className="focus-ring relative flex size-7 items-center justify-center rounded-full transition-colors [anchor-name:--alerts] hover:bg-[#252525] in-[:root:has(#alerts:popover-open)]:bg-[#252525]"
        >
            <Icon source="notification" color="subdued" />
            {unread > 0 && (
                <span className="sidebar-motion absolute top-0.75 left-3.25 flex h-3 min-w-3 items-center justify-center rounded-full bg-[#c70a24] px-0.75 text-[9px] leading-none font-semibold text-white transition-all in-data-collapsed:-top-0.5 in-data-collapsed:left-4 in-data-collapsed:h-4 in-data-collapsed:min-w-4 in-data-collapsed:px-1 in-data-collapsed:text-[11px] starting:opacity-0">
                    {unread > 9 ? '9+' : unread}
                </span>
            )}
        </button>
    );
}
