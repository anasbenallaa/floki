import { YearStats } from '@/components/stats/year-stats';
import { today } from '@/lib/dates';
import { months } from '@/lib/expenses';
import { type Books, incomeCurrency, monthOf } from '@/lib/income';
import { sum } from '@/lib/money';

export function IncomeStats({ books: { quarters, entries, before }, year }: { books: Books; year: number }) {
    const isCurrent = today().startsWith(String(year));
    const started = quarters.filter(({ starts_on }) => starts_on <= today());
    const lastMonth = isCurrent ? Number(today().slice(5, 7)) : 12;

    const byMonth = {
        times: months.map((month) => month.slice(0, 3)),
        amounts: months
            .slice(0, lastMonth)
            .map((_, month) => sum(entries.filter((income) => monthOf(income) === month).map(({ amount }) => amount))),
        before: before && { amounts: before.months, soFar: sum(before.soFar.map(({ revenue }) => revenue)) },
    };

    const byQuarter = (key: 'tax' | 'cnss' | 'profit') => ({
        times: quarters.map(({ number }) => `Q${number}`),
        amounts: started.map((quarter) => quarter[key]),
        before: before && {
            amounts: before.quarters.map((quarter) => quarter[key]),
            soFar: sum(before.soFar.map((quarter) => quarter[key])),
        },
    });

    return (
        <YearStats
            stats={[
                {
                    label: 'Revenue',
                    heading: 'Revenue by month',
                    description: 'All that clients paid',
                    ...byMonth,
                },
                {
                    label: 'Tax (1%)',
                    heading: 'Tax by quarter',
                    description: 'What the state gets of the revenue',
                    isNeutral: true,
                    ...byQuarter('tax'),
                },
                {
                    label: 'CNSS',
                    heading: 'CNSS by quarter',
                    description: 'A fixed amount for every quarter with revenue, which goes by its tax',
                    isNeutral: true,
                    ...byQuarter('cnss'),
                },
                {
                    label: 'Profit',
                    heading: 'Profit by quarter',
                    description: 'What tax, CNSS and declaration fees leave of the revenue',
                    ...byQuarter('profit'),
                },
            ]}
            year={year}
            isCurrent={isCurrent}
            currency={incomeCurrency}
        />
    );
}
