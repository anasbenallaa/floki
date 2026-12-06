import { usePage } from '@inertiajs/react';
import { useState } from 'react';

import { SecondSidebar } from '@/components/second-sidebar';
import { SidebarLink } from '@/components/sidebar-link';
import { type AppPage, activeSubpage } from '@/lib/pages';

interface Props {
    page?: AppPage;
    open: boolean;
    backTo: string;
}

/** The second sidebar of a main page that has pages under it, such as the Vault. */
export function SectionSidebar({ page, open, backTo }: Props) {
    const path = usePage().url.split('?')[0];
    const [kept, setKept] = useState<AppPage>();

    // The links stay while the sidebar closes...
    if (page && page !== kept) setKept(page);

    const section = page ?? kept;
    const current = section ? activeSubpage(section, path) : undefined;

    return (
        <SecondSidebar open={open} heading={section?.label ?? ''} backTo={backTo}>
            <div className="min-h-0 flex-1 overflow-y-auto px-3.5 pb-4.75">
                {section?.children?.map((child) => (
                    <div key={child.href} className="pb-px">
                        <SidebarLink
                            label={child.label}
                            href={child.href}
                            icon={child.icon ?? section.icon}
                            active={child === current}
                        />
                    </div>
                ))}
            </div>
        </SecondSidebar>
    );
}
