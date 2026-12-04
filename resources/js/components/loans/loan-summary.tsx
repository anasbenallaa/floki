import { MetricCard } from '@xco-agency/corex-ui';

import { type Loan, loanCurrency, loanLabels, type LoanType, paidOf } from '@/lib/loans';
import { formatMoney, sum } from '@/lib/money';

interface Props {
    loans: Loan[];
    type: LoanType;
}

export function LoanSummary({ loans, type }: Props) {
    const labels = loanLabels[type];
    const amount = sum(loans.map(({ amount }) => amount));
    const paid = sum(loans.map(paidOf));

    return (
        <div className="metrics grid grid-cols-2 gap-3 sm:grid-cols-3">
            {Object.entries({ [labels.amount]: amount, [labels.paid]: paid, [labels.left]: amount - paid }).map(
                ([title, amount]) => (
                    <div key={title} className="max-sm:last:col-span-2">
                        <MetricCard title={title} value={formatMoney(amount, loanCurrency)} />
                    </div>
                ),
            )}
        </div>
    );
}
