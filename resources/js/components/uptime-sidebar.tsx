import { usePage } from '@inertiajs/react';
import { useState } from 'react';

import { SecondSidebar, SidebarHeading } from '@/components/second-sidebar';
import { SidebarLink } from '@/components/sidebar-link';
import { StatusDot } from '@/components/status-dot';
import { groupMonitors, keepMonitors, type Monitor, typeLabel, type Uptime } from '@/lib/uptime';

export function UptimeSidebar({ open }: { open: boolean }) {
    const { url, props } = usePage<{ uptime?: Uptime }>();
    const [monitors, setMonitors] = useState<Monitor[]>([]);
    const path = url.split('?')[0];
    const current = props.uptime?.problem === '' ? props.uptime.monitors : undefined;

    // The links stay while the status is unknown, and while the sidebar closes...
    if (current && current !== monitors) setMonitors(current);

    function link(label: string, href: string, shown: Monitor[]) {
        // The first monitor is the one that needs attention most...
        const status = current || !open ? shown[0]?.status : undefined;

        return (
            <div key={href} className="pb-px">
                <SidebarLink
                    label={label}
                    href={href}
                    icon={
                        <span className="flex size-5 items-center justify-center">
                            <span className="sr-only">{status ?? 'unknown'}</span>
                            <span className="size-2">
                                <StatusDot status={status} />
                            </span>
                        </span>
                    }
                    active={path === href || (href !== '/uptime' && path.startsWith(`${href}/`))}
                    {...(current && keepMonitors)}
                />
            </div>
        );
    }

    return (
        <SecondSidebar open={open} heading="Uptime">
            <div className="min-h-0 flex-1 overflow-y-auto px-3.5 pb-4.75">
                {link('All monitors', '/uptime', monitors)}
                {groupMonitors(monitors).map((group) => (
                    <section key={group.heading} aria-label={group.heading} className="group/section">
                        <SidebarHeading>{group.heading}</SidebarHeading>
                        {group.types.map((type) =>
                            link(
                                typeLabel(type),
                                `/uptime/${type}`,
                                group.monitors.filter((monitor) => monitor.type === type),
                            ),
                        )}
                    </section>
                ))}
            </div>
        </SecondSidebar>
    );
}
