import { Link, router, usePage } from '@inertiajs/react';
import { Avatar, Icon } from '@xco-agency/corex-ui';
import { type KeyboardEvent, type ReactNode, useState } from 'react';

import { SidebarLink } from '@/components/sidebar-link';
import { initials } from '@/lib/initials';
import { type AppPage, settingsPages, settingsSections } from '@/lib/pages';

interface Props {
    open: boolean;
    backTo: string;
}

export function SettingsSidebar({ open, backTo }: Props) {
    const { url, props } = usePage();
    const [search, setSearch] = useState('');
    const path = url.split('?')[0];
    const user = props.auth.user;

    // Every visit to the settings starts with an empty search...
    if (!open && search) setSearch('');

    const results = settingsPages.filter((page) => matches(page, search));

    function onSearchKey(event: KeyboardEvent) {
        if (event.key === 'Escape') setSearch('');

        if (event.key === 'Enter' && !event.nativeEvent.isComposing && search.trim() && results.length > 0) {
            router.visit(results[0].href);
            setSearch('');
        }
    }

    return (
        <div
            inert={!open}
            className={`sidebar-motion shrink-0 overflow-hidden transition-[width] ${open ? 'w-60' : 'w-0'}`}
        >
            <nav
                aria-label="Settings"
                className={`sidebar-motion flex h-full w-60 flex-col border-l border-[#202020] text-[13px] tracking-[-0.01em] text-[#dcdcdc] transition-[opacity,translate] ${open ? '' : '-translate-x-6 opacity-0'}`}
            >
                <div className="flex h-13.75 shrink-0 items-center gap-1 px-3.5">
                    <Link
                        href={backTo}
                        aria-label="Back"
                        className="focus-ring flex size-7 items-center justify-center rounded-full hover:bg-[#252525]"
                    >
                        <Icon source="chevron-left" />
                    </Link>
                    <h2 className="font-semibold">Settings</h2>
                </div>

                <label className="sidebar-glow mx-3.5 flex h-8 shrink-0 items-center gap-1.5 rounded-[10px] bg-[#383838] px-1.5 outline-[1.5px] -outline-offset-[1.5px] outline-transparent transition-[outline-color] duration-200 focus-within:outline-[#eee]">
                    <Icon source="search" color="subdued" />
                    <input
                        type="text"
                        aria-label="Search settings"
                        placeholder="Search settings"
                        autoComplete="off"
                        spellCheck={false}
                        value={search}
                        onChange={(event) => setSearch(event.target.value)}
                        onKeyDown={onSearchKey}
                        className="settings-search min-w-0 flex-1 outline-none placeholder:text-[#a6a6a6]"
                    />
                </label>

                <div className="relative mt-2 min-h-0 flex-1 overflow-y-auto px-3.5 pb-4.75">
                    {settingsSections.map(({ heading, icon, pages }) => (
                        <section key={heading} aria-label={heading} className="group/section">
                            <Result shown={pages.some((page) => results.includes(page))}>
                                <div className="flex items-center justify-between gap-2 border-[#202020] px-0.5 pt-2.75 pb-2.5 leading-5 group-not-first/section:mt-2.75 group-not-first/section:border-t">
                                    <h3 className="truncate font-medium">{heading}</h3>
                                    <span
                                        aria-hidden
                                        className="flex size-7 shrink-0 items-center justify-center rounded-md bg-[#282828]"
                                    >
                                        <Icon source={icon} size="small" color="subdued" />
                                    </span>
                                </div>
                            </Result>
                            {pages.map((page) => (
                                <Result key={page.href} shown={results.includes(page)}>
                                    <div className="pb-px">
                                        <SidebarLink
                                            label={page.label}
                                            href={page.href}
                                            icon={page.icon}
                                            active={path === page.href}
                                        />
                                    </div>
                                </Result>
                            ))}
                        </section>
                    ))}
                    <p
                        role="status"
                        className={`absolute top-3.75 left-4 leading-5 text-[#a6a6a6] transition-[opacity,visibility] ease-out ${results.length > 0 ? 'invisible opacity-0 duration-75' : 'delay-150 duration-200'}`}
                    >
                        No settings found.
                    </p>
                </div>

                {user && (
                    <div className="flex h-16 shrink-0 items-center gap-2 border-t border-[#202020] px-4 leading-5">
                        <span className="shrink-0 overflow-hidden rounded-full">
                            <Avatar name={user.name} initials={initials(user.name)} size="small" />
                        </span>
                        <div className="min-w-0">
                            <p className="truncate text-[#eee]">{user.name}</p>
                            <p className="truncate text-[#aaa]">{user.email}</p>
                        </div>
                    </div>
                )}
            </nav>
        </div>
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

function matches({ label, keywords = [] }: AppPage, search: string) {
    const query = search.trim().toLowerCase();

    return [label, ...keywords].some((text) => text.toLowerCase().includes(query));
}
