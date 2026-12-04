import { useForm } from '@inertiajs/react';
import { Button, Card, Modal, Table, Text } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { formatDate } from '@/lib/dates';
import { type Loan, loanCurrency, loanLabels, type LoanPayment } from '@/lib/loans';
import { formatAmount, formatMoney, sum } from '@/lib/money';

/** Lists the payments from the last one back to the loan itself, with what was left after each of them. */
export function PaymentsCard({ loan }: { loan: Loan }) {
    const [deleting, setDeleting] = useState<LoanPayment>();
    const { payments } = loan;

    return (
        <Card heading="Payments">
            <Table>
                <Table.HeaderRow>
                    <Table.HeaderCell listSlot="primary">Date</Table.HeaderCell>
                    <Table.HeaderCell listSlot="inline">Note</Table.HeaderCell>
                    <Table.HeaderCell listSlot="labeled" format="currency">
                        Amount
                    </Table.HeaderCell>
                    <Table.HeaderCell listSlot="labeled" format="currency">
                        Left
                    </Table.HeaderCell>
                    <Table.HeaderCell listSlot="secondary">
                        <Text accessibilityVisibility="exclusive">Actions</Text>
                    </Table.HeaderCell>
                </Table.HeaderRow>
                <Table.Body>
                    {payments.map((payment, index) => (
                        <Table.Row key={payment.id}>
                            <Table.Cell>{formatDate(payment.date)}</Table.Cell>
                            <Table.Cell>{payment.note ?? 'Payment'}</Table.Cell>
                            <Table.Cell>{formatAmount(-payment.amount)}</Table.Cell>
                            <Table.Cell>
                                {formatAmount(loan.amount - sum(payments.slice(index).map(({ amount }) => amount)))}
                            </Table.Cell>
                            <Table.Cell>
                                <div className="flex justify-end">
                                    <Button
                                        variant="tertiary"
                                        tone="critical"
                                        icon="delete"
                                        accessibilityLabel={`Delete the payment of ${formatDate(payment.date)}`}
                                        onClick={() => setDeleting(payment)}
                                    />
                                </div>
                            </Table.Cell>
                        </Table.Row>
                    ))}
                    <Table.Row>
                        <Table.Cell>{formatDate(loan.date)}</Table.Cell>
                        <Table.Cell>{loanLabels[loan.type].amount}</Table.Cell>
                        <Table.Cell>{formatAmount(loan.amount)}</Table.Cell>
                        <Table.Cell>{formatAmount(loan.amount)}</Table.Cell>
                        <Table.Cell />
                    </Table.Row>
                </Table.Body>
            </Table>
            <DeletePayment loan={loan} payment={deleting} onClose={() => setDeleting(undefined)} />
        </Card>
    );
}

interface DeleteProps {
    loan: Loan;
    payment?: LoanPayment;
    onClose: () => void;
}

function DeletePayment({ loan, payment, onClose }: DeleteProps) {
    const form = useForm({});

    function submit() {
        if (payment) {
            form.delete(`/loans/${loan.id}/payments/${payment.id}`, { preserveScroll: true, onSuccess: onClose });
        }
    }

    return (
        <Modal
            heading="Delete this payment?"
            open={payment !== undefined}
            onClose={onClose}
            primaryAction={{ content: 'Delete', destructive: true, loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Text>
                {payment &&
                    `The ${formatMoney(payment.amount, loanCurrency)} paid on ${formatDate(payment.date)} will be left to pay again. This can't be undone.`}
            </Text>
        </Modal>
    );
}
