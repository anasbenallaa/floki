import { router, usePage } from '@inertiajs/react';
import { Button, Clickable, Page as CorexPage, Icon, Menu, type PagePropsType, Tooltip } from '@xco-agency/corex-ui';
import type { ComponentProps, ReactNode } from 'react';

import { sidebarPage } from '@/lib/pages';

type ButtonProps = ComponentProps<typeof Button>;

interface PageAction extends Pick<ButtonProps, 'icon' | 'tone' | 'href' | 'disabled' | 'onClick'> {
    label: string;
    /** Takes the place of the label on phones, when the header has no room for it. */
    phoneIcon?: ButtonProps['icon'];
    /** Stays in the header on phones too, instead of going into the menu. */
    showOnMobile?: boolean;
}

interface PageLink {
    label: string;
    href: string;
    visit?: Parameters<typeof router.visit>[1];
}

interface PageView {
    label: string;
    href: string;
    /** For views that differ by query, which the path can't tell apart. */
    active?: boolean;
}

interface Props extends Pick<PagePropsType, 'inlineSize' | 'aside' | 'children'> {
    heading: string;
    /** Beside the heading, like a badge with the status. */
    accessory?: ReactNode;
    /** What the page can show, to choose from beside the heading. */
    views?: PageView[];
    /** Before the actions, like a switcher of the year. */
    controls?: ReactNode;
    primaryAction?: PageAction;
    secondaryActions?: PageAction[];
    /** The page of a sidebar that this one belongs to, unless it's another, or null when it's one of its views. */
    backTo?: PageLink | null;
}

/** A page with a header that stays at the top, unlike the one of Corex, which only shows the heading after scrolling. */
export function Page({
    heading,
    accessory,
    views = [],
    controls,
    primaryAction,
    secondaryActions = [],
    backTo,
    ...page
}: Props) {
    const path = usePage().url.split('?')[0];
    const listed = sidebarPage(path);
    const menuActions = secondaryActions.filter((action) => !action.showOnMobile);
    const parent: PageLink | undefined =
        backTo === null ? undefined : (backTo ?? (listed?.href === path || listed?.isTopLevel ? undefined : listed));

    return (
        <>
            <header className="sticky top-0 z-400 flex h-13 items-center gap-4 border-b border-transparent scrolled-border bg-white px-4 text-[13px] tracking-[-0.01em] text-neutral-950">
                <div className="flex min-w-0 flex-1 items-center gap-3">
                    {parent && <BackButton {...parent} />}
                    <div className="flex min-w-0 items-center gap-2">
                        {listed && <Icon source={listed.icon} />}
                        <h1 className="truncate font-medium">{heading}</h1>
                        {accessory}
                    </div>
                    <Views views={views} path={path} />
                </div>
                <div className="flex shrink-0 items-center gap-1.5">
                    {controls}
                    {secondaryActions.length > 0 && (
                        <div
                            className={`flex gap-1.5${secondaryActions.some((action) => action.showOnMobile) ? '' : ' max-md:hidden'}`}
                        >
                            {secondaryActions.map((action) => (
                                <Pill key={action.label} desktopOnly={!action.showOnMobile}>
                                    <ActionButton
                                        variant={action.tone === 'critical' ? 'secondary' : 'tertiary'}
                                        {...action}
                                    />
                                </Pill>
                            ))}
                        </div>
                    )}
                    {menuActions.length > 0 && (
                        <>
                            <div className="md:hidden">
                                <Pill>
                                    <Button
                                        variant="tertiary"
                                        icon="menu-horizontal"
                                        accessibilityLabel="More actions"
                                        commandFor="page-actions"
                                    />
                                </Pill>
                            </div>
                            <Menu id="page-actions" accessibilityLabel="More actions">
                                {menuActions.map((action) => (
                                    <ActionButton key={action.label} {...action} />
                                ))}
                            </Menu>
                        </>
                    )}
                    {primaryAction && <ActionButton variant="primary" {...primaryAction} />}
                </div>
            </header>
            <CorexPage {...page} />
        </>
    );
}

function BackButton({ label, href, visit }: PageLink) {
    function open(event: { preventDefault: () => void }) {
        if (!visit) return;

        event.preventDefault();
        router.visit(href, visit);
    }

    return (
        <Pill>
            <Tooltip content={label} className="p-partial-theme-admin-next-dark">
                <Clickable href={href} onClick={open} accessibilityLabel={`Back to ${label}`} borderRadius="large-200">
                    <div className="flex size-7 items-center justify-center max-md:size-11">
                        <Icon source="chevron-left" />
                    </div>
                </Clickable>
            </Tooltip>
        </Pill>
    );
}

function Views({ views, path }: { views: PageView[]; path: string }) {
    const isActive = ({ href, active }: PageView) => active ?? href === path;
    const current = views.find(isActive);
    if (!current) return null;

    return (
        <>
            <Pill>
                <Button variant="tertiary" commandFor="page-views">
                    {current.label}
                </Button>
            </Pill>
            <Menu id="page-views" accessibilityLabel="Views">
                {views.map((view) => (
                    <Button key={view.href} href={view.href} icon={isActive(view) ? 'check' : undefined}>
                        {view.label}
                    </Button>
                ))}
            </Menu>
        </>
    );
}

function ActionButton({
    label,
    phoneIcon,
    showOnMobile: _showOnMobile,
    ...button
}: PageAction & Pick<ButtonProps, 'variant'>) {
    if (!phoneIcon) return <Button {...button}>{label}</Button>;

    return (
        <>
            <div className="max-sm:hidden">
                <Button {...button}>{label}</Button>
            </div>
            <div className="sm:hidden">
                <Button {...button} icon={phoneIcon} accessibilityLabel={label} />
            </div>
        </>
    );
}

/** Secondary buttons are gray in Corex, except in its own header, where they look like this. */
function Pill({ children, desktopOnly = false }: { children: ReactNode; desktopOnly?: boolean }) {
    return (
        <div
            className={`flex rounded-full shadow-[0_0_0_1px_#00000012,0_2px_20px_#00000008,0_5px_20px_#00000008,0_8px_60px_#00000008]}${desktopOnly ? ' max-md:hidden' : ''}`}
        >
            {children}
        </div>
    );
}
