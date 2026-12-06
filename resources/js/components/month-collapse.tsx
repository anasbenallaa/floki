import { Button, Tooltip } from '@xco-agency/corex-ui';
import type { ReactNode } from 'react';

import { useCollapsibleHeight } from '@/lib/month-collapse';

/** The chevron that opens or folds a month card, shown only when the month can collapse. */
export function MonthCollapseToggle({
    name,
    folded,
    onToggle,
}: {
    name: string;
    folded: boolean;
    onToggle: () => void;
}) {
    const label = folded ? `Expand ${name}` : `Collapse ${name}`;

    return (
        <Tooltip content={label}>
            <Button
                variant="tertiary"
                icon={folded ? 'chevron-down' : 'chevron-up'}
                accessibilityLabel={label}
                aria-expanded={!folded}
                onClick={onToggle}
            />
        </Tooltip>
    );
}

/** A month table that can cut off after two rows, with the next row peeking under a fade. */
export function CollapsibleMonthTable({
    name,
    itemLabel,
    folded,
    canCollapse,
    entryKey,
    onExpand,
    children,
}: {
    name: string;
    /** Used in the fade button, e.g. "transactions" or "income". */
    itemLabel: string;
    folded: boolean;
    canCollapse: boolean;
    entryKey: string;
    onExpand: () => void;
    children: ReactNode;
}) {
    const { frameRef, tableRef, height } = useCollapsibleHeight(folded, canCollapse, entryKey);

    return (
        <div className="relative">
            <div
                ref={frameRef}
                style={canCollapse && height !== undefined ? { height } : undefined}
                className={
                    canCollapse
                        ? 'overflow-hidden transition-[height] duration-300 ease-out motion-reduce:transition-none'
                        : undefined
                }
            >
                <div ref={tableRef}>{children}</div>
            </div>
            {folded && (
                <button
                    type="button"
                    aria-label={`Show all ${name} ${itemLabel}`}
                    onClick={onExpand}
                    className="absolute inset-x-0 bottom-0 z-1 h-11 cursor-pointer border-0 bg-linear-to-t from-white from-30% via-white/70 to-transparent shadow-[inset_0_-12px_16px_-10px_rgba(0,0,0,0.12)]"
                />
            )}
        </div>
    );
}
