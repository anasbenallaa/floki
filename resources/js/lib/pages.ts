import type { Button, IconType } from '@xco-agency/corex-ui';
import type { ComponentProps } from 'react';

import { cloudflareTokensView, emailAccountsView, loginsView, serversView, storageKeysView } from '@/lib/vault';
import { apiKeysView, numbersView, sendView } from '@/lib/whatsapp';

// Icon and Button each know icons that the other doesn't, and pages are shown with both...
type PageIcon = NonNullable<IconType & ComponentProps<typeof Button>['icon']>;

/** A page that the sidebar lists under another, which opens to show them. */
export interface AppSubpage {
    label: string;
    href: string;
    icon?: PageIcon;
    /** Other paths that belong to it, when its own isn't their start. */
    also?: string[];
    /** Other words that find the page in a search. */
    keywords?: string[];
}

export interface AppPage {
    label: string;
    href: string;
    icon: PageIcon;
    /** Other words that find the page in a search. */
    keywords?: string[];
    /** The pages under it link to each other, so they don't need a way back. */
    isTopLevel?: boolean;
    /** Pages listed in a second sidebar when this one is open. */
    children?: AppSubpage[];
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
                    'personal',
                    'daily',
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
                label: 'Buckets',
                href: '/buckets',
                icon: 'database',
                keywords: ['storage', 'files', 'folders', 'upload', 'r2', 's3', 'cloudflare', 'objects'],
                isTopLevel: true,
            },
            {
                label: 'WhatsApp',
                href: '/whatsapp',
                icon: 'chat',
                keywords: ['messages', 'chats', 'conversations', 'numbers', 'qr', 'api keys', 'clients', 'send'],
                children: [
                    {
                        ...numbersView,
                        also: ['/whatsapp/numbers'],
                        keywords: ['clients', 'phones', 'qr code', 'link', 'sessions'],
                    },
                    { ...sendView, keywords: ['compose', 'invoice', 'attachment', 'image', 'log'] },
                    { ...apiKeysView, keywords: ['tokens', 'integrations', 'send', 'systems'] },
                ],
            },
            {
                label: 'Vault',
                href: '/vault',
                icon: 'key',
                keywords: [
                    'logins',
                    'passwords',
                    'websites',
                    'storage',
                    'keys',
                    'secrets',
                    'r2',
                    's3',
                    'email',
                    'smtp',
                    'cloudflare',
                    'ssh',
                    'servers',
                    'terminal',
                ],
                children: [
                    { ...loginsView, also: ['/vault/logins'], keywords: ['passwords', 'websites', 'usernames'] },
                    { ...storageKeysView, keywords: ['access keys', 'secrets', 'bucket', 'r2', 's3'] },
                    { ...emailAccountsView, keywords: ['mail', 'smtp', 'resend', 'brevo', 'api keys', 'secrets'] },
                    { ...cloudflareTokensView, keywords: ['r2', 'api token', 'buckets', 'metrics', 'secrets'] },
                    { ...serversView, keywords: ['ssh', 'vps', 'terminal', 'shell', 'hosts', 'secrets'] },
                ],
            },
        ],
    },
];

export const mainPages = mainSections.flatMap((section) => section.pages);

const isUnder = (path: string, href: string) => path === href || path.startsWith(`${href}/`);

/** The page under another that a path belongs to, the one that fits it closest when their paths overlap. */
export function activeSubpage({ children = [] }: AppPage, path: string) {
    let best: { page: AppSubpage; length: number } | undefined;

    for (const page of children) {
        for (const href of [page.href, ...(page.also ?? [])]) {
            if (isUnder(path, href) && href.length > (best?.length ?? -1)) best = { page, length: href.length };
        }
    }

    return best?.page;
}

/** Where a page can be opened from a menu or a search, which has no room to open one page to show the ones in it. */
export const navLinks: AppPage[] = mainPages.flatMap((page) =>
    page.children
        ? page.children.map(({ label, href, keywords = [] }) => ({
              label: `${page.label}: ${label}`,
              href,
              icon: page.icon,
              keywords: [page.label, ...(page.keywords ?? []), ...keywords],
          }))
        : [page],
);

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
                label: 'Mobile devices',
                href: '/settings/devices',
                icon: 'status-active',
                keywords: ['security', 'phone', 'iphone', 'ios', 'app', 'revoke', 'approve'],
            },
            {
                label: 'Passkeys',
                href: '/settings/passkeys',
                icon: 'passkey',
                keywords: ['security', 'login', 'fingerprint', 'face'],
            },
            {
                label: 'AI',
                href: '/settings/ai',
                icon: 'chat',
                keywords: ['ai', 'assistant', 'model', 'deepseek', 'ollama', 'qwen'],
            },
            {
                label: 'MCP keys',
                href: '/settings/mcp',
                icon: 'key',
                keywords: ['ai', 'api', 'token', 'connect', 'claude', 'grok', 'cursor', 'assistant'],
            },
            {
                label: 'MCP servers',
                href: '/settings/mcp-servers',
                icon: 'code',
                keywords: ['ai', 'mcp', 'coolify', 'server', 'deploy', 'remote', 'tools', 'assistant'],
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
    return [...mainPages, ...settingsPages].find(({ href }) => isUnder(path, href));
}

/** The main page whose second sidebar a path belongs to, when it has pages under it. */
export function sectionFor(path: string) {
    return mainPages.find((page) => page.children?.length && isUnder(path, page.href));
}
