import { Card } from '@xco-agency/corex-ui';

import { formatAmount, formatMoney, sum } from '@/lib/money';
import type { Ledger, Line } from '@/lib/transactions';

/** What the year brought in and cost by category, which is cash that came in and went out, in dollars. */
export function ProfitAndLossCard({ ledger }: { ledger: Ledger }) {
    const { revenue, expenses } = ledger.profitAndLoss;
    const totalRevenue = sum(revenue.map(({ amount }) => amount));
    const totalExpenses = sum(expenses.map(({ amount }) => amount));
    const drafts = ledger.entries.filter(({ is_draft }) => is_draft).length;

    return (
        <Card heading="Profit and loss">
            <dl className="flex flex-col gap-2 text-[13px] leading-5 text-neutral-600">
                <Lines lines={revenue} />
                <Amount label="Revenue" amount={totalRevenue} isTotal />
                <div className="flex flex-col gap-2 border-t border-neutral-200 pt-2">
                    <Lines lines={expenses} />
                    <Amount label="Expenses" amount={totalExpenses} isTotal />
                </div>
                <div className="flex flex-col gap-0.5 border-t border-neutral-200 pt-2">
                    <Amount label="Net profit" amount={totalRevenue - totalExpenses} isTotal />
                    <p className="text-right text-neutral-500 tabular-nums">≈ {formatMoney(ledger.profitMAD, 'MAD')}</p>
                </div>
            </dl>
            {drafts > 0 && (
                <p className="text-[13px] leading-5 text-neutral-500">
                    {drafts === 1 ? 'A draft isn’t' : `${drafts} drafts aren’t`} counted until the details are in.
                </p>
            )}
        </Card>
    );
}

/** What went between the company and its owner, which Form 5472 reports. */
export function OwnerCard({ lines }: { lines: Line[] }) {
    return (
        <Card heading="You and the company" tooltip="What Form 5472 reports between the company and its owner.">
            <dl className="flex flex-col gap-2 text-[13px] leading-5 text-neutral-600">
                <Lines lines={lines} />
            </dl>
            <p className="text-[13px] leading-5 text-neutral-500">
                What you put in has the expenses that you paid personally too.
            </p>
        </Card>
    );
}

function Lines({ lines }: { lines: Line[] }) {
    return lines.map(({ category, label, amount }) => <Amount key={category} label={label} amount={amount} />);
}

function Amount({ label, amount, isTotal = false }: { label: string; amount: number; isTotal?: boolean }) {
    return (
        <div className={`flex justify-between gap-3 ${isTotal ? 'font-semibold text-neutral-950' : ''}`}>
            <dt>{label}</dt>
            <dd className="text-neutral-950 tabular-nums">{formatAmount(amount)}</dd>
        </div>
    );
}
