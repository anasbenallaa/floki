import { router, usePage } from '@inertiajs/react';
import { Button, Clickable, Page as CorexPage, Icon, Menu, type PagePropsType, Tooltip } from '@xco-agency/corex-ui';
import type { ComponentProps, ReactNode } from 'react';

import { sidebarPage } from '@/lib/pages';

type PageAction = { label: string } & Pick<ComponentProps<typeof Button>, 'icon' | 'href' | 'disabled' | 'onClick'>;

interface PageLink {
    label: string;
    href: string;
    visit?: Parameters<typeof router.visit>[1];
}

interface Props extends Pick<PagePropsType, 'inlineSize' | 'aside' | 'children'> {
    heading: string;
    primaryAction?: PageAction;
    secondaryActions?: PageAction[];
    /** The page of a sidebar that this one belongs to, unless it's another. */
    backTo?: PageLink;
}

/** A page with a header that stays at the top, unlike the one of Corex, which only shows the heading after scrolling. */
export function Page({ heading, primaryAction, secondaryActions = [], backTo, ...page }: Props) {
    const path = usePage().url.split('?')[0];
    const listed = sidebarPage(path);
    const parent: PageLink | undefined = backTo ?? (listed?.href === path || listed?.hasSidebar ? undefined : listed);

    return (
        <>
            <header className="sticky top-0 z-400 flex h-13 items-center gap-4 border-b border-transparent scrolled-border bg-white px-4 text-[13px] tracking-[-0.01em] text-neutral-950">
                <div className="flex min-w-0 flex-1 items-center gap-3">
                    {parent && <BackButton {...parent} />}
                    <div className="flex min-w-0 items-center gap-2">
                        {listed && <Icon source={listed.icon} />}
                        <h1 className="truncate font-medium">{heading}</h1>
                    </div>
                </div>
                <div className="flex shrink-0 items-center gap-1.5">
                    {secondaryActions.length > 0 && (
                        <>
                            <div className="flex gap-1.5 max-md:hidden">
                                {secondaryActions.map((action) => (
                                    <Pill key={action.label}>
                                        <ActionButton variant="tertiary" {...action} />
                                    </Pill>
                                ))}
                            </div>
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
                                {secondaryActions.map((action) => (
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

function ActionButton({ label, ...button }: PageAction & { variant?: 'primary' | 'tertiary' }) {
    return <Button {...button}>{label}</Button>;
}

/** Secondary buttons are gray in Corex, except in its own header, where they look like this. */
function Pill({ children }: { children: ReactNode }) {
    return (
        <div className="flex rounded-full shadow-[0_0_0_1px_#00000012,0_2px_20px_#00000008,0_5px_20px_#00000008,0_8px_60px_#00000008]">
            {children}
        </div>
    );
}
