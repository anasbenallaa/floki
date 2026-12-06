import { Link, usePage } from '@inertiajs/react';
import { Icon } from '@xco-agency/corex-ui';

import { type AppPage, activeSubpage } from '@/lib/pages';

interface Props {
    page: AppPage;
    backTo: string;
}

/** The pages under a main one, as a bar under the header, when there is no room for a second sidebar. */
export function MobileSectionBar({ page, backTo }: Props) {
    const path = usePage().url.split('?')[0];
    const current = activeSubpage(page, path);

    return (
        <nav
            aria-label={page.label}
            className="flex items-center gap-1 border-t border-white/10 px-2 py-1.5 text-[13px] tracking-[-0.01em] text-[#dcdcdc]"
        >
            <Link
                href={backTo}
                aria-label="Back"
                className="focus-ring flex size-8 shrink-0 items-center justify-center rounded-full hover:bg-[#252525]"
            >
                <Icon source="chevron-left" />
            </Link>
            <p className="mr-1 shrink-0 font-medium">{page.label}</p>
            <div className="flex min-w-0 flex-1 gap-1 overflow-x-auto">
                {page.children?.map((child) => {
                    const active = child === current;

                    return (
                        <Link
                            key={child.href}
                            href={child.href}
                            aria-current={active ? 'page' : undefined}
                            className={`focus-ring shrink-0 rounded-full px-2.5 py-1 ${
                                active ? 'sidebar-glow bg-[#262626] font-medium text-white' : 'hover:bg-white/8'
                            }`}
                        >
                            {child.label}
                        </Link>
                    );
                })}
            </div>
        </nav>
    );
}
