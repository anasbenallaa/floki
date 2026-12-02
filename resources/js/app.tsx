import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { Toaster } from '@/components/ui/sonner';
import { TooltipProvider } from '@/components/ui/tooltip';
import { followSystemAppearance } from '@/hooks/use-appearance';
import AppLayout from '@/layouts/app-layout';
import AuthLayout from '@/layouts/auth-layout';
import SettingsLayout from '@/layouts/settings-layout';

void createInertiaApp({
    serverHead: true,
    layout: (name) => {
        if (name === 'Welcome' || name === 'Error') return null;
        if (name.startsWith('auth/')) return AuthLayout;
        if (name.startsWith('settings/')) return [AppLayout, SettingsLayout];

        return AppLayout;
    },
    withApp: (app) => (
        <TooltipProvider>
            {app}
            <Toaster />
        </TooltipProvider>
    ),
    progress: {
        color: '#F53003',
    },
});

if (typeof window !== 'undefined') {
    followSystemAppearance();
}
