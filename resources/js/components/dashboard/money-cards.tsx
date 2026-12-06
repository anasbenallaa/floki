import { memo } from 'react';

import { CardFrame, CardLoading, CardNote } from '@/components/dashboard/card-grid';
import { ColumnChart } from '@/components/dashboard/column-chart';
import { RankedBars } from '@/components/dashboard/ranked-bars';
import { StatChart } from '@/components/stats/stat-chart';
import { YearStats } from '@/components/stats/year-stats';
import {
    type Expenses,
    expenseTotals,
    type Income,
    largestFirst,
    type Ledger,
    type Months,
    startedMonths,
    type YearBefore,
} from '@/lib/dashboard';
import { type LineType, months, totals } from '@/lib/expenses';
import { incomeCurrency } from '@/lib/income';
import { currencies } from '@/lib/invoices/invoice';
import { formatMoney, formatShortMoney, sum } from '@/lib/money';
import { changeOf, formatChange, type Stat } from '@/lib/stats';

const times = months.map((month) => month.slice(0, 3));

// Revenue is blue on every card, like on the income page, and expenses are orange...
const revenueColor = 'bg-sky-500';
const expenseColor = 'bg-[#f47230]';

/** The year so far of the user, who sees "now" in their own time zone. */
function thisYear() {
    const now = new Date();

    return { now, year: now.getFullYear() };
}

function toBefore(before: YearBefore | null): Stat['before'] {
    return before && { amounts: before.months, soFar: before.soFar };
}

function hasAmounts(...amounts: Months[]) {
    return amounts.some((months) => months.some((amount) => amount !== 0));
}

/** The number a card is about, with how it changed since the same time last year. */
function Figure({
    amount,
    currency,
    change,
    note,
}: {
    amount: number;
    currency: string;
    change?: number | null;
    note: string;
}) {
    const changeColor = !change ? 'text-neutral-500' : change > 0 ? 'text-green-700' : 'text-red-800';

    return (
        <p className="flex flex-wrap items-baseline gap-x-2 text-[22px] leading-7 font-semibold tracking-tight text-neutral-950">
            {formatMoney(amount, currency)}
            {change !== undefined && change !== null && (
                <span className={`text-[13px] leading-5 font-medium tracking-normal ${changeColor}`}>
                    {formatChange(change)}
                </span>
            )}
            <span className="text-[13px] leading-5 font-normal tracking-normal text-neutral-500">{note}</span>
        </p>
    );
}

export const OverviewCard = memo(function OverviewCard(props: {
    income?: Income;
    expenses?: Expenses;
    ledger?: Ledger;
}) {
    const { now, year } = thisYear();
    const { income, expenses, ledger } = props;
    const description = `Self-employed and LLC, ${year} so far`;

    if (!income || !expenses || !ledger) {
        return (
            <CardFrame id="overview" description={description} plain>
                <div aria-hidden className="mx-auto h-12 max-w-xl animate-pulse rounded-lg bg-neutral-100" />
            </CardFrame>
        );
    }

    const spent = expenseTotals(expenses);
    const leftOver = income.months.map((amount, month) => amount - spent[month]);
    const leftOverBefore =
        income.before && expenses.before
            ? {
                  amounts: income.before.months.map((amount, month) => amount - expenses.before!.months[month]),
                  soFar: income.before.soFar - expenses.before.soFar,
              }
            : null;

    return (
        <CardFrame id="overview" description={description} plain>
            {/* As wide as the numbers, in the center... */}
            <div className="flex justify-center">
                <div className="@max-4xl:w-full">
                    <YearStats
                        stats={[
                            {
                                label: 'Revenue',
                                heading: 'Revenue by month',
                                description: 'All that clients paid you as self-employed',
                                times,
                                amounts: startedMonths(income.months, now),
                                before: toBefore(income.before),
                            },
                            {
                                label: 'Expenses',
                                heading: 'Expenses by month',
                                description: 'The lines of your expenses, with what loans add',
                                isNeutral: true,
                                times,
                                amounts: startedMonths(spent, now),
                                before: toBefore(expenses.before),
                            },
                            {
                                label: 'Left over',
                                heading: 'Left over by month',
                                description: 'What the expenses leave of the revenue',
                                times,
                                amounts: startedMonths(leftOver, now),
                                before: leftOverBefore,
                            },
                            {
                                label: 'LLC profit',
                                heading: 'LLC profit by month',
                                description: "In dirhams, at the rate of each transaction's day",
                                times,
                                amounts: startedMonths(ledger.profitMAD, now),
                                before: toBefore(ledger.beforeMAD),
                            },
                        ]}
                        year={year}
                        isCurrent
                        currency={incomeCurrency}
                    />
                </div>
            </div>
        </CardFrame>
    );
});

