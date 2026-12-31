import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { ConfirmProvider } from '@/components/confirm-dialog';
import AppLayout from '@/layouts/app-layout';
import AuthLayout from '@/layouts/auth-layout';
import EditorLayout from '@/layouts/editor-layout';
import { openLinksWithInertia } from '@/lib/links';
import { fadeBetweenPages } from '@/lib/page-transitions';

void createInertiaApp({
    serverHead: true,
    layout: (name) => {
        if (name === 'Error') return null;
        if (name.startsWith('auth/')) return AuthLayout;
        if (name === 'invoices/Editor') return EditorLayout;
        if (name === 'assistant/Index' || name === 'invoices/ExportPrint') return null;

        return AppLayout;
    },
    defaults: { visitOptions: fadeBetweenPages },
    progress: {
        color: '#F53003',
    },
    withApp: (app) => <ConfirmProvider>{app}</ConfirmProvider>,
});

if (typeof window !== 'undefined') openLinksWithInertia();
