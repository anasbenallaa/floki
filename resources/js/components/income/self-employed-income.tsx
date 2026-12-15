import { router } from '@inertiajs/react';
import { Banner, Card, ProgressBar } from '@xco-agency/corex-ui';

import { MonthCard } from '@/components/income/month-card';
import { PaymentCard } from '@/components/income/payment-card';
import { WaitingCard } from '@/components/income/waiting-card';
import { QuarterCards } from '@/components/income/quarter-cards';
import { formatDate, today } from '@/lib/dates';
import { type Books, type Income, incomeCurrency, monthlyRevenue, monthOf, monthsOf, statusOf } from '@/lib/income';
import { formatMoney, sum } from '@/lib/money';

interface Props {
    books: Books;
    year: number;
    onAdd: (day: string) => void;
    onEdit: (income: Income) => void;
    onReceipt: (income: Income) => void;
}

/** What the activity in Morocco brings in, and what has to be paid for it every quarter. */
export function SelfEmployedIncome({ books, year, onAdd, onEdit, onReceipt }: Props) {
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
                        {books.waiting.length > 0 && <WaitingCard incomes={books.waiting} onReceipt={onReceipt} />}
                        <QuarterCards
                            cards={quarters.map((quarter) => ({
                                badge: statusOf(quarter),
                                tooltip: quarter.declaration
                                    ? `Declared on ${formatDate(quarter.declaration.declared_on)}`
                                    : `Declare by ${formatDate(quarter.due_on)}`,
                                value: formatMoney(quarter.revenue, incomeCurrency),
                                sparkline: monthlyRevenue(quarter, entries),
                            }))}
                            selected={quarter.number}
                            onSelect={select}
                        />
                        {hasStarted ? (
                            monthsOf(quarter).map((month) => (
                                <MonthCard
                                    key={month}
                                    month={month}
                                    year={year}
                                    incomes={entries.filter((income) => monthOf(income) === month)}
                                    locked={quarter.declaration != null}
                                    onAdd={onAdd}
                                    onEdit={onEdit}
                                    onReceipt={onReceipt}
                                />
                            ))
                        ) : (
                            <Card>
                                Q{quarter.number} starts on {formatDate(quarter.starts_on)}.
                            </Card>
                        )}
                    </div>
                    {/* Stays in view below the header while the months scroll, when the two sit side by side... */}
                    <div className="flex flex-col gap-4 @4xl:sticky @4xl:top-17">
                        <PaymentCard key={quarter.number} quarter={quarter} year={year} />
                        <RevenueLimit books={books} />
                    </div>
                </div>
            </div>
        </>
    );
}

function RevenueLimit({ books: { quarters, revenueLimit } }: { books: Books }) {
    const revenue = sum(quarters.map(({ revenue }) => revenue));
    const isAbove = revenue > revenueLimit;
    const of = `${formatMoney(revenue, incomeCurrency)} of ${formatMoney(revenueLimit, incomeCurrency)}`;

    return (
        <Card heading="Yearly limit">
            <div className="flex flex-col gap-1.5 text-xs leading-4 text-neutral-500">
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
