import { router, usePage } from '@inertiajs/react';
import { Command, Icon, type IconType } from '@xco-agency/corex-ui';
import { type CSSProperties, type KeyboardEvent, useRef, useState } from 'react';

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
    /** The button that the dialog grows out of. */
    from?: DOMRect;
    onOpenChange: (open: boolean) => void;
}

export function AppSearch({ open, from, onOpenChange }: Props) {
    useShortcut('k', () => onOpenChange(!open));

    const origin = from && {
        '--search-x': `${from.x + from.width / 2}px`,
        '--search-y': `${from.y + from.height / 2}px`,
        '--search-scale': 0.3,
    };

    return (
        <Command.Dialog
            open={open}
            onOpenChange={onOpenChange}
            title="Search"
            description="Find a page or an action"
            style={origin as CSSProperties}
        >
            <SearchPanel onClose={() => onOpenChange(false)} />
        </Command.Dialog>
    );
}

function SearchPanel({ onClose }: { onClose: () => void }) {
    const { name } = usePage().props;
    const input = useRef<HTMLInputElement>(null);
    const [search, setSearch] = useState('');
    const [filter, setFilter] = useState<string>();
    const [showFilters, setShowFilters] = useState(true);
    const idle = search.trim() === '' && !filter;

    function toggleFilter(heading: string) {
        setFilter(filter === heading ? undefined : heading);
        input.current?.focus();
    }

    function toggleFilters() {
        setShowFilters(!showFilters);
        setFilter(undefined);
    }

    // Command opens the highlighted result on Enter, even when a button has the focus...
    function keepEnter(event: KeyboardEvent) {
        if (event.key === 'Enter') event.stopPropagation();
    }

    return (
        <Command label="Search" className="relative">
            <span className="pointer-events-none absolute top-5.5 left-3">
                <Icon source="search" />
            </span>
            <Command.Input ref={input} hideIcon placeholder="Search" value={search} onValueChange={setSearch} />
            <button
                type="button"
                aria-label="Filters"
                aria-expanded={showFilters}
                onClick={toggleFilters}
                onKeyDown={keepEnter}
                className="absolute top-4 right-3 flex size-8 items-center justify-center rounded-lg hover:bg-neutral-100"
            >
                <Icon source="filter" color="subdued" />
            </button>

            {showFilters && (
                <div className="flex flex-wrap gap-2 px-3 pt-3 pb-1" onKeyDown={keepEnter}>
                    {groups.map(({ heading }) => (
                        <button
                            key={heading}
                            type="button"
                            aria-pressed={filter === heading}
                            onClick={() => toggleFilter(heading)}
                            className="h-5 rounded-md bg-neutral-100 px-2 text-[13px] leading-5 text-neutral-950 hover:bg-neutral-200 aria-pressed:bg-neutral-900 aria-pressed:text-white"
                        >
                            {heading}
                        </button>
                    ))}
                </div>
            )}

            {idle && (
                <p className="flex flex-1 items-center justify-center p-4 text-center text-[15px] text-neutral-950">
                    Find anything in {name}
                </p>
            )}

            <Command.List hidden={idle}>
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
