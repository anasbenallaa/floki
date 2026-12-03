import { usePage } from '@inertiajs/react';
import { Button, Clickable, Page as CorexPage, Icon, Menu, type PagePropsType, Tooltip } from '@xco-agency/corex-ui';
import type { ComponentProps, ReactNode } from 'react';

import { mainPages, parentPage, settingsPages } from '@/lib/pages';

type PageAction = { label: string } & Pick<ComponentProps<typeof Button>, 'icon' | 'href' | 'disabled' | 'onClick'>;

interface Props extends Pick<PagePropsType, 'inlineSize' | 'aside' | 'children'> {
    heading: string;
    primaryAction?: PageAction;
    secondaryActions?: PageAction[];
}

/** A page with a header that stays at the top, unlike the one of Corex, which only shows the heading after scrolling. */
export function Page({ heading, primaryAction, secondaryActions = [], ...page }: Props) {
    const path = usePage().url.split('?')[0];
    const parent = parentPage(path);
    const icon = [...mainPages, ...settingsPages].find(({ href }) => href === path)?.icon ?? parent?.icon;

    return (
        <>
            <header className="sticky top-0 z-400 flex h-13 items-center gap-4 border-b border-transparent scrolled-border bg-white px-4 text-[13px] tracking-[-0.01em] text-neutral-950">
                <div className="flex min-w-0 flex-1 items-center gap-3">
                    {parent && <BackButton href={parent.href} label={parent.label} />}
                    <div className="flex min-w-0 items-center gap-2">
                        {icon && <Icon source={icon} />}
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

function BackButton({ href, label }: { href: string; label: string }) {
    return (
        <Pill>
            <Tooltip content={label} className="p-partial-theme-admin-next-dark">
                <Clickable href={href} accessibilityLabel={`Back to ${label}`} borderRadius="large-200">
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
