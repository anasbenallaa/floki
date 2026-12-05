import { useForm } from '@inertiajs/react';
import { Checkbox, FormLayout, Modal, Segment, TextField } from '@xco-agency/corex-ui';
import { useMemo } from 'react';

import { AmountField, DecimalField } from '@/components/amount-field';
import { ComboboxField } from '@/components/combobox-field';
import { DateField } from '@/components/date-field';
import { Form } from '@/components/form';
import { findClients } from '@/components/invoices/details-fields';
import type { Account, Rates } from '@/lib/accounts';
import { nameIn } from '@/lib/income-form';
import { formatMoney, parseAmount } from '@/lib/money';
import { findIn } from '@/lib/search';
import {
    categoriesFor,
    newTransactionData,
    paidByOwner,
    rateOf,
    type TransactionData,
    transactionData,
    transactionInput,
} from '@/lib/transaction-form';
import type { Ledger, Transaction, TransactionType } from '@/lib/transactions';
import { useDialogFocus } from '@/lib/use-dialog-focus';

const types: { value: TransactionType; label: string }[] = [
    { value: 'in', label: 'Money in' },
    { value: 'out', label: 'Money out' },
    { value: 'transfer', label: 'Transfer' },
];

const accountLabels: Record<TransactionType, string> = { in: 'Account', out: 'Paid from', transfer: 'From' };

const currencyNames = new Intl.DisplayNames('en', { type: 'currency' });

interface Props {
    /** The transaction to change, or the day of a new one. */
    of: Transaction | string;
    ledger: Ledger;
    rates?: Rates;
    open: boolean;
    onClose: () => void;
    onDelete: (transaction: Transaction) => void;
}

