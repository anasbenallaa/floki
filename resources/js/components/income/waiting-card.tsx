import { Badge, Button, Card } from '@xco-agency/corex-ui';

import { formatDate } from '@/lib/dates';
import type { Income } from '@/lib/income';
import { formatMoney } from '@/lib/money';

interface Props {
    incomes: Income[];
    onReceipt: (income: Income) => void;
}

/** Income in euros that the bank didn't credit yet. It isn't in any total until it says how many dirhams came in. */
export function WaitingCard({ incomes, onReceipt }: Props) {
    return (
        <Card heading="Waiting for the bank">
            <div className="flex flex-col gap-3 text-[13px] text-neutral-950">
                <p className="text-neutral-500">
                    These aren't in your revenue yet. Once the bank credits them, write the dirhams that arrived.
                </p>
                <ul className="flex flex-col divide-y divide-neutral-200">
                    {incomes.map((income) => (
                        <li key={income.id} className="flex items-center gap-3 py-2">
                            <div className="flex min-w-0 flex-1 flex-col">
                                <span className="truncate font-medium">{income.name}</span>
                                <span className="text-xs text-neutral-500">
                                    {income.invoice ? `Invoice ${income.invoice.number}, ` : ''}
                                    {formatDate(income.invoice?.issued_on ?? income.received_on)}
                                </span>
                            </div>
                            <Badge tone="attention">
                                {formatMoney(income.foreign_amount ?? 0, income.foreign_currency ?? 'EUR')}
                            </Badge>
                            <Button onClick={() => onReceipt(income)}>Record receipt</Button>
                        </li>
                    ))}
                </ul>
            </div>
        </Card>
    );
}
