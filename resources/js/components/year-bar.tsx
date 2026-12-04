import { router } from '@inertiajs/react';
import { Button } from '@xco-agency/corex-ui';
import type { ReactNode } from 'react';

interface Props {
    /** The page that has an address for every year. */
    page: string;
    year: number;
    firstYear: number;
    lastYear: number;
    /** What's beside the year when there's enough room, and below it otherwise. */
    children?: ReactNode;
}

/** Switches a page to another year. */
export function YearBar({ page, year, firstYear, lastYear, children }: Props) {
    return (
        <div className="@container relative z-10">
            <div className="flex flex-wrap items-center justify-end gap-3">
                {children && (
                    <>
                        {/* As wide as the year, so what's between them is in the center... */}
                        <div className="flex-1 @max-4xl:hidden" />
                        <div className="@max-4xl:order-last @max-4xl:w-full">{children}</div>
                    </>
                )}
                <nav
                    aria-label="Year"
                    className="flex items-center justify-between gap-1 text-[13px] font-medium tabular-nums max-sm:w-full @4xl:flex-1 @4xl:justify-end"
                >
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
            </div>
        </div>
    );
}