export function TransactionDialog({ of, ledger, rates, open, onClose, onDelete }: Props) {
    const transaction = typeof of === 'string' ? undefined : of;
    const amountField = useDialogFocus(open);
    const form = useForm<TransactionData>(
        transaction ? transactionData(transaction) : newTransactionData(ledger, of as string, 'in', rates),
    );
    const { data } = form;
    // The server names some fields after its columns...
    const errors: Partial<Record<string, string>> = form.errors;
    const { accounts, categories, clients, currencies } = ledger;
    const account = accounts.find(({ id }) => String(id) === data.account);
    const toAccount = accounts.find(({ id }) => String(id) === data.to_account);
    const isOwner = data.account === paidByOwner;
    const isTransfer = data.type === 'transfer';
    const currency = account?.currency ?? (isOwner ? data.currency : 'USD');
    const isExchange = isTransfer && toAccount !== undefined && toAccount.currency !== currency;
    const usdRate = { USD: '1', MAD: data.mad_rate && String(1 / Number(data.mad_rate.replace(',', '.'))) }[currency];
    const inDollars = dollarsOf(data.amount, usdRate ?? data.usd_rate);

    const findAccounts = useMemo(
        () => findAccountsFor(accounts, data.type, transaction),
        [accounts, data.type, transaction],
    );
    const findCategories = useMemo(() => findIn(categoriesFor(categories, data)), [categories, data.type, isOwner]);
    const findPeople = useMemo(() => findClients(clients, nameIn(data.client)), [clients, data.client]);
    const findCurrencies = useMemo(
        () => findIn(currencies.map((value) => ({ value, label: `${value}, ${currencyNames.of(value)}` }))),
        [currencies],
    );

    const change = (changes: Partial<TransactionData>) => form.setData((data) => ({ ...data, ...changes }));

    /** What the owner paid can only be an expense, and the category goes with the way the money went. */
    function changeType(type: TransactionType) {
        const next = { ...data, type };

        if (type !== 'out' && isOwner) next.account = String(accounts.find(({ is_active }) => is_active)?.id ?? '');
        if (!categoriesFor(categories, next).some(({ value }) => value === data.category)) next.category = '';

        change(next);
    }

    function changeAccount(value: string) {
        const next = { ...data, account: value };
        const nextCurrency = accounts.find(({ id }) => String(id) === value)?.currency ?? data.currency;

        if (nextCurrency !== currency) next.usd_rate = rateOf(nextCurrency, ledger, rates);
        if (!categoriesFor(categories, next).some(({ value }) => value === data.category)) next.category = '';

        change(next);
    }

    function submit() {
        form.transform(transactionInput);
        form.submit(
            transaction ? 'patch' : 'post',
            `/income/llc/transactions${transaction ? `/${transaction.id}` : ''}`,
            {
                preserveScroll: true,
                onSuccess: onClose,
            },
        );
    }

    return (
        <Modal
            heading={transaction ? 'Edit transaction' : 'Add transaction'}
            open={open}
            onClose={onClose}
            primaryAction={{ content: transaction ? 'Save' : 'Add', loading: form.processing, onAction: submit }}
            secondaryActions={[
                { content: 'Cancel', onAction: onClose },
                ...(transaction
                    ? [{ content: 'Delete', destructive: true, onAction: () => onDelete(transaction) }]
                    : []),
            ]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <Segment
                    accessibilityLabel="Type"
                    options={types}
                    value={data.type}
                    onChange={changeType}
                    inlineSize="fill"
                />
                <FormLayout.Group>
                    <DateField
                        label="Date"
                        value={data.date}
                        onChange={(date) => change({ date })}
                        error={errors.date}
                        required
                    />
                    <ComboboxField
                        label={accountLabels[data.type]}
                        find={findAccounts}
                        value={data.account}
                        onChange={changeAccount}
                        error={errors.account_id}
                    />
                </FormLayout.Group>
                {isTransfer && (
                    <FormLayout.Group>
                        <ComboboxField
                            label="To"
                            find={findAccounts}
                            value={data.to_account}
                            onChange={(to_account) => change({ to_account })}
                            error={errors.to_account_id}
                        />
                        {isExchange && (
                            <AmountField
                                label="Amount received"
                                currency={toAccount.currency}
                                value={data.to_amount}
                                onChange={(to_amount) => change({ to_amount })}
                                error={errors.to_amount}
                                required
                            />
                        )}
                    </FormLayout.Group>
                )}
                <FormLayout.Group>
                    {isOwner && (
                        <ComboboxField
                            label="Currency"
                            find={findCurrencies}
                            value={data.currency}
                            onChange={(value) => change({ currency: value, usd_rate: rateOf(value, ledger, rates) })}
                            error={errors.currency}
                        />
                    )}
                    <AmountField
                        ref={amountField}
                        label="Amount"
                        currency={currency}
                        value={data.amount}
                        onChange={(amount) => change({ amount })}
                        error={errors.amount}
                        details={currency === 'USD' || inDollars === undefined ? undefined : `≈ ${inDollars}`}
                        required
                    />
                    <AmountField
                        label={data.type === 'in' ? 'Fee withheld' : 'Fee'}
                        placeholder="0.00"
                        currency={currency}
                        value={data.fee}
                        onChange={(fee) => change({ fee })}
                        error={errors.fee}
                        details={data.type === 'in' ? 'What the processor kept of it.' : 'Charged on top of it.'}
                    />
                </FormLayout.Group>
                <FormLayout.Group>
                    {usdRate === undefined && (
                        <DecimalField
                            label={`USD per 1 ${currency}`}
                            value={data.usd_rate}
                            onChange={(usd_rate) => change({ usd_rate })}
                            error={errors.usd_rate}
                            required
                        />
                    )}
                    <DecimalField
                        label="MAD per 1 USD"
                        placeholder="9.93"
                        value={data.mad_rate}
                        onChange={(mad_rate) => change({ mad_rate })}
                        error={errors.mad_rate}
                        details="For the profit in dirhams."
                        required
                    />
                </FormLayout.Group>
                {!isTransfer && (
                    <>
                        <ComboboxField
                            label="Category"
                            find={findCategories}
                            value={data.category}
                            onChange={(category) => change({ category })}
                            error={errors.category}
                        />
                        <ComboboxField
                            label={data.type === 'in' ? 'From' : 'Paid to'}
                            placeholder="Choose a client, or write a name"
                            find={findPeople}
                            value={data.client}
                            onChange={(client) => change({ client })}
                            error={errors.client_id ?? errors.counterparty}
                        />
                    </>
                )}
                <TextField
                    label="Description"
                    placeholder="What it was for"
                    value={data.description}
                    onChange={(description) => change({ description })}
                    error={errors.description}
                    maxLength={255}
                    autoComplete="off"
                />
                <TextField
                    label="Note"
                    value={data.note}
                    onChange={(note) => change({ note })}
                    error={errors.note}
                    details="Like the reference that the bank gave it."
                    maxLength={2000}
                    multiline={2}
                    autoComplete="off"
                />
                <Checkbox
                    label="Details are still missing"
                    details="A draft is in the balances, but not yet in the numbers."
                    checked={data.is_draft}
                    onChange={(is_draft) => change({ is_draft })}
                />
            </Form>
        </Modal>
    );
}

/** The accounts in use, with the one of the transaction even when it isn't anymore. */
function findAccountsFor(accounts: Account[], type: TransactionType, transaction?: Transaction) {
    const used = [transaction?.account_id, transaction?.to_account_id];
    const options = accounts
        .filter(({ id, is_active }) => is_active || used.includes(id))
        .map(({ id, name }) => ({ value: String(id), label: name }));

    return findIn(type === 'out' ? [...options, { value: paidByOwner, label: 'Paid personally by you' }] : options);
}

/** Writes what an amount is worth in dollars, once it and the rate are numbers. */
function dollarsOf(amount: string, rate: string) {
    const cents = parseAmount(amount);
    const perUnit = Number(rate.replace(',', '.'));

    return cents && perUnit ? formatMoney(Math.round(cents * perUnit), 'USD') : undefined;
}
