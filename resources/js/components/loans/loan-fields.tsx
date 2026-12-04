import type { InertiaFormProps } from '@inertiajs/react';
import { FormLayout, TextField } from '@xco-agency/corex-ui';
import type { Ref } from 'react';

import { AmountField } from '@/components/amount-field';
import { DateField } from '@/components/date-field';
import { today } from '@/lib/dates';
import { type Loan, loanCurrency, loanLabels, type LoanType } from '@/lib/loans';
import { parseAmount } from '@/lib/money';

export type LoanData = ReturnType<typeof loanData>;

export function loanData(type: LoanType, loan?: Loan) {
    return {
        type,
        name: loan?.name ?? '',
        amount: loan ? String(loan.amount / 100) : '',
        date: loan?.date ?? today(),
        due_on: loan?.due_on ?? '',
        note: loan?.note ?? '',
    };
}

/** What the server gets, which counts in cents. */
export function withCents<T extends { amount: string }>(data: T) {
    return { ...data, amount: parseAmount(data.amount) };
}

interface Props {
    form: InertiaFormProps<LoanData>;
    nameField?: Ref<HTMLElement>;
}

export function LoanFields({ form, nameField }: Props) {
    const labels = loanLabels[form.data.type];

    return (
        <>
            <TextField
                ref={nameField}
                label={labels.name}
                value={form.data.name}
                onChange={(name) => form.setData('name', name)}
                error={form.errors.name}
                maxLength={100}
                autoComplete="off"
                required
            />
            <AmountField
                label="Amount"
                value={form.data.amount}
                onChange={(amount) => form.setData('amount', amount)}
                error={form.errors.amount}
                currency={loanCurrency}
                required
            />
            <FormLayout.Group>
                <DateField
                    label={labels.date}
                    value={form.data.date}
                    onChange={(date) => form.setData('date', date)}
                    error={form.errors.date}
                    required
                />
                <DateField
                    label="Due on (optional)"
                    value={form.data.due_on}
                    onChange={(date) => form.setData('due_on', date)}
                    error={form.errors.due_on}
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
        </>
    );
}
