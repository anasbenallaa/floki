import { router } from '@inertiajs/react';
import { Button } from '@xco-agency/corex-ui';
import type { ReactNode } from 'react';

interface NavProps {
    /** The page that has an address for every year. */
    page: string;
    year: number;
    firstYear: number;
    lastYear: number;
    className?: string;
}

/** Switches a page to another year. */
export function YearNav({ page, year, firstYear, lastYear, className = '' }: NavProps) {
    return (
        <nav
            aria-label="Year"
            className={`flex items-center justify-between gap-1 text-[13px] font-medium tabular-nums ${className}`}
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
    );
}

interface Props extends Omit<NavProps, 'className'> {
    /** What's beside the year when there's enough room, and below it otherwise. */
    children?: ReactNode;
}

/** The year of a page, with what it adds up to beside it. */
export function YearBar({ children, ...nav }: Props) {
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
                <YearNav {...nav} className="max-sm:w-full @4xl:flex-1 @4xl:justify-end" />
            </div>
        </div>
    );
}
