import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { buttonVariants } from '@/components/ui/button';
import { cn } from '@/lib/utils';

const links = [
    { title: 'Profile', href: '/settings/profile' },
    { title: 'Password', href: '/settings/password' },
    { title: 'Appearance', href: '/settings/appearance' },
];

export default function SettingsLayout({ children }: { children: ReactNode }) {
    const path = usePage().url.split('?')[0];

    return (
        <div className="flex flex-col gap-6 p-2">
            <header>
                <h1 className="text-lg font-semibold">Settings</h1>
                <p className="text-sm text-muted-foreground">Manage your profile and account settings</p>
            </header>
            <div className="flex flex-col gap-6 lg:flex-row lg:gap-12">
                <nav aria-label="Settings" className="flex gap-1 lg:w-48 lg:flex-col">
                    {links.map(({ title, href }) => (
                        <Link
                            key={href}
                            href={href}
                            aria-current={path === href ? 'page' : undefined}
                            className={cn(
                                buttonVariants({ variant: 'ghost' }),
                                'justify-start aria-[current=page]:bg-muted',
                            )}
                        >
                            {title}
                        </Link>
                    ))}
                </nav>
                <div className="flex w-full max-w-xl flex-col gap-6">{children}</div>
            </div>
        </div>
    );
}
