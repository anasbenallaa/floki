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
    pages: AppPage[];
}

export const mainPages: AppPage[] = [{ label: 'Home', href: '/dashboard', icon: 'home' }];

export const settingsSections: SettingsSection[] = [
    {
        heading: 'Account',
        pages: [
            {
                label: 'Profile',
                href: '/settings/profile',
                icon: 'person',
                keywords: ['name', 'email', 'photo', 'avatar', 'picture'],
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
    {
        heading: 'Organizations',
        pages: [
            {
                label: 'Self-employed',
                href: '/settings/self-employed',
                icon: 'work',
                keywords: ['organization', 'morocco', 'ice', 'if', 'cnss', 'logo', 'signature', 'address'],
            },
            {
                label: 'LLC',
                href: '/settings/llc',
                icon: 'business-entity',
                keywords: [
                    'organization',
                    'company',
                    'wyoming',
                    'usa',
                    'ein',
                    'registered agent',
                    'owner',
                    'documents',
                    'logo',
                    'signature',
                    'address',
                ],
            },
        ],
    },
];

export const settingsPages = settingsSections.flatMap((section) => section.pages);

/** The settings open on their first page. */
export const settings: AppPage = { label: 'Settings', href: settingsPages[0].href, icon: 'settings' };

/** The page that going back from a path leads to, unless it's at the top. */
export function parentPage(path: string) {
    if (path === settings.href) return undefined;
    if (path.startsWith('/settings/')) return settings;

    return mainPages.find(({ href }) => path.startsWith(`${href}/`));
}
