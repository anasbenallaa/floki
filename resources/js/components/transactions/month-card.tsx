import { router, usePage } from '@inertiajs/react';
import { Badge, Button, Card, Table, Text, Tooltip } from '@xco-agency/corex-ui';
import { useLayoutEffect, useRef, useState } from 'react';

import { formatDate, today } from '@/lib/dates';
import { months } from '@/lib/expenses';
import { newDayIn } from '@/lib/income';
import { formatMoney } from '@/lib/money';
import { firstDayOf, isLocked, lastDayOf, type Ledger, ledgerCurrency, type Transaction } from '@/lib/transactions';
import { useSaved } from '@/lib/use-saved';

interface Props {
    /** January is 0. */
    month: number;
    year: number;
    ledger: Ledger;
    onAdd: (day: string) => void;
    onEdit: (transaction: Transaction) => void;
}

/** How much of the next row shows under the fade when a month is collapsed. */
const peekRatio = 0.7;

/**
 * Months with no saved preference start expanded when they are the current month, and collapsed otherwise.
 * Change this to flip that default.
 */
export function defaultMonthCollapsed(year: number, month: number, now = today()) {
    return year !== Number(now.slice(0, 4)) || month !== Number(now.slice(5, 7)) - 1;
}

export function MonthCard({ month, year, ledger, onAdd, onEdit }: Props) {
    const [locking, setLocking] = useState(false);
    const name = months[month];
    const firstDay = firstDayOf(year, month);
    const hasStarted = firstDay <= today();
    const locked = isLocked(ledger, month);
    const entries = ledger.entries.filter(({ date }) => date.startsWith(firstDay.slice(0, 7)));
    const { profit } = ledger.months[month];
    const accountName = (id: number | null) => ledger.accounts.find((account) => account.id === id)?.name ?? '';
    const canCollapse = entries.length > 2;
    const [collapsed, setCollapsed] = useMonthCollapsed(year, month);
    const folded = canCollapse && collapsed;
    const entryKey = entries.map(({ id }) => id).join(',');
    const { frameRef, tableRef, height } = useCollapsibleHeight(folded, canCollapse, entryKey);

    function toggleLock() {
        const url = `/income/llc/locked-months/${year}/${month + 1}`;
        const options = {
            preserveScroll: true,
            onStart: () => setLocking(true),
            onFinish: () => setLocking(false),
            onError: (errors: Record<string, string>) => router.flash('toast', errors.month ?? "It couldn't be locked"),
        };

        if (locked) router.delete(url, options);
        else router.put(url, {}, options);
    }

    const toggleLabel = folded ? `Expand ${name}` : `Collapse ${name}`;

    return (
        <Card padding="none">
            {/* Corex leaves a gap between what is in a card... */}
            <div>
                <div className="flex min-h-12 items-center gap-3 py-2 pr-2 pl-4 text-[13px] text-neutral-950">
                    <div className="flex flex-1 items-center gap-2">
                        <h2 className="font-semibold">{name}</h2>
                        {locked && <Badge tone="success">Locked</Badge>}
                    </div>
                    {entries.length > 0 ? (
                        <span className="tabular-nums">
                            <span className="text-neutral-500 max-sm:hidden">Profit </span>
                            <span className="font-semibold">{formatMoney(profit, ledgerCurrency)}</span>
                        </span>
                    ) : (
                        <span className="text-neutral-500">No transactions</span>
                    )}
                    {hasStarted && (
                        <Button variant="tertiary" loading={locking} onClick={toggleLock}>
                            {locked ? 'Unlock' : 'Lock'}
                        </Button>
                    )}
                    {canCollapse && (
                        <Tooltip content={toggleLabel}>
                            <Button
                                variant="tertiary"
                                icon={folded ? 'chevron-down' : 'chevron-up'}
                                accessibilityLabel={toggleLabel}
                                aria-expanded={!folded}
                                onClick={() => setCollapsed(!collapsed)}
                            />
                        </Tooltip>
                    )}
                    {hasStarted && !locked && (
                        <Button
                            variant="tertiary"
                            icon="plus"
                            accessibilityLabel={`Add a transaction in ${name}`}
                            onClick={() => onAdd(newDayIn(firstDay, lastDayOf(year, month)))}
                        />
                    )}
                </div>
                {entries.length > 0 && (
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
                            <div ref={tableRef}>
                                <Table>
                                    <Table.HeaderRow>
                                        <Table.HeaderCell listSlot="primary">Transaction</Table.HeaderCell>
                                        <Table.HeaderCell listSlot="inline">Date</Table.HeaderCell>
                                        <Table.HeaderCell listSlot="labeled">Account</Table.HeaderCell>
                                        <Table.HeaderCell listSlot="labeled" format="currency">
                                            Amount
                                        </Table.HeaderCell>
                                        <Table.HeaderCell listSlot="secondary">
                                            <Text accessibilityVisibility="exclusive">Actions</Text>
                                        </Table.HeaderCell>
                                    </Table.HeaderRow>
                                    <Table.Body>
                                        {entries.map((entry) => {
                                            const { title, details } = describe(entry, ledger);

                                            return (
                                                <Table.Row
                                                    key={entry.id}
                                                    onClick={locked ? undefined : () => onEdit(entry)}
                                                >
                                                    <Table.Cell>
                                                        <span className="flex items-center gap-2">
                                                            <span className="font-medium text-neutral-950">
                                                                {title}
                                                            </span>
                                                            {entry.is_draft && <Badge tone="attention">Draft</Badge>}
                                                        </span>
                                                        {/* Without a width of its own, it doesn't make the table wider than the card... */}
                                                        {details && (
                                                            <span
                                                                title={details}
                                                                className="block w-0 min-w-full truncate font-normal text-neutral-500"
                                                            >
                                                                {details}
                                                            </span>
                                                        )}
                                                    </Table.Cell>
                                                    <Table.Cell>{formatDate(entry.date)}</Table.Cell>
                                                    <Table.Cell>
                                                        {entry.type === 'transfer'
                                                            ? `${accountName(entry.account_id)} → ${accountName(entry.to_account_id)}`
                                                            : accountName(entry.account_id) || 'Paid by you'}
                                                    </Table.Cell>
                                                    <Table.Cell>
                                                        <Amount entry={entry} ledger={ledger} />
                                                    </Table.Cell>
                                                    <Table.Cell>
                                                        {/* A click on it reaches the row... */}
                                                        {!locked && (
                                                            <div className="flex justify-end">
                                                                <Button
                                                                    variant="tertiary"
                                                                    icon="edit"
                                                                    accessibilityLabel={`Edit ${title} of ${formatDate(entry.date)}`}
                                                                />
                                                            </div>
                                                        )}
                                                    </Table.Cell>
                                                </Table.Row>
                                            );
                                        })}
                                    </Table.Body>
                                </Table>
                            </div>
                        </div>
                        {folded && (
                            <button
                                type="button"
                                aria-label={`Show all ${name} transactions`}
                                onClick={() => setCollapsed(false)}
                                className="absolute inset-x-0 bottom-0 z-1 h-11 cursor-pointer border-0 bg-linear-to-t from-white from-30% via-white/70 to-transparent shadow-[inset_0_-12px_16px_-10px_rgba(0,0,0,0.12)]"
                            />
                        )}
                    </div>
                )}
            </div>
        </Card>
    );
}

