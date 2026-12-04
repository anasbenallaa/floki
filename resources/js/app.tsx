import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import AppLayout from '@/layouts/app-layout';
import AuthLayout from '@/layouts/auth-layout';
import EditorLayout from '@/layouts/editor-layout';
import { openLinksWithInertia } from '@/lib/links';
import { fadeBetweenPages } from '@/lib/page-transitions';

void createInertiaApp({
    serverHead: true,
    layout: (name) => {
        if (name === 'Welcome' || name === 'Error') return null;
        if (name.startsWith('auth/')) return AuthLayout;
        if (name === 'invoices/Editor') return EditorLayout;

        return AppLayout;
    },
    defaults: { visitOptions: fadeBetweenPages },
    progress: {
        color: '#F53003',
    },
});

if (typeof window !== 'undefined') openLinksWithInertia();