export const IncomeCard = memo(function IncomeCard({ income }: { income?: Income }) {
    const { now, year } = thisYear();
    const description = `Self-employed, ${year} by month`;

    if (!income) {
        return (
            <CardFrame id="income" description={description} href="/income">
                <CardLoading />
            </CardFrame>
        );
    }

    const stat: Stat = {
        label: 'Revenue',
        heading: 'Revenue by month',
        description: 'All that clients paid',
        times,
        amounts: startedMonths(income.months, now),
        before: toBefore(income.before),
    };

    return (
        <CardFrame id="income" description={description} href="/income">
            <Figure
                amount={sum(stat.amounts)}
                currency={incomeCurrency}
                change={changeOf(stat)}
                note={stat.before ? `on the same time in ${year - 1}` : 'so far'}
            />
            <StatChart stat={stat} year={year} isCurrent currency={incomeCurrency} />
            <ul aria-hidden className="flex justify-center gap-5 text-[12px] leading-4 text-neutral-600">
                <li className="flex items-center gap-2">
                    <span className="size-2 rounded-full bg-sky-500" />
                    {year} so far
                </li>
                {stat.before && (
                    <li className="flex items-center gap-2">
                        <span className="size-2 rounded-full bg-sky-300" />
                        {year - 1}
                    </li>
                )}
            </ul>
        </CardFrame>
    );
});

export const ClientsCard = memo(function ClientsCard({ income }: { income?: Income }) {
    const { year } = thisYear();
    const description = `Self-employed revenue in ${year}`;

    return (
        <CardFrame id="clients" description={description} href="/clients">
            {!income ? (
                <CardLoading />
            ) : income.clients.length === 0 ? (
                <CardNote>No client has paid you yet this year.</CardNote>
            ) : (
                <RankedBars
                    label={`Clients by what they paid in ${year}`}
                    parts={largestFirst(income.clients, 6)}
                    currency={incomeCurrency}
                    color={revenueColor}
                />
            )}
        </CardFrame>
    );
});

export const CashFlowCard = memo(function CashFlowCard(props: { income?: Income; expenses?: Expenses }) {
    const { now, year } = thisYear();
    const { income, expenses } = props;
    const description = `Self-employed, ${year} by month`;

    if (!income || !expenses) {
        return (
            <CardFrame id="cashflow" description={description}>
                <CardLoading />
            </CardFrame>
        );
    }

    const revenue = startedMonths(income.months, now);
    const spent = startedMonths(expenseTotals(expenses), now);

    return (
        <CardFrame id="cashflow" description={description}>
            <Figure amount={sum(revenue) - sum(spent)} currency={incomeCurrency} note="left over so far" />
            <ColumnChart
                label={`Revenue and expenses by month in ${year}`}
                times={times.slice(0, revenue.length)}
                series={[
                    { name: 'Revenue', color: revenueColor, amounts: revenue },
                    { name: 'Expenses', color: expenseColor, amounts: spent },
                ]}
                currency={incomeCurrency}
            />
        </CardFrame>
    );
});

