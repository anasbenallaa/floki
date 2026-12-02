import { usePage } from '@inertiajs/react';
import { type ReactNode, useEffect } from 'react';
import { toast } from 'sonner';

import { AppHeader } from '@/components/app-header';
import { AppSidebar } from '@/components/app-sidebar';
import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar';
import type { BreadcrumbItem } from '@/types';

interface Props {
    breadcrumbs?: BreadcrumbItem[];
    children: ReactNode;
}

export default function AppLayout({ breadcrumbs = [], children }: Props) {
    const { flash, props } = usePage();

    useEffect(() => {
        if (typeof flash.toast === 'string') toast.success(flash.toast, { id: 'flash' });
    }, [flash]);

    return (
        <SidebarProvider defaultOpen={props.sidebarOpen}>
            <AppSidebar />
            <SidebarInset className="min-w-0">
                <AppHeader breadcrumbs={breadcrumbs} />
                <div className="flex flex-1 flex-col gap-4 p-4">{children}</div>
            </SidebarInset>
        </SidebarProvider>
    );
}
