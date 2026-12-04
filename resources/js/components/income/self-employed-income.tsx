import { router } from '@inertiajs/react';
import { Banner, Card, MetricCard, ProgressBar, useBreakpoints } from '@xco-agency/corex-ui';

import { MonthCard } from '@/components/income/month-card';
import { PaymentCard } from '@/components/income/payment-card';
import { formatDate, today } from '@/lib/dates';
import {
    type Books,
    formatMonths,
    type Income,
    incomeCurrency,
    monthlyRevenue,
    monthOf,
    monthsOf,
    type Quarter,
    statusOf,
} from '@/lib/income';
import { formatMoney, sum } from '@/lib/money';

interface Props {
    books: Books;
    year: number;
    onAdd: (day: string) => void;
    onEdit: (income: Income) => void;
}

/** What the activity in Morocco brings in, and what has to be paid for it every quarter. */
export function SelfEmployedIncome({ books, year, onAdd, onEdit }: Props) {
    const { quarters, entries, clientsAboveLimit } = books;
    const quarter = quarters[books.quarter - 1];
    const hasStarted = quarter.starts_on <= today();

    function select(number: number) {
        router.replace({
            url: `/income/self-employed/${year}?quarter=${number}`,
            props: (props) => ({ ...props, books: { ...books, quarter: number } }),
            preserveScroll: true,
            preserveState: true,
        });
    }

    return (
        <>
            {clientsAboveLimit.length > 0 && (
                <Banner
                    tone="warning"
                    heading={`More than ${formatMoney(books.clientLimit, incomeCurrency)} this year from ${new Intl.ListFormat('en').format(clientsAboveLimit)}`}
                >
                    A company in Morocco withholds 30% of what it pays you above that. The numbers here don't count it.
                </Banner>
            )}
            <div className="@container">
                <div className="grid items-start gap-4 @4xl:grid-cols-[minmax(0,1fr)_20rem]">
                    <div className="@container flex flex-col gap-4">
                        <QuarterCards quarters={quarters} entries={entries} selected={quarter} onSelect={select} />
                        {hasStarted ? (
                            monthsOf(quarter).map((month) => (
                                <MonthCard
                                    key={month}
                                    month={month}
                                    year={year}
                                    incomes={entries.filter((income) => monthOf(income) === month)}
                                    onAdd={onAdd}
                                    onEdit={onEdit}
                                />
                            ))
                        ) : (
                            <Card>
                                Q{quarter.number} starts on {formatDate(quarter.starts_on)}.
                            </Card>
                        )}
                    </div>
                    <div className="flex flex-col gap-4">
                        <PaymentCard key={quarter.number} quarter={quarter} year={year} />
                        <RevenueLimit books={books} />
                    </div>
                </div>
            </div>
        </>
    );
}

interface QuarterCardsProps {
    quarters: Quarter[];
    entries: Income[];
    selected: Quarter;
    onSelect: (number: number) => void;
}

function QuarterCards({ quarters, entries, selected, onSelect }: QuarterCardsProps) {
    const { smDown } = useBreakpoints();

    return (
        <div role="group" aria-label="Quarter" className="metrics grid grid-cols-2 gap-2 @min-[53rem]:grid-cols-4">
            {quarters.map((quarter) => {
                const { label, tone } = statusOf(quarter);

                return (
                    <div key={quarter.number} aria-current={quarter === selected || undefined}>
                        <MetricCard
                            title={smDown ? `Q${quarter.number}` : `Q${quarter.number} ${formatMonths(quarter)}`}
                            tooltip={
                                quarter.declaration
                                    ? `Declared on ${formatDate(quarter.declaration.declared_on)}`
                                    : `Declare by ${formatDate(quarter.due_on)}`
                            }
                            badge={{ value: label, tone }}
                            value={formatMoney(quarter.revenue, incomeCurrency)}
                            sparklineData={smDown ? undefined : monthlyRevenue(quarter, entries)}
                            pressed={quarter === selected}
                            onClick={() => onSelect(quarter.number)}
                        />
                    </div>
                );
            })}
        </div>
    );
}

function RevenueLimit({ books: { quarters, revenueLimit } }: { books: Books }) {
    const revenue = sum(quarters.map(({ revenue }) => revenue));
    const isAbove = revenue > revenueLimit;
    const of = `${formatMoney(revenue, incomeCurrency)} of ${formatMoney(revenueLimit, incomeCurrency)}`;

    return (
        <Card heading="Yearly limit">
            <div className="flex flex-col gap-2 text-[13px] leading-5 text-neutral-500">
                <p className="text-neutral-950 tabular-nums">{of}</p>
                <ProgressBar
                    value={Math.min(revenue, revenueLimit)}
                    max={revenueLimit}
                    tone={isAbove ? 'critical' : 'success'}
                    accessibilityLabel={`Revenue: ${of}`}
                />
                <p>
                    {isAbove
                        ? "The tax of 1% is only for revenue up to this limit. After two years in a row above it, you can't stay self-employed."
                        : 'The most that services can bring in while you are self-employed.'}
                </p>
            </div>
        </Card>
    );
}
