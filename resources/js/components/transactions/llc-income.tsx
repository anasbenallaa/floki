import { router } from '@inertiajs/react';
import { Banner, Card, Link } from '@xco-agency/corex-ui';

import { QuarterCards } from '@/components/income/quarter-cards';
import { BalancesCard } from '@/components/transactions/balances-card';
import { FilingsCard } from '@/components/transactions/filings-card';
import { MonthCard } from '@/components/transactions/month-card';
import { OwnerCard, ProfitAndLossCard } from '@/components/transactions/profit-and-loss-card';
import type { Rates } from '@/lib/accounts';
import { formatDate, today } from '@/lib/dates';
import { formatMoney } from '@/lib/money';
import {
    firstDayOf,
    incomeUrl,
    type Ledger,
    ledgerCurrency,
    monthsOfQuarter,
    quarterStatus,
    quarterTotals,
    type Transaction,
} from '@/lib/transactions';

interface Props {
    ledger: Ledger;
    year: number;
    rates?: Rates;
    onAdd: (day: string) => void;
    onEdit: (transaction: Transaction) => void;
}

/** The money of the company in the United States, with what it has to file. */
export function LLCIncome({ ledger, year, rates, onAdd, onEdit }: Props) {
    const months = monthsOfQuarter(ledger.quarter);
    const startsOn = firstDayOf(year, months[0]);

    function select(quarter: number) {
        router.replace({
            url: incomeUrl(year, quarter),
            props: (props) => ({ ...props, ledger: { ...ledger, quarter } }),
            preserveScroll: true,
            preserveState: true,
        });
    }

    return (
        <>
            {ledger.accounts.length === 0 && (
                <Banner tone="info" heading="The company has no accounts yet">
                    Add its banks and payment processors in <Link href="/settings/llc">LLC settings</Link>, to keep the
                    money that comes in and goes out of them.
                </Banner>
            )}
            <div className="@container">
                <div className="grid items-start gap-4 @4xl:grid-cols-[minmax(0,1fr)_20rem]">
                    <div className="@container flex flex-col gap-4">
                        <QuarterCards
                            cards={[1, 2, 3, 4].map((quarter) => {
                                const { revenue, profit } = quarterTotals(ledger, quarter);

                                return {
                                    badge: quarterStatus(ledger, quarter, year),
                                    tooltip: `Net profit ${formatMoney(profit, ledgerCurrency)}`,
                                    value: formatMoney(revenue, ledgerCurrency),
                                    sparkline: monthsOfQuarter(quarter)
                                        .filter((month) => firstDayOf(year, month) <= today())
                                        .map((month) => ledger.months[month].revenue),
                                };
                            })}
                            selected={ledger.quarter}
                            onSelect={select}
                        />
                        {startsOn <= today() ? (
                            months.map((month) => (
                                <MonthCard
                                    key={month}
                                    month={month}
                                    year={year}
                                    ledger={ledger}
                                    onAdd={onAdd}
                                    onEdit={onEdit}
                                />
                            ))
                        ) : (
                            <Card>
                                Q{ledger.quarter} starts on {formatDate(startsOn)}.
                            </Card>
                        )}
                    </div>
                    {/* Stays in view below the header while the months scroll, when the two sit side by side. The header
                        is taller on the widest screens, where it has the numbers of the year... */}
                    <div className="flex flex-col gap-4 @4xl:sticky @4xl:top-17 2xl:@4xl:top-22">
                        <FilingsCard filings={ledger.filings} formedOn={ledger.formedOn} />
                        <BalancesCard accounts={ledger.accounts} rates={rates} />
                        <ProfitAndLossCard ledger={ledger} />
                        <OwnerCard lines={ledger.owner} />
                    </div>
                </div>
            </div>
        </>
    );
}
