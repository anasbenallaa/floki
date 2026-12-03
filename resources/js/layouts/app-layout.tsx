import { usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useState } from 'react';
import { toast } from 'sonner';

import { AlertsPanel } from '@/components/alerts-panel';
import { AppSearch } from '@/components/app-search';
import { AppSidebar } from '@/components/app-sidebar';
import { MobileHeader } from '@/components/mobile-header';
import { SettingsSidebar } from '@/components/settings-sidebar';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { flash, url } = usePage();
    const [searching, setSearching] = useState(false);
    const [lastPage, setLastPage] = useState('/dashboard');
    const inSettings = url.startsWith('/settings/');

    if (!inSettings && url !== lastPage) setLastPage(url);

    useEffect(() => {
        if (typeof flash.toast === 'string') toast.success(flash.toast, { id: 'flash' });
    }, [flash]);

    return (
        <div className="flex h-svh flex-col bg-neutral-950 md:flex-row">
            <div className="p-partial-theme-admin-next-dark md:hidden">
                <MobileHeader onSearch={() => setSearching(true)} />
            </div>
            <div className="p-partial-theme-admin-next-dark group/sidebars hidden md:flex">
                <AppSidebar inSettings={inSettings} onSearch={() => setSearching(true)} />
                <SettingsSidebar open={inSettings} backTo={lastPage} />
            </div>
            <div
                scroll-region=""
                className="min-h-0 min-w-0 flex-1 overflow-y-auto rounded-t-2xl bg-white md:my-1 md:mr-1 md:rounded-2xl"
            >
                {children}
            </div>
            <AlertsPanel />
            <AppSearch open={searching} onOpenChange={setSearching} />
        </div>
    );
}
