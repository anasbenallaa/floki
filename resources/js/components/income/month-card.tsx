import { Badge, Button, Card, Link, Table, Text } from '@xco-agency/corex-ui';

import { CollapsibleMonthTable, MonthCollapseToggle } from '@/components/month-collapse';
import { formatDate, today } from '@/lib/dates';
import { months } from '@/lib/expenses';
import { formatRate, type Income, newDayIn } from '@/lib/income';
import { formatAmount, formatMoney, sum } from '@/lib/money';
import { useMonthCollapsed } from '@/lib/month-collapse';

interface Props {
    /** January is 0. */
    month: number;
    year: number;
    incomes: Income[];
    /** A declared quarter, so its income stays as it was declared. */
    locked?: boolean;
    onAdd: (day: string) => void;
    onEdit: (income: Income) => void;
    onReceipt: (income: Income) => void;
}

export function MonthCard({ month, year, incomes, locked = false, onAdd, onEdit, onReceipt }: Props) {
    const name = months[month];
    const prefix = `${year}-${String(month + 1).padStart(2, '0')}`;
    const firstDay = `${prefix}-01`;
    const canCollapse = incomes.length > 2;
    const [collapsed, setCollapsed] = useMonthCollapsed('self-employed', year, month);
    const folded = canCollapse && collapsed;
    const entryKey = incomes.map(({ id }) => id).join(',');

    return (
        <Card padding="none">
            {/* Corex leaves a gap between what is in a card... */}
            <div>
                <div className="flex min-h-12 items-center gap-3 py-2 pr-2 pl-4 text-[13px] text-neutral-950">
                    <div className="flex flex-1 items-center gap-2">
                        <h2 className="font-semibold">{name}</h2>
                        {locked && <Badge tone="success">Locked</Badge>}
                    </div>
                    {incomes.length > 0 ? (
                        <span className="font-semibold tabular-nums">
                            {formatAmount(sum(incomes.map(({ amount }) => amount)))}
                        </span>
                    ) : (
                        <span className="text-neutral-500">No income</span>
                    )}
                    {canCollapse && (
                        <MonthCollapseToggle name={name} folded={folded} onToggle={() => setCollapsed(!collapsed)} />
                    )}
                    {firstDay <= today() && !locked && (
                        <Button
                            variant="tertiary"
                            icon="plus"
                            accessibilityLabel={`Add income in ${name}`}
                            onClick={() => onAdd(newDayIn(firstDay, `${prefix}-31`))}
                        />
                    )}
                </div>
                {incomes.length > 0 && (
                    <CollapsibleMonthTable
                        name={name}
                        itemLabel="income"
                        folded={folded}
                        canCollapse={canCollapse}
                        entryKey={entryKey}
                        onExpand={() => setCollapsed(false)}
                    >
                        <Table>
                            <Table.HeaderRow>
                                <Table.HeaderCell listSlot="primary">Client</Table.HeaderCell>
                                <Table.HeaderCell listSlot="inline">Received on</Table.HeaderCell>
                                <Table.HeaderCell listSlot="labeled">Invoice</Table.HeaderCell>
                                <Table.HeaderCell listSlot="labeled" format="currency">
                                    Amount
                                </Table.HeaderCell>
                                <Table.HeaderCell listSlot="labeled" format="currency">
                                    Tax
                                </Table.HeaderCell>
                                <Table.HeaderCell listSlot="labeled" format="currency">
                                    After tax
                                </Table.HeaderCell>
                                <Table.HeaderCell listSlot="secondary">
                                    <Text accessibilityVisibility="exclusive">Actions</Text>
                                </Table.HeaderCell>
                            </Table.HeaderRow>
                            <Table.Body>
                                {incomes.map((income) => (
                                    <Table.Row
                                        key={income.id}
                                        onClick={locked && !income.pending ? undefined : () => onEdit(income)}
                                    >
                                        <Table.Cell>
                                            <span className="font-medium text-neutral-950">{income.name}</span>
                                            {/* Without a width of its own, it doesn't make the table wider than the card... */}
                                            {income.note && (
                                                <span
                                                    title={income.note}
                                                    className="block w-0 min-w-full truncate font-normal text-neutral-500"
                                                >
                                                    {income.note}
                                                </span>
                                            )}
                                        </Table.Cell>
                                        <Table.Cell>{formatDate(income.received_on)}</Table.Cell>
                                        <Table.Cell>
                                            {/* The row opens the income instead... */}
                                            {income.invoice ? (
                                                <span onClick={(event) => event.stopPropagation()}>
                                                    <Link href={`/invoices/${income.invoice.id}`}>
                                                        {income.invoice.number}
                                                    </Link>
                                                </span>
                                            ) : (
                                                <span className="text-neutral-500">—</span>
                                            )}
                                        </Table.Cell>
                                        <Table.Cell>
                                            {income.foreign_amount !== null && (
                                                <div className="flex flex-col items-start gap-0.5">
                                                    {income.pending ? (
                                                        <Badge tone="attention">Waiting for the bank</Badge>
                                                    ) : (
                                                        formatAmount(income.amount)
                                                    )}
                                                    <span className="text-xs font-normal text-neutral-500">
                                                        {formatMoney(
                                                            income.foreign_amount,
                                                            income.foreign_currency ?? 'EUR',
                                                        )}
                                                        {income.rate !== null && ` at ${formatRate(income.rate)}`}
                                                    </span>
                                                </div>
                                            )}
                                            {income.foreign_amount === null && formatAmount(income.amount)}
                                        </Table.Cell>
                                        <Table.Cell>{income.pending ? '—' : formatAmount(income.tax)}</Table.Cell>
                                        <Table.Cell>
                                            {income.pending ? '—' : formatAmount(income.amount - income.tax)}
                                        </Table.Cell>
                                        <Table.Cell>
                                            {/* A click on it reaches the row... */}
                                            {(!locked || income.pending) && (
                                                <div className="flex justify-end">
                                                    {income.foreign_amount !== null && (
                                                        <span onClick={(event) => event.stopPropagation()}>
                                                            <Button
                                                                variant="tertiary"
                                                                icon="check-circle"
                                                                onClick={() => onReceipt(income)}
                                                                accessibilityLabel={`Record what the bank credited for the income from ${income.name}`}
                                                            />
                                                        </span>
                                                    )}
                                                    <Button
                                                        variant="tertiary"
                                                        icon="edit"
                                                        accessibilityLabel={`Edit the income from ${income.name} on ${formatDate(income.received_on)}`}
                                                    />
                                                </div>
                                            )}
                                        </Table.Cell>
                                    </Table.Row>
                                ))}
                            </Table.Body>
                        </Table>
                    </CollapsibleMonthTable>
                )}
            </div>
        </Card>
    );
}
