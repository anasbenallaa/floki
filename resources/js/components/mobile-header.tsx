import { Link, usePage } from '@inertiajs/react';
import { Button, InlineStack, Menu } from '@xco-agency/corex-ui';

import { AlertsButton } from '@/components/alerts-button';
import { AppLogo } from '@/components/app-logo';
import { logOut } from '@/lib/log-out';
import { mainPages, settingsPages } from '@/lib/pages';

export function MobileHeader({ onSearch }: { onSearch: () => void }) {
    const { name } = usePage().props;

    return (
        <InlineStack justifyContent="space-between" alignItems="center" padding="small-200">
            <Link href="/dashboard" aria-label={name}>
                <AppLogo width={24} className="text-white" />
            </Link>
            <InlineStack gap="small-300" alignItems="center">
                <Button variant="tertiary" icon="search" accessibilityLabel="Search" onClick={onSearch} />
                <AlertsButton />
                <Button variant="tertiary" icon="menu" accessibilityLabel="Open menu" commandFor="mobile-menu" />
            </InlineStack>
            <Menu id="mobile-menu" accessibilityLabel="Menu">
                {[...mainPages, ...settingsPages].map(({ label, href, icon }) => (
                    <Button key={href} href={href} icon={icon}>
                        {label}
                    </Button>
                ))}
                <Button icon="exit" onClick={logOut}>
                    Log out
                </Button>
            </Menu>
        </InlineStack>
    );
}
