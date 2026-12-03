import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { Toaster } from 'sonner';

import AppLayout from '@/layouts/app-layout';
import AuthLayout from '@/layouts/auth-layout';
import { openLinksWithInertia } from '@/lib/links';

void createInertiaApp({
    serverHead: true,
    layout: (name) => {
        if (name === 'Welcome' || name === 'Error') return null;
        if (name.startsWith('auth/')) return AuthLayout;

        return AppLayout;
    },
    withApp: (app) => (
        <>
            {app}
            {/* Corex's own toasts only work inside the Shopify admin. */}
            <Toaster />
        </>
    ),
    progress: {
        color: '#F53003',
    },
});

if (typeof window !== 'undefined') openLinksWithInertia();
