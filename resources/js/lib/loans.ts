import { currencies } from '@/lib/invoices/invoice';
import { sum } from '@/lib/money';

export type LoanType = 'lent' | 'borrowed';

export interface LoanPayment {
    id: number;
    /** In cents. */
    amount: number;
    date: string;
    note: string | null;
}

export interface Loan {
    id: number;
    type: LoanType;
    /** Who the money was lent to, or borrowed from. */
    name: string;
    /** In cents, without what is paid back. */
    amount: number;
    date: string;
    due_on: string | null;
    note: string | null;
    payments: LoanPayment[];
}

export const loanLabels = {
    lent: {
        list: 'Credits (lent)',
        shortList: 'Credits',
        item: 'credit',
        name: 'Lent to',
        date: 'Lent on',
        amount: 'Lent',
        paid: 'Got back',
        left: 'Left to get back',
        expenses: 'What you lend, minus what you get back',
    },
    borrowed: {
        list: 'My debts (borrowed)',
        shortList: 'My debts',
        item: 'debt',
        name: 'Borrowed from',
        date: 'Borrowed on',
        amount: 'Borrowed',
        paid: 'Paid back',
        left: 'Left to pay back',
        expenses: 'What you pay back, minus what you borrow',
    },
} satisfies Record<LoanType, Record<string, string>>;

export const loanTypes = ['lent', 'borrowed'] as const;

/** Credits and debts are personal, so only the self-employed expenses count them. */
export const loanCurrency = currencies['self-employed'];

export function loansUrl(type: LoanType) {
    return `/loans?type=${type}`;
}

export function paidOf({ payments }: Loan) {
    return sum(payments.map(({ amount }) => amount));
}

export function leftOf(loan: Loan) {
    return loan.amount - paidOf(loan);
}
