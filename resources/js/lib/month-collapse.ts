import { usePage } from '@inertiajs/react';
import { useLayoutEffect, useRef, useState } from 'react';

import { today } from '@/lib/dates';
import { useSaved } from '@/lib/use-saved';

/** How much of the next row shows under the fade when a month is collapsed. */
export const peekRatio = 0.7;

export type IncomeOrganization = 'llc' | 'self-employed';

/**
 * Months with no saved preference start expanded when they are the current month, and collapsed otherwise.
 * Change this to flip that default.
 */
export function defaultMonthCollapsed(year: number, month: number, now = today()) {
    return year !== Number(now.slice(0, 4)) || month !== Number(now.slice(5, 7)) - 1;
}

/** The preference of each month, kept per visitor, organization, year and month. */
export function useMonthCollapsed(organization: IncomeOrganization, year: number, month: number) {
    const userId = usePage().props.auth.user?.id ?? 0;
    const key =
        organization === 'llc'
            ? `llc-income-month:${userId}:llc:${year}:${month + 1}`
            : `self-employed-income-month:${userId}:self-employed:${year}:${month + 1}`;

    return useSaved(key, defaultMonthCollapsed(year, month));
}

/**
 * Corex tables use display:contents hosts, so the painted size lives in the shadow tree
 * (.table-wrapper for the table, .table-cell for a row).
 */
function visualBox(el: Element | null | undefined) {
    if (!el) return undefined;

    const painted = el.shadowRoot?.querySelector('.table-wrapper, .table-cell, .table-header');
    const box = (painted ?? el).getBoundingClientRect();

    return box.height > 0 ? box : undefined;
}

function tableHeight(root: HTMLElement, folded: boolean) {
    const table = root.querySelector('s-table') ?? root;
    const tableBox = visualBox(table) ?? visualBox(root) ?? root.getBoundingClientRect();
    if (tableBox.height <= 0) return undefined;
    if (!folded) return tableBox.height;

    const rows = table.querySelectorAll('s-table-row');
    if (rows.length <= 2) return tableBox.height;

    const third = visualBox(rows[2].querySelector('s-table-cell'));
    if (!third) return undefined;

    return third.top - tableBox.top + third.height * peekRatio;
}

/** The height of the table, either fully open or cut off after two rows with a peek of the next. */
export function useCollapsibleHeight(folded: boolean, enabled: boolean, entryKey: string) {
    const frameRef = useRef<HTMLDivElement>(null);
    const tableRef = useRef<HTMLDivElement>(null);
    const [height, setHeight] = useState<number>();

    useLayoutEffect(() => {
        const table = tableRef.current;
        if (!table || !enabled) {
            setHeight(undefined);
            return;
        }

        const update = () => {
            const next = tableHeight(table, folded);
            if (next !== undefined) setHeight(next);
        };

        update();
        const frame = requestAnimationFrame(update);
        const observer = new ResizeObserver(update);
        observer.observe(table);
        const wrapper = table.querySelector('s-table')?.shadowRoot?.querySelector('.table-wrapper');
        if (wrapper) observer.observe(wrapper);

        return () => {
            cancelAnimationFrame(frame);
            observer.disconnect();
        };
    }, [folded, enabled, entryKey]);

    return { frameRef, tableRef, height };
}
