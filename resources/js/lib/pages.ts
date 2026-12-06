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
    /** The pages under it link to each other, so they don't need a way back. */
    isTopLevel?: boolean;
}

interface SettingsSection {
    heading: string;
    pages: AppPage[];
}

interface MainSection {
    /** Sections without a heading stand on their own, like Home. */
    heading?: string;
    pages: AppPage[];
}

export const mainSections: MainSection[] = [
    {
        pages: [{ label: 'Home', href: '/dashboard', icon: 'home' }],
    },
    {
        heading: 'Sales',
        pages: [
            {
                label: 'Clients',
                href: '/clients',
                icon: 'person',
                keywords: ['customers', 'companies', 'individuals', 'people', 'contacts'],
            },
            {
                label: 'Income',
                href: '/income',
                icon: 'incoming',
                keywords: [
                    'revenue',
                    "chiffre d'affaires",
                    'money',
                    'tax',
                    'cnss',
                    'profit',
                    'quarter',
                    'declaration',
                    'clients',
                    'llc',
                    'self-employed',
                ],
                isTopLevel: true,
            },
            {
                label: 'Invoices',
                href: '/invoices',
                icon: 'receipt',
                keywords: ['facture', 'billing', 'clients', 'customers', 'pdf', 'print', 'income', 'self-employed'],
            },
        ],
    },
    {
        heading: 'Money',
        pages: [
            {
                label: 'Expenses',
                href: '/expenses',
                icon: 'wallet',
                keywords: [
                    'budget',
                    'money',
                    'costs',
                    'spending',
                    'fixed',
                    'variable',
                    'recurring',
                    'llc',
                    'self-employed',
                ],
                isTopLevel: true,
            },
            {
                label: 'Loans',
                href: '/loans',
                icon: 'money',
                keywords: [
                    'credits',
                    'debts',
                    'money',
                    'lent',
                    'borrowed',
                    'owed',
                    'payments',
                    'personal',
                    'self-employed',
                ],
                isTopLevel: true,
            },
            {
                label: 'Electricity',
                href: '/electricity',
                icon: 'bolt',
                keywords: [
                    'kahraba',
                    'sub-meter',
                    'meter',
                    'kwh',
                    'receipt',
                    'tranche',
                    'tppan',
                    'onee',
                    'household',
                    'bill',
                ],
            },
        ],
    },
    {
        heading: 'Tools',
        pages: [
            {
                label: 'Uptime',
                href: '/uptime',
                icon: 'status-active',
                keywords: ['server', 'status', 'monitors', 'websites', 'up', 'down', 'kuma'],
                isTopLevel: true,
            },
            {
                label: 'Vault',
                href: '/vault',
                icon: 'key',
                keywords: ['logins', 'passwords', 'websites', 'storage', 'keys', 'secrets', 'r2', 's3'],
            },
        ],
    },
];

export const mainPages = mainSections.flatMap((section) => section.pages);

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
                keywords: [
                    'organization',
                    'morocco',
                    'ice',
                    'if',
                    'cnss',
                    'logo',
                    'signature',
                    'stamp',
                    'cachet',
                    'address',
                ],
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
                    'banks',
                    'accounts',
                    'payment processors',
                    'balance',
                    'wise',
                    'payoneer',
                    'paypal',
                    'stripe',
                    'owner',
                    'documents',
                    'logo',
                    'signature',
                    'address',
                ],
            },
            {
                label: 'Invoice designs',
                href: '/settings/invoices',
                icon: 'receipt',
                keywords: ['organization', 'invoices', 'template', 'editor', 'style', 'logo'],
            },
        ],
    },
    {
        heading: 'Household',
        pages: [
            {
                label: 'Electricity',
                href: '/settings/electricity',
                icon: 'bolt',
                keywords: ['kahraba', 'tariff', 'tranches', 'tppan', 'vat', 'fixed fees', 'sub-meter', 'kwh', 'onee'],
            },
        ],
    },
];

export const settingsPages = settingsSections.flatMap((section) => section.pages);

/** The settings open on their first page. */
export const settings: AppPage = { label: 'Settings', href: settingsPages[0].href, icon: 'settings' };

/** The page of a sidebar that a path belongs to. */
export function sidebarPage(path: string) {
    return [...mainPages, ...settingsPages].find(({ href }) => path === href || path.startsWith(`${href}/`));
}
