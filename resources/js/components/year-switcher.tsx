import { router } from '@inertiajs/react';
import { Button } from '@xco-agency/corex-ui';

interface Props {
    /** The page that has an address for every year. */
    page: string;
    year: number;
    firstYear: number;
    lastYear: number;
}

/** Switches a page to another year. */
export function YearSwitcher({ page, year, firstYear, lastYear }: Props) {
    return (
        <nav aria-label="Year" className="flex items-center gap-1 font-medium tabular-nums">
            <Button
                variant="tertiary"
                icon="chevron-left"
                accessibilityLabel={String(year - 1)}
                disabled={year === firstYear}
                onClick={() => router.visit(`${page}/${year - 1}`)}
            />
            {year}
            <Button
                variant="tertiary"
                icon="chevron-right"
                accessibilityLabel={String(year + 1)}
                disabled={year === lastYear}
                onClick={() => router.visit(`${page}/${year + 1}`)}
            />
        </nav>
    );
}
