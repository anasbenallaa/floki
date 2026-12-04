import { Link } from '@inertiajs/react';
import { Icon } from '@xco-agency/corex-ui';
import type { ReactNode } from 'react';

interface Props {
    open: boolean;
    heading: string;
    backTo?: string;
    children: ReactNode;
}

/** Slides in beside the main sidebar, which collapses to make room. */
export function SecondSidebar({ open, heading, backTo, children }: Props) {
    return (
        <div
            inert={!open}
            className={`sidebar-motion shrink-0 overflow-hidden transition-[width] ${open ? 'w-60' : 'w-0'}`}
        >
            <nav
                aria-label={heading}
                className={`sidebar-motion flex h-full w-60 flex-col border-l border-[#202020] text-[13px] tracking-[-0.01em] text-[#dcdcdc] transition-[opacity,translate] ${open ? '' : '-translate-x-6 opacity-0'}`}
            >
                <div className="flex h-13.75 shrink-0 items-center gap-1 px-3.5">
                    {backTo && (
                        <Link
                            href={backTo}
                            aria-label="Back"
                            className="focus-ring flex size-7 items-center justify-center rounded-full hover:bg-[#252525]"
                        >
                            <Icon source="chevron-left" />
                        </Link>
                    )}
                    <h2 className={`font-semibold ${backTo ? '' : 'px-0.5'}`}>{heading}</h2>
                </div>
                {children}
            </nav>
        </div>
    );
}

/** Goes in a section with the class group/section. */
export function SidebarHeading({ children }: { children: ReactNode }) {
    return (
        <h3 className="truncate border-[#202020] px-0.5 pt-2.75 pb-2.5 leading-5 font-medium group-not-first/section:mt-2.75 group-not-first/section:border-t">
            {children}
        </h3>
    );
}
