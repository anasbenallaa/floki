import { YearStats } from '@/components/stats/year-stats';
import { today } from '@/lib/dates';
import { months } from '@/lib/expenses';
import { type Ledger, ledgerCurrency, type Totals } from '@/lib/transactions';

export function LedgerStats({ ledger, year }: { ledger: Ledger; year: number }) {
    const isCurrent = today().startsWith(String(year));
    const lastMonth = isCurrent ? Number(today().slice(5, 7)) : 12;
    const { before } = ledger;

    const byMonth = (key: keyof Totals) => ({
        times: months.map((month) => month.slice(0, 3)),
        amounts: ledger.months.slice(0, lastMonth).map((totals) => totals[key]),
        before: before && { amounts: before.months.map((totals) => totals[key]), soFar: before.soFar[key] },
    });

    return (
        <YearStats
            stats={[
                {
                    label: 'Revenue',
                    heading: 'Revenue by month',
                    description: 'What clients and others paid the company',
                    ...byMonth('revenue'),
                },
                {
                    label: 'Expenses',
                    heading: 'Expenses by month',
                    description: 'What the company paid for, with the fees of its accounts',
                    isNeutral: true,
                    ...byMonth('expenses'),
                },
                {
                    label: 'Net profit',
                    heading: 'Net profit by month',
                    description: 'What the expenses leave of the revenue',
                    ...byMonth('profit'),
                },
                {
                    label: 'Withdrawals',
                    heading: 'Withdrawals by month',
                    description: 'What you took out of the company',
                    isNeutral: true,
                    ...byMonth('withdrawals'),
                },
            ]}
            year={year}
            isCurrent={isCurrent}
            currency={ledgerCurrency}
        />
    );
}
