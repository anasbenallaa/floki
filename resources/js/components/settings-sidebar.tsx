import { router, usePage } from '@inertiajs/react';
import { SearchField } from '@xco-agency/corex-ui';
import { type KeyboardEvent, type ReactNode, useState } from 'react';

import { SecondSidebar, SidebarHeading } from '@/components/second-sidebar';
import { SidebarLink } from '@/components/sidebar-link';
import { UserAvatar } from '@/components/user-avatar';
import { settingsPages, settingsSections, sidebarPage } from '@/lib/pages';
import { hasWords } from '@/lib/search';

interface Props {
    open: boolean;
    backTo: string;
}

export function SettingsSidebar({ open, backTo }: Props) {
    const { url, props } = usePage();
    const [search, setSearch] = useState('');
    const current = sidebarPage(url.split('?')[0]);
    const user = props.auth.user;

    // Every visit to the settings starts with an empty search...
    if (!open && search) setSearch('');

    const results = settingsPages.filter(({ label, keywords = [] }) => hasWords(search, [label, ...keywords]));

    function onSearchKey(event: KeyboardEvent) {
        if (event.key === 'Escape') setSearch('');

        if (event.key === 'Enter' && !event.nativeEvent.isComposing && search.trim() && results.length > 0) {
            router.visit(results[0].href);
            setSearch('');
        }
    }

    return (
        <SecondSidebar open={open} heading="Settings" backTo={backTo}>
            <div className="settings-search mx-3.5" onKeyDown={onSearchKey}>
                <SearchField
                    label="Search settings"
                    labelAccessibilityVisibility="exclusive"
                    placeholder="Search settings"
                    autocomplete="off"
                    value={search}
                    onChange={setSearch}
                />
            </div>

            <div className="relative mt-2 min-h-0 flex-1 overflow-y-auto px-3.5 pb-4.75">
                {settingsSections.map(({ heading, pages }) => (
                    <section key={heading} aria-label={heading} className="group/section">
                        <Result shown={pages.some((page) => results.includes(page))}>
                            <SidebarHeading>{heading}</SidebarHeading>
                        </Result>
                        {pages.map((page) => (
                            <Result key={page.href} shown={results.includes(page)}>
                                <div className="pb-px">
                                    <SidebarLink
                                        label={page.label}
                                        href={page.href}
                                        icon={page.icon}
                                        active={page === current}
                                    />
                                </div>
                            </Result>
                        ))}
                    </section>
                ))}
                <p
                    role="status"
                    className={`absolute top-2.75 left-4 leading-5 text-[#a6a6a6] transition-[opacity,visibility] ease-out ${results.length > 0 ? 'invisible opacity-0 duration-75' : 'delay-150 duration-200'}`}
                >
                    No settings found.
                </p>
            </div>

            {user && (
                <div className="flex h-16 shrink-0 items-center gap-2 border-t border-[#202020] px-4 leading-5">
                    <span className="shrink-0 overflow-hidden rounded-full">
                        <UserAvatar user={user} size="small" />
                    </span>
                    <div className="min-w-0">
                        <p className="truncate text-[#eee]">{user.name}</p>
                        <p className="truncate text-[#aaa]">{user.email}</p>
                    </div>
                </div>
            )}
        </SecondSidebar>
    );
}

/** Fades in and out, and makes room for itself, as the search changes. */
function Result({ shown, children }: { shown: boolean; children: ReactNode }) {
    return (
        <div
            inert={!shown}
            className={`grid grid-cols-1 motion-reduce:transition-opacity ${
                shown
                    ? 'grid-rows-[1fr] [transition:grid-template-rows_200ms_ease-in-out,opacity_200ms_ease-out_75ms]'
                    : 'grid-rows-[0fr] opacity-0 [transition:grid-template-rows_200ms_ease-in-out,opacity_150ms_ease-out]'
            }`}
        >
            <div className="min-h-0 overflow-hidden">{children}</div>
        </div>
    );
}
