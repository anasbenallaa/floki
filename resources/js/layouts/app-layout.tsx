import { usePage } from '@inertiajs/react';
import { type ReactNode, useState } from 'react';

import { AlertsPanel } from '@/components/alerts-panel';
import { AppSearch } from '@/components/app-search';
import { AppSidebar } from '@/components/app-sidebar';
import { Assistant } from '@/components/assistant/assistant';
import { BucketsSidebar } from '@/components/buckets-sidebar';
import { MobileHeader } from '@/components/mobile-header';
import { MobileSectionBar } from '@/components/mobile-section-bar';
import { SaveBar } from '@/components/save-bar';
import { SectionSidebar } from '@/components/section-sidebar';
import { SettingsSidebar } from '@/components/settings-sidebar';
import { UptimeSidebar } from '@/components/uptime-sidebar';
import { sectionFor } from '@/lib/pages';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { url, component } = usePage();
    const [searching, setSearching] = useState(false);
    const [lastPage, setLastPage] = useState('/dashboard');
    const path = url.split('?')[0];
    const section = sectionFor(path);
    const inSettings = path.startsWith('/settings/');
    const inUptime = component === 'uptime/Index';
    const inBuckets = path === '/buckets' || path.startsWith('/buckets/');
    const inSection = section !== undefined;
    const makesRoom = inSettings || inUptime || inBuckets || inSection;

    if (!inSettings && !inUptime && !inBuckets && !inSection && url !== lastPage) setLastPage(url);

    return (
        <div className="flex h-svh flex-col bg-neutral-950 md:flex-row">
            <div className="p-partial-theme-admin-next-dark md:hidden">
                <MobileHeader onSearch={() => setSearching(true)} />
                {section && <MobileSectionBar page={section} backTo={lastPage} />}
            </div>
            <div className="p-partial-theme-admin-next-dark group/sidebars hidden md:flex">
                <AppSidebar inSettings={inSettings} makesRoom={makesRoom} onSearch={() => setSearching(true)} />
                <SettingsSidebar open={inSettings} backTo={lastPage} />
                <UptimeSidebar open={inUptime} />
                <BucketsSidebar open={inBuckets} />
                <SectionSidebar page={section} open={inSection} backTo={lastPage} />
            </div>
            <div
                scroll-region=""
                className="page min-h-0 min-w-0 flex-1 overflow-y-auto rounded-t-2xl bg-white md:my-1 md:mr-1 md:rounded-2xl"
            >
                <SaveBar>{children}</SaveBar>
            </div>
            <AlertsPanel />
            <Assistant />
            <AppSearch open={searching} onOpenChange={setSearching} />
        </div>
    );
}
