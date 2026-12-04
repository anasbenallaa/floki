import { router } from '@inertiajs/react';
import { Badge, Button, Card, EmptyState, Link, ProgressBar, Segment, Table, Text } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { AddLoan } from '@/components/loans/add-loan';
import { AddPayment } from '@/components/loans/add-payment';
import { LoanSummary } from '@/components/loans/loan-summary';
import { Page } from '@/components/page';
import { formatDate, today } from '@/lib/dates';
import { leftOf, type Loan, loanLabels, type LoanType, loansUrl, loanTypes, paidOf } from '@/lib/loans';
import { formatAmount } from '@/lib/money';

interface Props {
    type: LoanType;
    loans: Loan[];
}

export default function Loans({ type, loans }: Props) {
    const [adding, setAdding] = useState(false);
    const [paying, setPaying] = useState<{ loan?: Loan; open: boolean; key: number }>({ open: false, key: 0 });
    const { item } = loanLabels[type];
    const open = loans.filter((loan) => leftOf(loan) > 0);
    const paidBack = loans.filter((loan) => leftOf(loan) === 0);

    return (
        <Page heading="Credits and debts" primaryAction={{ label: `Add ${item}`, onClick: () => setAdding(true) }}>
            <div className="flex flex-col gap-4">
                <div className="flex max-sm:flex-col">
                    <Segment
                        accessibilityLabel="Type"
                        options={loanTypes.map((type) => ({ value: type, label: loanLabels[type].list }))}
                        value={type}
                        onChange={(type) => router.visit(loansUrl(type))}
                    />
                </div>
                <LoanSummary loans={loans} type={type} />
                <Card padding={loans.length === 0 ? undefined : 'none'}>
                    {loans.length === 0 ? (
                        <EmptyState heading={`No ${item}s yet`}>
                            {type === 'lent'
                                ? 'Add the money you lent, and every payment you get back.'
                                : 'Add the money you borrowed, and every payment you make.'}{' '}
                            Your self-employed expenses count all of it by themselves.
                        </EmptyState>
                    ) : (
                        <LoanTable
                            loans={[...open, ...paidBack]}
                            type={type}
                            onPay={(loan) => setPaying({ loan, open: true, key: paying.key + 1 })}
                        />
                    )}
                </Card>
            </div>
            <AddLoan type={type} open={adding} onClose={() => setAdding(false)} />
            {paying.loan && (
                <AddPayment
                    key={paying.key}
                    loan={paying.loan}
                    open={paying.open}
                    onClose={() => setPaying({ ...paying, open: false })}
                />
            )}
        </Page>
    );
}

interface TableProps {
    loans: Loan[];
    type: LoanType;
    onPay: (loan: Loan) => void;
}

function LoanTable({ loans, type, onPay }: TableProps) {
    const labels = loanLabels[type];

    return (
        <Table>
            <Table.HeaderRow>
                <Table.HeaderCell listSlot="primary">{labels.name}</Table.HeaderCell>
                <Table.HeaderCell listSlot="labeled">{labels.date}</Table.HeaderCell>
                <Table.HeaderCell listSlot="labeled">Due on</Table.HeaderCell>
                <Table.HeaderCell listSlot="labeled">{labels.paid}</Table.HeaderCell>
                <Table.HeaderCell listSlot="labeled" format="currency">
                    Left
                </Table.HeaderCell>
                <Table.HeaderCell listSlot="secondary">
                    <Text accessibilityVisibility="exclusive">Actions</Text>
                </Table.HeaderCell>
            </Table.HeaderRow>
            <Table.Body>
                {loans.map((loan) => {
                    const left = leftOf(loan);
                    const paid = `${formatAmount(paidOf(loan))} of ${formatAmount(loan.amount)}`;

                    return (
                        <Table.Row key={loan.id} clickDelegate={`loan-${loan.id}`}>
                            <Table.Cell>
                                <Link id={`loan-${loan.id}`} href={`/loans/${loan.id}`}>
                                    <span className="font-medium text-neutral-950">{loan.name}</span>
                                </Link>
                            </Table.Cell>
                            <Table.Cell>{formatDate(loan.date)}</Table.Cell>
                            <Table.Cell>
                                <DueDate
                                    date={loan.due_on}
                                    isLate={left > 0 && !!loan.due_on && loan.due_on < today()}
                                />
                            </Table.Cell>
                            <Table.Cell>
                                <div className="flex min-w-32 flex-col gap-1 whitespace-nowrap tabular-nums">
                                    {paid}
                                    <ProgressBar
                                        value={paidOf(loan)}
                                        max={loan.amount}
                                        tone="success"
                                        accessibilityLabel={`${labels.paid}: ${paid}`}
                                    />
                                </div>
                            </Table.Cell>
                            <Table.Cell>
                                <span className="font-semibold text-neutral-950">{formatAmount(left)}</span>
                            </Table.Cell>
                            <Table.Cell>
                                <div className="flex justify-end">
                                    {left > 0 ? (
                                        <Button
                                            accessibilityLabel={`Add payment for ${loan.name}`}
                                            onClick={() => onPay(loan)}
                                        >
                                            <span>
                                                Add<span className="md:max-lg:hidden"> payment</span>
                                            </span>
                                        </Button>
                                    ) : (
                                        <Badge tone="success">Paid back</Badge>
                                    )}
                                </div>
                            </Table.Cell>
                        </Table.Row>
                    );
                })}
            </Table.Body>
        </Table>
    );
}

function DueDate({ date, isLate }: { date: string | null; isLate: boolean }) {
    if (!date) return <Text color="subdued">–</Text>;

    return isLate ? <Badge tone="critical">{formatDate(date)}</Badge> : formatDate(date);
}
