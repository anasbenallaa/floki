import { router } from '@inertiajs/react';
import { Badge, Banner, Card, ProgressBar, Selectable } from '@xco-agency/corex-ui';

import { MonthCard } from '@/components/income/month-card';
import { PaymentCard } from '@/components/income/payment-card';
import { formatDate, today } from '@/lib/dates';
import {
    type Books,
    formatMonths,
    type Income,
    incomeCurrency,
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
                        <QuarterCards quarters={quarters} selected={quarter} onSelect={select} />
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
    selected: Quarter;
    onSelect: (number: number) => void;
}

function QuarterCards({ quarters, selected, onSelect }: QuarterCardsProps) {
    return (
        <Selectable.Group
            accessibilityLabel="Quarter"
            value={[String(selected.number)]}
            onChange={([number]) => onSelect(Number(number ?? selected.number))}
        >
            <div className="grid grid-cols-2 gap-2 @min-[53rem]:grid-cols-4">
                {quarters.map((quarter) => {
                    const status = statusOf(quarter);

                    return (
                        <Selectable
                            key={quarter.number}
                            value={String(quarter.number)}
                            accessibilityLabel={`Q${quarter.number}, ${status.label}`}
                            borderRadius="large"
                        >
                            <div className="flex h-full flex-col gap-2 rounded-2xl p-4 text-[13px] leading-5 ring-1 ring-neutral-200 ring-inset">
                                <div className="flex flex-wrap items-center justify-between gap-x-1.5 gap-y-1">
                                    <span>
                                        <span className="font-semibold text-neutral-950">Q{quarter.number}</span>{' '}
                                        <span className="text-neutral-500">{formatMonths(quarter)}</span>
                                    </span>
                                    <Badge tone={status.tone}>{status.label}</Badge>
                                </div>
                                <div>
                                    <p className="text-[16px] leading-6 font-semibold text-neutral-950 tabular-nums">
                                        {formatMoney(quarter.revenue, incomeCurrency)}
                                    </p>
                                    <p className="text-neutral-500">
                                        {quarter.declaration
                                            ? `Declared on ${formatDate(quarter.declaration.declared_on)}`
                                            : `Declare by ${formatDate(quarter.due_on)}`}
                                    </p>
                                </div>
                            </div>
                        </Selectable>
                    );
                })}
            </div>
        </Selectable.Group>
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
