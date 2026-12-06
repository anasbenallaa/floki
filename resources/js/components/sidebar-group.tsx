import { Link } from '@inertiajs/react';
import { Icon } from '@xco-agency/corex-ui';
import { useId, useState } from 'react';

import { SidebarLink } from '@/components/sidebar-link';
import { type AppPage, type AppSubpage, activeSubpage } from '@/lib/pages';
import { useSaved } from '@/lib/use-saved';

interface Props {
    page: AppPage & { children: AppSubpage[] };
    path: string;
    collapsed: boolean;
}

/** A page of the sidebar that opens to show the pages under it, or shows them beside it while the sidebar is collapsed. */
export function SidebarGroup({ page, path, collapsed }: Props) {
    const { label, href, icon, children } = page;
    const current = activeSubpage(page, path);
    const [openGroups, setOpenGroups] = useSaved<string[]>('sidebar-open-groups', []);
    const [wasInside, setWasInside] = useState(false);
    const listId = useId();
    const open = openGroups.includes(href);
    const inside = current !== undefined;

    // Going to a page in the group opens it, and it stays as it's left after...
    if (inside !== wasInside) {
        setWasInside(inside);
        if (inside && !open) setOpenGroups([...openGroups, href]);
    }

    function toggle() {
        setOpenGroups(open ? openGroups.filter((group) => group !== href) : [...openGroups, href]);
    }

    if (collapsed) {
        return (
            <div className="group/flyout relative">
                <SidebarLink label={label} href={children[0].href} icon={icon} active={inside} />
                <div className="pointer-events-none invisible absolute top-0 left-full z-20 -translate-x-1 pl-4.5 opacity-0 transition-[opacity,translate,visibility] duration-150 ease-out group-focus-within/flyout:pointer-events-auto group-focus-within/flyout:visible group-focus-within/flyout:translate-x-0 group-focus-within/flyout:opacity-100 group-hover/flyout:pointer-events-auto group-hover/flyout:visible group-hover/flyout:translate-x-0 group-hover/flyout:opacity-100 motion-reduce:translate-x-0">
                    <div className="w-44 rounded-lg bg-neutral-950 p-1 text-[13px] text-[#dcdcdc] shadow-lg ring-1 ring-white/15">
                        <div className="px-2 pt-1 pb-1.5 text-xs leading-5 font-medium text-[#8a8a8a]">{label}</div>
                        <ul className="flex flex-col gap-px">
                            {children.map((child) => (
                                <li key={child.href}>
                                    <SubpageLink {...child} active={child === current} />
                                </li>
                            ))}
                        </ul>
                    </div>
                </div>
            </div>
        );
    }

    // Opened, the row says which page is open under it, and the group only lights up while it's closed...
    const lit = inside && !open;

    return (
        <div>
            <button
                type="button"
                aria-expanded={open}
                aria-controls={listId}
                onClick={toggle}
                className={`focus-ring flex h-7.25 w-full ring-inset items-center gap-1.5 rounded-[10px] px-1.5 text-left ${
                    lit ? 'sidebar-glow bg-[#262626] font-medium text-white' : 'hover:bg-white/8'
                } ${inside && open ? 'text-white' : ''}`}
            >
                <span className={lit ? '' : 'opacity-75'}>
                    <Icon source={icon} color={lit ? 'base' : 'subdued'} />
                </span>
                <span className="sidebar-label">{label}</span>
                <span
                    aria-hidden
                    className={`sidebar-motion ml-auto flex transition-transform ${open ? 'rotate-90' : ''}`}
                >
                    <Icon source="chevron-right" color="subdued" />
                </span>
            </button>
            <div
                id={listId}
                inert={!open}
                className={`sidebar-motion grid transition-[grid-template-rows,opacity] ${open ? 'grid-rows-[1fr] opacity-100' : 'grid-rows-[0fr] opacity-0'}`}
            >
                <ul className="flex min-h-0 flex-col gap-px overflow-hidden">
                    {children.map((child) => (
                        <li key={child.href} className="pl-3.75">
                            <div className="border-l border-white/10 pl-2">
                                <SubpageLink {...child} active={child === current} />
                            </div>
                        </li>
                    ))}
                </ul>
            </div>
        </div>
    );
}

function SubpageLink({ label, href, active }: Pick<AppSubpage, 'label' | 'href'> & { active: boolean }) {
    return (
        <Link
            href={href}
            aria-current={active ? 'page' : undefined}
            className={`focus-ring flex h-7.25 ring-inset items-center rounded-[10px] px-2 ${
                active ? 'sidebar-glow bg-[#262626] font-medium text-white' : 'hover:bg-white/8'
            }`}
        >
            <span className="truncate">{label}</span>
        </Link>
    );
}