export const ExpensesCard = memo(function ExpensesCard({ expenses }: { expenses?: Expenses }) {
    const { now, year } = thisYear();
    const description = `Self-employed, ${year} with the months still planned`;
    const href = `/expenses/self-employed/${year}`;

    if (!expenses) {
        return (
            <CardFrame id="expenses" description={description} href={href}>
                <CardLoading />
            </CardFrame>
        );
    }

    const ofType = (type: LineType) => totals(expenses.lines.filter((line) => line.type === type));
    const series = [
        { name: 'Fixed', color: 'bg-[#6a4ce2]', amounts: ofType('fixed') },
        { name: 'Variable', color: expenseColor, amounts: ofType('variable') },
        { name: 'Loans', color: 'bg-[#00b894]', amounts: expenses.loans },
    ].filter(({ name, amounts }) => name !== 'Loans' || hasAmounts(amounts));
    const total = expenseTotals(expenses);

    if (!hasAmounts(total)) {
        return (
            <CardFrame id="expenses" description={description} href={href}>
                <CardNote>No expenses for {year} yet. Add the lines of your budget on the expenses page.</CardNote>
            </CardFrame>
        );
    }

    return (
        <CardFrame id="expenses" description={description} href={href}>
            <Figure
                amount={sum(startedMonths(total, now))}
                currency={incomeCurrency}
                note={`so far, of ${formatShortMoney(sum(total), incomeCurrency)} for the year`}
            />
            <ColumnChart
                label={`Expenses by month in ${year}`}
                times={times}
                series={series}
                isStacked
                currency={incomeCurrency}
                plannedFrom={now.getMonth() + 1}
            />
        </CardFrame>
    );
});

export const SpendingCard = memo(function SpendingCard({ expenses }: { expenses?: Expenses }) {
    const { now, year } = thisYear();
    const description = `Self-employed, ${year} so far`;

    if (!expenses) {
        return (
            <CardFrame id="spending" description={description} href={`/expenses/self-employed/${year}`}>
                <CardLoading />
            </CardFrame>
        );
    }

    const parts = largestFirst(
        [...expenses.lines, { name: 'Loans', amounts: expenses.loans }].map(({ name, amounts }) => ({
            name,
            amount: sum(startedMonths(amounts, now)),
        })),
        6,
    );

    return (
        <CardFrame id="spending" description={description} href={`/expenses/self-employed/${year}`}>
            {parts.length === 0 ? (
                <CardNote>Nothing spent yet this year.</CardNote>
            ) : (
                <RankedBars
                    label={`Expenses by what they came to in ${year}`}
                    parts={parts}
                    currency={incomeCurrency}
                    color={expenseColor}
                />
            )}
        </CardFrame>
    );
});

export const LLCCard = memo(function LLCCard({ ledger }: { ledger?: Ledger }) {
    const { now, year } = thisYear();
    const currency = currencies.llc;
    const description = `Revenue and expenses, ${year} by month`;
    const href = `/income/llc/${year}`;

    if (!ledger) {
        return (
            <CardFrame id="llc" description={description} href={href}>
                <CardLoading />
            </CardFrame>
        );
    }

    const revenue = startedMonths(ledger.revenue, now);
    const spent = startedMonths(ledger.expenses, now);
    const profit: Stat = {
        label: 'Profit',
        heading: 'Profit',
        description: '',
        times,
        amounts: revenue.map((amount, month) => amount - spent[month]),
        before: toBefore(ledger.before),
    };

    if (!hasAmounts(revenue, spent) && !ledger.before) {
        return (
            <CardFrame id="llc" description={description} href={href}>
                <CardNote>No transactions of the LLC yet. They show up here once you add them to its income.</CardNote>
            </CardFrame>
        );
    }

    return (
        <CardFrame id="llc" description={description} href={href}>
            <Figure
                amount={sum(profit.amounts)}
                currency={currency}
                change={changeOf(profit)}
                note={profit.before ? `profit, on the same time in ${year - 1}` : 'profit so far'}
            />
            <ColumnChart
                label={`LLC revenue and expenses by month in ${year}`}
                times={times.slice(0, revenue.length)}
                series={[
                    { name: 'Revenue', color: revenueColor, amounts: revenue },
                    { name: 'Expenses', color: expenseColor, amounts: spent },
                ]}
                currency={currency}
            />
        </CardFrame>
    );
});
