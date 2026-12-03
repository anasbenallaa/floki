import { router, usePage } from '@inertiajs/react';
import { Command, Icon, type IconType } from '@xco-agency/corex-ui';
import { type KeyboardEvent, useRef, useState } from 'react';

import { logOut } from '@/lib/log-out';
import { type AppPage, mainPages, settingsPages } from '@/lib/pages';
import { useShortcut } from '@/lib/shortcuts';

interface Result {
    label: string;
    icon: IconType;
    keywords?: string[];
    open: () => void;
}

const toResult = ({ label, icon, keywords, href }: AppPage): Result => ({
    label,
    icon,
    keywords,
    open: () => router.visit(href),
});

const groups: { heading: string; results: Result[] }[] = [
    { heading: 'Pages', results: mainPages.map(toResult) },
    { heading: 'Settings', results: settingsPages.map(toResult) },
    { heading: 'Account', results: [{ label: 'Log out', icon: 'exit', open: logOut }] },
];

interface Props {
    open: boolean;
    onOpenChange: (open: boolean) => void;
}

export function AppSearch({ open, onOpenChange }: Props) {
    useShortcut('k', () => onOpenChange(!open));

    return (
        <Command.Dialog open={open} onOpenChange={onOpenChange} title="Search" description="Find a page or an action">
            <SearchPanel onClose={() => onOpenChange(false)} />
        </Command.Dialog>
    );
}

function SearchPanel({ onClose }: { onClose: () => void }) {
    const { name } = usePage().props;
    const input = useRef<HTMLInputElement>(null);
    const [search, setSearch] = useState('');
    const [filter, setFilter] = useState<string>();
    const idle = search.trim() === '' && !filter;

    function filterBy(heading?: string) {
        setFilter(heading);
        input.current?.focus();
    }

    function clearSearch() {
        setSearch('');
        input.current?.focus();
    }

    function onSearchKey(event: KeyboardEvent) {
        if (event.key === 'Backspace' && filter && search === '') filterBy(undefined);
    }

    // Command opens the highlighted result on Enter, even when a button has the focus...
    function keepEnter(event: KeyboardEvent) {
        if (event.key === 'Enter') event.stopPropagation();
    }

    return (
        <Command label="Search">
            <div className="flex h-15.25 shrink-0 items-center gap-2 border-b border-neutral-100 px-3">
                <Icon source="search" />
                {filter && (
                    <span
                        key={filter}
                        className="flex h-5 shrink-0 items-center rounded-md bg-neutral-100 pl-2 text-[13px] text-neutral-950 transition-opacity duration-150 starting:opacity-0"
                    >
                        {filter}
                        <button
                            type="button"
                            aria-label={`Remove filter: ${filter}`}
                            onClick={() => filterBy(undefined)}
                            onKeyDown={keepEnter}
                            className="focus-ring flex h-5 items-center rounded-md opacity-70 hover:opacity-100"
                        >
                            <Icon source="x" />
                        </button>
                    </span>
                )}
                <Command.Input
                    ref={input}
                    hideIcon
                    placeholder="Search"
                    value={search}
                    onValueChange={setSearch}
                    onKeyDown={onSearchKey}
                />
                {search && (
                    <button
                        type="button"
                        aria-label="Clear search"
                        onClick={clearSearch}
                        onKeyDown={keepEnter}
                        className="focus-ring flex size-7 shrink-0 items-center justify-center rounded-lg transition-opacity duration-150 hover:bg-neutral-100 starting:opacity-0"
                    >
                        <Icon source="x" color="subdued" />
                    </button>
                )}
            </div>

            <div
                inert={!!filter}
                onKeyDown={keepEnter}
                className={`grid shrink-0 transition-[grid-template-rows,opacity] duration-200 ease-out motion-reduce:transition-opacity ${filter ? 'grid-rows-[0fr] opacity-0' : 'grid-rows-[1fr]'}`}
            >
                <div className="min-h-0 overflow-hidden">
                    <div className="flex flex-wrap gap-2 px-3 pt-3 pb-1">
                        {groups.map(({ heading }) => (
                            <button
                                key={heading}
                                type="button"
                                onClick={() => filterBy(heading)}
                                className="focus-ring h-5 rounded-md bg-neutral-100 px-2 text-[13px] leading-5 text-neutral-950 hover:bg-neutral-200"
                            >
                                {heading}
                            </button>
                        ))}
                    </div>
                </div>
            </div>

            {idle && (
                <p className="flex flex-1 items-center justify-center p-4 text-center text-[15px] text-neutral-950 transition-opacity duration-200 starting:opacity-0">
                    Find anything in {name}
                </p>
            )}

            <Command.List hidden={idle} className="transition-opacity duration-200 starting:opacity-0">
                {!idle && (
                    <>
                        <Command.Empty>No results found.</Command.Empty>
                        {groups
                            .filter(({ heading }) => !filter || heading === filter)
                            .map(({ heading, results }) => (
                                <Command.Group key={heading} heading={filter ? undefined : heading}>
                                    {results.map(({ label, icon, keywords, open }) => (
                                        <Command.Item
                                            key={label}
                                            value={label}
                                            keywords={keywords}
                                            onSelect={() => {
                                                onClose();
                                                open();
                                            }}
                                        >
                                            <Icon source={icon} />
                                            {label}
                                        </Command.Item>
                                    ))}
                                </Command.Group>
                            ))}
                    </>
                )}
            </Command.List>

            <div
                aria-hidden
                className="mt-auto flex h-12.25 shrink-0 items-center justify-end gap-1.5 border-t border-neutral-100 px-3.5 text-[13px] text-neutral-400"
            >
                Open
                <kbd className="flex size-5 items-center justify-center rounded-[5px] bg-neutral-200/70 text-neutral-600">
                    <svg
                        width={14}
                        viewBox="0 0 16 16"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth={1.5}
                        strokeLinecap="round"
                        strokeLinejoin="round"
                    >
                        <path d="M13 4v2.5a2 2 0 0 1-2 2H3M5.75 5.75 3 8.5l2.75 2.75" />
                    </svg>
                </kbd>
            </div>
        </Command>
    );
}
