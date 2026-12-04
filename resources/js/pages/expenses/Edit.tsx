import { router, useForm } from '@inertiajs/react';
import { Button, Card, EmptyState, MetricCard, Segment } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { ExpenseTable } from '@/components/expenses/expense-table';
import { LineDialog } from '@/components/expenses/line-dialog';
import { Page } from '@/components/page';
import { useSaveBar } from '@/components/save-bar';
import { UnsavedChanges } from '@/components/unsaved-changes';
import { type Line, type LineType, months, startYear, totals } from '@/lib/expenses';
import { currencies, type OrganizationType } from '@/lib/invoices/invoice';
import type { LoanType } from '@/lib/loans';
import { formatMoney, sum } from '@/lib/money';

const organizations: { value: OrganizationType; label: string }[] = [
    { value: 'self-employed', label: 'Self-employed' },
    { value: 'llc', label: 'LLC' },
];

interface Props {
    organization: OrganizationType;
    year: number;
    firstYear: number;
    lastYear: number;
    /** The sheet of the year, or of the last one before it that isn't empty. */
    latest: { year: number; lines: Line[] } | null;
    /** What credits and debts add to the months, in cents. They're personal, so the LLC has none. */
    loans?: Record<LoanType, number[]>;
}

export default function Expenses({ organization, year, firstYear, lastYear, latest, loans }: Props) {
    const form = useForm({ lines: latest?.year === year ? latest.lines : [] });
    const [dialog, setDialog] = useState<{ of: Line | LineType; open: boolean; key: number }>({
        of: 'fixed',
        open: false,
        key: 0,
    });
    const [startsEmpty, setStartsEmpty] = useState(false);
    const { lines } = form.data;
    const today = new Date();
    const currentMonth = year === today.getFullYear() ? today.getMonth() : undefined;
    const startedMonths = currentMonth === undefined ? (year < today.getFullYear() ? 12 : 0) : currentMonth + 1;
    const currency = currencies[organization];
    const urlOf = (organization: OrganizationType, year: number) => `/expenses/${organization}/${year}`;

    useSaveBar(
        form.isDirty
            ? {
                  saving: form.processing,
                  onSave: () => form.put(urlOf(organization, year), { preserveScroll: true }),
                  onDiscard: () => form.resetAndClearErrors(),
              }
            : null,
    );

    function open(of: Line | LineType) {
        setDialog({ of, open: true, key: dialog.key + 1 });
    }

    function close() {
        setDialog({ ...dialog, open: false });
    }

    function save(line: Line) {
        const isNew = lines.every(({ id }) => id !== line.id);

        form.setData('lines', isNew ? [...lines, line] : lines.map((old) => (old.id === line.id ? line : old)));
        close();
    }

    return (
        <Page
            heading="Expenses"
            inlineSize="large"
            primaryAction={{ label: 'Add expense', onClick: () => open('fixed') }}
        >
            {/* Large pages have room for a scrollbar on the right, which other ones are already next to... */}
            <div className="flex flex-col gap-4 max-md:pt-2 md:pr-3">
                <div className="flex items-center justify-between gap-3 max-sm:flex-col max-sm:items-stretch">
                    <Segment
                        accessibilityLabel="Organization"
                        options={organizations}
                        value={organization}
                        onChange={(organization) => router.visit(urlOf(organization, year))}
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
                            onClick={() => router.visit(urlOf(organization, year - 1))}
                        />
                        {year}
                        <Button
                            variant="tertiary"
                            icon="chevron-right"
                            accessibilityLabel={String(year + 1)}
                            disabled={year === lastYear}
                            onClick={() => router.visit(urlOf(organization, year + 1))}
                        />
                    </nav>
                </div>
                {lines.length === 0 && latest && latest.year !== year && !startsEmpty ? (
                    <Card>
                        <EmptyState
                            heading={`Start ${year} with the lines of ${latest.year}?`}
                            action={{
                                content: `Copy from ${latest.year}`,
                                onAction: () => form.setData('lines', startYear(latest.lines)),
                            }}
                            secondaryAction={{ content: 'Start empty', onAction: () => setStartsEmpty(true) }}
                        >
                            Amounts that repeat are filled in, and the others start empty. You can change everything
                            before you save.
                        </EmptyState>
                    </Card>
                ) : (
                    <>
                        <Summary lines={lines} loans={loans} currency={currency} startedMonths={startedMonths} />
                        <Card padding="none">
                            <ExpenseTable
                                lines={lines}
                                loans={loans}
                                currentMonth={currentMonth}
                                startedMonths={startedMonths}
                                onChange={(lines) => form.setData('lines', lines)}
                                onAdd={open}
                                onEdit={open}
                            />
                        </Card>
                    </>
                )}
            </div>
            <LineDialog
                key={dialog.key}
                of={dialog.of}
                open={dialog.open}
                currency={currency}
                currentMonth={currentMonth}
                onSave={save}
                onDelete={({ id }) => {
                    form.setData(
                        'lines',
                        lines.filter((line) => line.id !== id),
                    );
                    close();
                }}
                onClose={close}
            />
            <UnsavedChanges of="these expenses" changed={form.isDirty} />
        </Page>
    );
}

interface SummaryProps {
    lines: Line[];
    loans?: Record<LoanType, number[]>;
    currency: string;
    startedMonths: number;
}

/** Leaves out the months that are only planned, unless all of them are. */
function Summary({ lines, loans, currency, startedMonths }: SummaryProps) {
    const soFar = startedMonths > 0 && startedMonths < 12 ? ' so far' : '';
    const loanLines = Object.values(loans ?? {}).map((amounts) => ({ amounts }));
    const groups = {
        'Fixed expenses': lines.filter(({ type }) => type === 'fixed'),
        'Variable expenses': lines.filter(({ type }) => type === 'variable'),
        ...(loans && { 'Credits and debts': loanLines }),
        'Total expenses': [...lines, ...loanLines],
    };

    return (
        <div className="metrics grid grid-cols-2 gap-3 max-xl:[&_svg]:hidden! lg:auto-cols-fr lg:grid-flow-col lg:grid-cols-none">
            {Object.entries(groups).map(([title, lines]) => {
                const amounts = totals(lines).slice(0, startedMonths || 12);

                return (
                    <div key={title} className="max-lg:last:odd:col-span-2">
                        <MetricCard
                            title={title + soFar}
                            tooltip={`January to ${months[amounts.length - 1]}`}
                            value={formatMoney(sum(amounts), currency)}
                            sparklineData={amounts}
                        />
                    </div>
                );
            })}
        </div>
    );
}
