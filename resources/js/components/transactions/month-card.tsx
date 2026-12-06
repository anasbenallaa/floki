import { router } from '@inertiajs/react';
import { Badge, Button, Card, Table, Text } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { CollapsibleMonthTable, MonthCollapseToggle } from '@/components/month-collapse';
import { formatDate, today } from '@/lib/dates';
import { months } from '@/lib/expenses';
import { newDayIn } from '@/lib/income';
import { formatMoney } from '@/lib/money';
import { useMonthCollapsed } from '@/lib/month-collapse';
import { firstDayOf, isLocked, lastDayOf, type Ledger, ledgerCurrency, type Transaction } from '@/lib/transactions';

interface Props {
    /** January is 0. */
    month: number;
    year: number;
    ledger: Ledger;
    onAdd: (day: string) => void;
    onEdit: (transaction: Transaction) => void;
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
    const [collapsed, setCollapsed] = useMonthCollapsed('llc', year, month);
    const folded = canCollapse && collapsed;
    const entryKey = entries.map(({ id }) => id).join(',');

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
                        <MonthCollapseToggle name={name} folded={folded} onToggle={() => setCollapsed(!collapsed)} />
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
                    <CollapsibleMonthTable
                        name={name}
                        itemLabel="transactions"
                        folded={folded}
                        canCollapse={canCollapse}
                        entryKey={entryKey}
                        onExpand={() => setCollapsed(false)}
                    >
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
                                        <Table.Row key={entry.id} onClick={locked ? undefined : () => onEdit(entry)}>
                                            <Table.Cell>
                                                <span className="flex items-center gap-2">
                                                    <span className="font-medium text-neutral-950">{title}</span>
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
                    </CollapsibleMonthTable>
                )}
            </div>
        </Card>
    );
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
