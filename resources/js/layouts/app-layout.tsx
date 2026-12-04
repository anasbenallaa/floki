import { usePage } from '@inertiajs/react';
import { type ReactNode, useState } from 'react';

import { AlertsPanel } from '@/components/alerts-panel';
import { AppSearch } from '@/components/app-search';
import { AppSidebar } from '@/components/app-sidebar';
import { MobileHeader } from '@/components/mobile-header';
import { SaveBar } from '@/components/save-bar';
import { SettingsSidebar } from '@/components/settings-sidebar';
import { UptimeSidebar } from '@/components/uptime-sidebar';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { url, component } = usePage();
    const [searching, setSearching] = useState(false);
    const [lastPage, setLastPage] = useState('/dashboard');
    const inSettings = url.startsWith('/settings/');
    const inUptime = component === 'uptime/Index';

    if (!inSettings && url !== lastPage) setLastPage(url);

    return (
        <div className="flex h-svh flex-col bg-neutral-950 md:flex-row">
            <div className="p-partial-theme-admin-next-dark md:hidden">
                <MobileHeader onSearch={() => setSearching(true)} />
            </div>
            <div className="p-partial-theme-admin-next-dark group/sidebars hidden md:flex">
                <AppSidebar
                    inSettings={inSettings}
                    makesRoom={inSettings || inUptime}
                    onSearch={() => setSearching(true)}
                />
                <SettingsSidebar open={inSettings} backTo={lastPage} />
                <UptimeSidebar open={inUptime} />
            </div>
            <div
                scroll-region=""
                className="page min-h-0 min-w-0 flex-1 overflow-y-auto rounded-t-2xl bg-white md:my-1 md:mr-1 md:rounded-2xl"
            >
                <SaveBar>{children}</SaveBar>
            </div>
            <AlertsPanel />
            <AppSearch open={searching} onOpenChange={setSearching} />
        </div>
    );
}