/** The preference of each month, kept per visitor, organization, year and month. */
function useMonthCollapsed(year: number, month: number) {
    const userId = usePage().props.auth.user?.id ?? 0;
    const key = `llc-income-month:${userId}:llc:${year}:${month + 1}`;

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
function useCollapsibleHeight(folded: boolean, enabled: boolean, entryKey: string) {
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

/** The amount with its way, and what else there is to know about it. */
function Amount({ entry, ledger }: { entry: Transaction; ledger: Ledger }) {
    const { type, amount, currency, fee, to_amount, amount_usd } = entry;
    const sign = { in: '+', out: '−', transfer: '' }[type];
    const toCurrency = ledger.accounts.find(({ id }) => id === entry.to_account_id)?.currency;
    const notes = [
        fee > 0 && `Fee ${formatMoney(fee, currency)}`,
        type === 'transfer' && toCurrency && toCurrency !== currency && `${formatMoney(to_amount ?? 0, toCurrency)} in`,
        type !== 'transfer' && currency !== 'USD' && `≈ ${formatMoney(amount_usd, 'USD')}`,
    ].filter(Boolean);

    return (
        <span className="tabular-nums">
            {sign}
            {formatMoney(amount, currency)}
            {notes.length > 0 && <span className="block font-normal text-neutral-500">{notes.join(' · ')}</span>}
        </span>
    );
}

/** The description comes first, as the name of who paid is the same for many. */
function describe(entry: Transaction, { categories }: Ledger) {
    const category = categories.find(({ value }) => value === entry.category)?.label;
    const parts = [entry.description, entry.name, category, entry.type === 'transfer' ? 'Transfer' : undefined].filter(
        (part): part is string => Boolean(part),
    );
    const [title = 'No details yet', ...details] = parts;

    return { title, details: details.join(' · ') };
}
