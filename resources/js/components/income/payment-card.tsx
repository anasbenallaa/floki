import { Banner, Button, Card, Icon, InlineStack, Link } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { DeclarationDialog } from '@/components/income/declaration-dialog';
import { formatDate, today } from '@/lib/dates';
import { incomeCurrency, papers, paperUrl, type Quarter } from '@/lib/income';
import { formatAmount, formatMoney } from '@/lib/money';

/** What has to be paid for a quarter, and whether it's declared. */
export function PaymentCard({ quarter, year }: { quarter: Quarter; year: number }) {
    const [dialog, setDialog] = useState({ open: false, key: 0 });
    const { number, revenue, tax, cnss, fee, due, profit, ends_on, due_on, declaration } = quarter;
    const hasEnded = ends_on < today();

    return (
        <Card heading={`To pay for Q${number}`}>
            <dl className="flex flex-col gap-2 text-[13px] leading-5 text-neutral-600">
                <Amount label="Tax (1%)" amount={tax} />
                <Amount label="CNSS" amount={cnss} />
                <Amount label="Declaration fee" amount={fee} />
                <div className="flex flex-col gap-2 border-t border-neutral-200 pt-2 font-semibold text-neutral-950">
                    <Amount label="Total to pay" amount={due} />
                </div>
                <div className="flex flex-col gap-2 border-t border-neutral-200 pt-2">
                    <Amount label="Revenue" amount={revenue} />
                    <Amount label="Profit" amount={profit} />
                </div>
            </dl>
            {declaration && declaration.revenue !== revenue && (
                <Banner tone="warning">
                    You declared {formatMoney(declaration.revenue, incomeCurrency)}, but the revenue has changed since.
                </Banner>
            )}
            <p className="text-[13px] leading-5 text-neutral-500">
                {declaration
                    ? `Declared on ${formatDate(declaration.declared_on)}.`
                    : revenue > 0
                      ? `Declare and pay by ${formatDate(due_on)}.`
                      : `Declare by ${formatDate(due_on)}, even without revenue.`}
            </p>
            {declaration && (
                <ul className="flex flex-col gap-1.5 text-[13px] leading-5">
                    {papers.map((paper) => (
                        <li key={paper.field} className="flex items-center gap-2">
                            <Icon type="file" tone={declaration[paper.column] ? 'auto' : 'neutral'} />
                            {declaration[paper.column] ? (
                                <Link href={paperUrl(year, number, paper)} target="_blank">
                                    {paper.label}
                                </Link>
                            ) : (
                                <span className="text-neutral-500">No {paper.label.toLowerCase()} yet</span>
                            )}
                        </li>
                    ))}
                </ul>
            )}
            {hasEnded && (
                <InlineStack>
                    <Button onClick={() => setDialog({ open: true, key: dialog.key + 1 })}>
                        {declaration ? 'Change declaration' : 'Mark as declared'}
                    </Button>
                </InlineStack>
            )}
            <DeclarationDialog
                key={dialog.key}
                quarter={quarter}
                year={year}
                open={dialog.open}
                onClose={() => setDialog({ ...dialog, open: false })}
            />
        </Card>
    );
}

function Amount({ label, amount }: { label: string; amount: number }) {
    return (
        <div className="flex justify-between gap-3">
            <dt>{label}</dt>
            <dd className="text-neutral-950 tabular-nums">{formatAmount(amount)}</dd>
        </div>
    );
}
