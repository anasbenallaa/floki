import { router } from '@inertiajs/react';
import { Button, Segment } from '@xco-agency/corex-ui';

import type { OrganizationType } from '@/lib/invoices/invoice';

const organizations: { value: OrganizationType; label: string }[] = [
    { value: 'self-employed', label: 'Self-employed' },
    { value: 'llc', label: 'LLC' },
];

interface Props {
    /** The page that has an address for every organization and year. */
    page: string;
    organization: OrganizationType;
    year: number;
    firstYear: number;
    lastYear: number;
}

/** Switches a page to another organization or year. */
export function OrganizationYear({ page, organization, year, firstYear, lastYear }: Props) {
    const visit = (organization: OrganizationType, year: number) => router.visit(`${page}/${organization}/${year}`);

    return (
        <div className="flex items-center justify-between gap-3 max-sm:flex-col max-sm:items-stretch">
            <Segment
                accessibilityLabel="Organization"
                options={organizations}
                value={organization}
                onChange={(organization) => visit(organization, year)}
            />
            <nav
                aria-label="Year"
                className="flex items-center justify-between gap-1 text-[13px] font-medium tabular-nums"
            >
                <Button
                    variant="tertiary"
                    icon="chevron-left"
                    accessibilityLabel={String(year - 1)}
                    disabled={year === firstYear}
                    onClick={() => visit(organization, year - 1)}
                />
                {year}
                <Button
                    variant="tertiary"
                    icon="chevron-right"
                    accessibilityLabel={String(year + 1)}
                    disabled={year === lastYear}
                    onClick={() => visit(organization, year + 1)}
                />
            </nav>
        </div>
    );
}
