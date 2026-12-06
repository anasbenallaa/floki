import { Link } from '@inertiajs/react';
import { Icon, SearchField } from '@xco-agency/corex-ui';
import { memo, useState } from 'react';

import { CardFrame, CardLoading, CardNote } from '@/components/dashboard/card-grid';
import { WebsiteIcon } from '@/components/website-icon';
import type { CardSize, Shortcut } from '@/lib/dashboard';
import { hasWords } from '@/lib/search';
import { websiteURL } from '@/lib/websites';

/** As many as fill the rows of the card. */
const shownBySize: Record<CardSize, number> = { small: 4, medium: 6, large: 9, full: 12 };

export const VaultCard = memo(function VaultCard({ logins, size }: { logins?: Shortcut[]; size: CardSize }) {
    const [search, setSearch] = useState('');
    const description = 'Shortcuts to your logins';

    if (!logins) {
        return (
            <CardFrame id="vault" description={description} href="/vault">
                <CardLoading />
            </CardFrame>
        );
    }

    if (logins.length === 0) {
        return (
            <CardFrame id="vault" description={description} href="/vault">
                <CardNote>No logins yet. Save the passwords of the websites you use in the vault.</CardNote>
            </CardFrame>
        );
    }

    const found = logins.filter(({ websites, username }) => hasWords(search, [...websites, username]));

    return (
        <CardFrame
            id="vault"
            description={search ? `${found.length} of ${logins.length} logins` : description}
            href="/vault"
        >
            <SearchField
                label="Search logins"
                labelAccessibilityVisibility="exclusive"
                placeholder={`Search ${logins.length} logins`}
                value={search}
                onChange={setSearch}
            />
            {found.length === 0 ? (
                <CardNote>No logins found. Try another website or username.</CardNote>
            ) : (
                <ul className="-mx-2 grid grid-cols-1 @md:grid-cols-2 @3xl:grid-cols-3">
                    {found.slice(0, shownBySize[size]).map((login) => (
                        <li key={login.id}>
                            <ShortcutRow {...login} />
                        </li>
                    ))}
                </ul>
            )}
        </CardFrame>
    );
});

/** Opens the login in the vault, or its website in another tab. */
function ShortcutRow({ id, websites: [website], username }: Shortcut) {
    return (
        <div className="group flex items-center rounded-lg hover:bg-neutral-50">
            <Link
                href={`/vault/logins/${id}`}
                className="focus-ring flex min-w-0 flex-1 items-center gap-3 rounded-lg p-2 text-[13px] leading-5"
            >
                <WebsiteIcon key={website} website={website} />
                <span className="min-w-0">
                    <span className="block truncate font-medium text-neutral-950">{website}</span>
                    <span className="block truncate text-neutral-500">{username ?? 'No username'}</span>
                </span>
            </Link>
            <a
                href={websiteURL(website)}
                target="_blank"
                rel="noreferrer"
                aria-label={`Open ${website} in a new tab`}
                className="focus-ring mr-1 flex size-8 shrink-0 items-center justify-center rounded-lg opacity-0 group-hover:opacity-100 hover:bg-neutral-100 focus-visible:opacity-100 pointer-coarse:opacity-100"
            >
                <Icon source="external" color="subdued" />
            </a>
        </div>
    );
}
