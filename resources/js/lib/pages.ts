import type { Button, IconType } from '@xco-agency/corex-ui';
import type { ComponentProps } from 'react';

// Icon and Button each know icons that the other doesn't, and pages are shown with both...
type PageIcon = NonNullable<IconType & ComponentProps<typeof Button>['icon']>;

export interface AppPage {
    label: string;
    href: string;
    icon: PageIcon;
    /** Other words that find the page in a search. */
    keywords?: string[];
}

interface SettingsSection {
    heading: string;
    icon: PageIcon;
    pages: AppPage[];
}

export const mainPages: AppPage[] = [{ label: 'Home', href: '/dashboard', icon: 'home' }];

export const settingsSections: SettingsSection[] = [
    {
        heading: 'Account',
        icon: 'identity-card',
        pages: [
            {
                label: 'Profile',
                href: '/settings/profile',
                icon: 'person',
                keywords: ['name', 'email', 'photo', 'avatar', 'picture', 'delete account'],
            },
            { label: 'Password', href: '/settings/password', icon: 'lock', keywords: ['security', 'login'] },
            {
                label: 'Passkeys',
                href: '/settings/passkeys',
                icon: 'passkey',
                keywords: ['security', 'login', 'fingerprint', 'face'],
            },
        ],
    },
];

export const settingsPages = settingsSections.flatMap((section) => section.pages);
