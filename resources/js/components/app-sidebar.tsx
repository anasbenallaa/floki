import { Link, usePage } from '@inertiajs/react';
import { Button, Clickable, Icon, Menu } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { AlertsButton } from '@/components/alerts-button';
import { AppLogo } from '@/components/app-logo';
import { SidebarGroup } from '@/components/sidebar-group';
import { SidebarLink } from '@/components/sidebar-link';
import { SidebarTooltip } from '@/components/sidebar-tooltip';
import { UserAvatar } from '@/components/user-avatar';
import { logOut } from '@/lib/log-out';
import { mainSections, settings } from '@/lib/pages';
import { commandKey, useShortcut } from '@/lib/shortcuts';
import { useSaved } from '@/lib/use-saved';

interface Props {
    inSettings: boolean;
    /** Whether a second sidebar is open. */
    makesRoom: boolean;
    onSearch: () => void;
}

export function AppSidebar({ inSettings, makesRoom, onSearch }: Props) {
    const { url, props } = usePage();
    const [prefersCollapsed, setPrefersCollapsed] = useSaved('sidebar-collapsed', false);
    const [expandedAnyway, setExpandedAnyway] = useState(false);
    const collapsed = makesRoom ? !expandedAnyway : prefersCollapsed;
    const toggleLabel = collapsed ? 'Expand navigation' : 'Collapse navigation';
    const path = url.split('?')[0];
    const user = props.auth.user;

    // A second sidebar always opens with this one collapsed...
    if (!makesRoom && expandedAnyway) setExpandedAnyway(false);

    function toggle() {
        if (makesRoom) {
            setExpandedAnyway(collapsed);
            return;
        }

        setPrefersCollapsed(!collapsed);
    }

    useShortcut('b', toggle);

    return (
        <nav
            aria-label="Main"
            data-collapsed={collapsed || undefined}
            className={`sidebar-motion relative z-10 flex h-full shrink-0 flex-col py-2.5 text-[13px] tracking-[-0.01em] text-[#dcdcdc] transition-[width,padding] ${collapsed ? 'w-14.5 px-3.25' : 'w-55 px-3.5'}`}
        >
            <div className="group/header relative flex h-8 shrink-0 items-center pl-1">
                <Link
                    href="/dashboard"
                    aria-label={props.name}
                    inert={collapsed}
                    className={`focus-ring rounded-md transition-opacity ${collapsed ? 'group-has-[button:focus-visible]/header:opacity-0 group-has-[button:hover]/header:opacity-0 group-has-[button:hover]/header:delay-75' : ''}`}
                >
                    <AppLogo width={24} className="text-white" />
                </Link>
                {/* Collapsing moves the button over the logo, which it replaces on hover... */}
                <div className={`sidebar-motion absolute transition-[right] ${collapsed ? 'right-0' : '-right-1.5'}`}>
                    <SidebarTooltip label={toggleLabel} keys={[commandKey, 'B']}>
                        <button
                            type="button"
                            aria-label={toggleLabel}
                            onClick={toggle}
                            className="focus-ring group/toggle flex size-8 items-center justify-center rounded-full hover:bg-[#252525]"
                        >
                            <span
                                className={`transition-opacity ${collapsed ? 'opacity-0 group-hover/toggle:opacity-100 group-hover/toggle:delay-75 group-focus-visible/toggle:opacity-100' : ''}`}
                            >
                                <Icon source="layout-sidebar-left" color={collapsed ? 'base' : 'subdued'} />
                            </span>
                        </button>
                    </SidebarTooltip>
                </div>
            </div>

            <div className="pt-3 pb-3.5 transition-opacity group-has-[.settings-search:focus-within]/sidebars:opacity-60">
                <SidebarTooltip label="Search" keys={[commandKey, 'K']} disabled={!collapsed}>
                    <button
                        type="button"
                        onClick={onSearch}
                        className={`focus-ring flex h-7.25 w-full items-center gap-1.5 overflow-hidden rounded-[10px] px-1.5 text-[#a6a6a6] transition-[background-color,scale] duration-200 active:scale-95 motion-reduce:active:scale-100 ${collapsed ? 'hover:bg-white/8' : 'sidebar-glow bg-[#383838] hover:bg-[#404040]'}`}
                    >
                        <Icon source="search" color="subdued" />
                        <span className="sidebar-label">Search</span>
                        <span aria-hidden className="sidebar-label ml-auto pr-1">
                            {commandKey === '⌘' ? '⌘K' : 'Ctrl K'}
                        </span>
                    </button>
                </SidebarTooltip>
            </div>

            <div className="flex min-h-0 flex-1 flex-col transition-opacity group-has-[.settings-search:focus-within]/sidebars:opacity-60">
                {mainSections.map(({ heading, pages }, index) => (
                    <section key={heading ?? 'home'} aria-label={heading} className={index > 0 ? 'pt-3' : undefined}>
                        {/* A heading fades out when collapsing, and a divider takes its place... */}
                        {heading && (
                            <>
                                <h2 className="sidebar-label px-1.5 pb-1 text-xs leading-5 font-medium text-[#8a8a8a] in-data-collapsed:hidden">
                                    {heading}
                                </h2>
                                <div
                                    aria-hidden
                                    className="mx-1.5 mb-2 hidden border-t border-white/10 in-data-collapsed:block"
                                />
                            </>
                        )}
                        <div className="flex flex-col gap-px">
                            {pages.map((page) => {
                                const { label, href, icon, children } = page;

                                if (children?.length) {
                                    return (
                                        <SidebarGroup
                                            key={href}
                                            page={{ ...page, children }}
                                            path={path}
                                            collapsed={collapsed}
                                        />
                                    );
                                }

                                return (
                                    <SidebarTooltip key={href} label={label} disabled={!collapsed}>
                                        <SidebarLink
                                            label={label}
                                            href={href}
                                            icon={icon}
                                            active={path === href || path.startsWith(`${href}/`)}
                                        />
                                    </SidebarTooltip>
                                );
                            })}
                        </div>
                    </section>
                ))}
            </div>

            <div className="flex flex-col gap-1">
                <SidebarTooltip label={settings.label} disabled={!collapsed}>
                    <SidebarLink label={settings.label} href={settings.href} icon={settings.icon} active={inSettings} />
                </SidebarTooltip>
                {/* The bell sits beside the photo, and collapsing lifts it into the room made above... */}
                <div className={`sidebar-motion relative transition-[padding] ${collapsed ? 'pt-9' : 'pr-9'}`}>
                    {user && (
                        <Clickable
                            commandFor="user-menu"
                            accessibilityLabel={`Account: ${user.name}`}
                            borderRadius="base"
                            inlineSize="fill"
                        >
                            <div className="flex h-8 items-center gap-1.5 overflow-hidden px-1.5">
                                <span className="shrink-0">
                                    <UserAvatar user={user} size="small-200" />
                                </span>
                                <span className="sidebar-label">{user.name}</span>
                            </div>
                        </Clickable>
                    )}
                    <div
                        className={`sidebar-motion absolute right-0.5 transition-[bottom] ${collapsed ? 'bottom-9.5' : 'bottom-0.5'}`}
                    >
                        <SidebarTooltip label="Alerts">
                            <AlertsButton />
                        </SidebarTooltip>
                    </div>
                </div>
                <Menu id="user-menu" accessibilityLabel="Account">
                    <Button icon="exit" onClick={logOut}>
                        Log out
                    </Button>
                </Menu>
            </div>
        </nav>
    );
}
