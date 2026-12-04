import { useForm } from '@inertiajs/react';
import { FormLayout, Modal, TextField } from '@xco-agency/corex-ui';

import { AmountField } from '@/components/amount-field';
import { DateField } from '@/components/date-field';
import { Form } from '@/components/form';
import { withCents } from '@/components/loans/loan-fields';
import { today } from '@/lib/dates';
import { leftOf, type Loan, loanCurrency } from '@/lib/loans';
import { formatMoney, parseAmount } from '@/lib/money';
import { useDialogFocus } from '@/lib/use-dialog-focus';

interface Props {
    loan: Loan;
    open: boolean;
    onClose: () => void;
}

/** Starts with all that's left of the loan. */
export function AddPayment({ loan, open, onClose }: Props) {
    const amountField = useDialogFocus(open);
    const form = useForm({ amount: String(leftOf(loan) / 100), date: today(), note: '' });
    const left = leftOf(loan) - (parseAmount(form.data.amount) ?? 0);

    function submit() {
        form.transform(withCents);
        form.post(`/loans/${loan.id}/payments`, { preserveScroll: true, onSuccess: onClose });
    }

    return (
        <Modal
            heading={`Add payment ${loan.type === 'lent' ? 'from' : 'to'} ${loan.name}`}
            open={open}
            onClose={onClose}
            primaryAction={{ content: 'Add', loading: form.processing, onAction: submit }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <FormLayout.Group>
                    <AmountField
                        ref={amountField}
                        label="Amount"
                        value={form.data.amount}
                        onChange={(amount) => form.setData('amount', amount)}
                        error={form.errors.amount}
                        details={
                            left < 0
                                ? `Only ${formatMoney(leftOf(loan), loanCurrency)} is left.`
                                : `${formatMoney(left, loanCurrency)} is left after this.`
                        }
                        currency={loanCurrency}
                        required
                    />
                    <DateField
                        label="Paid on"
                        value={form.data.date}
                        onChange={(date) => form.setData('date', date)}
                        error={form.errors.date}
                        required
                    />
                </FormLayout.Group>
                <TextField
                    label="Note (optional)"
                    value={form.data.note}
                    onChange={(note) => form.setData('note', note)}
                    error={form.errors.note}
                    maxLength={255}
                    autoComplete="off"
                />
            </Form>
        </Modal>
    );
}
