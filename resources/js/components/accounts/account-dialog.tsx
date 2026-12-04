import { useForm } from '@inertiajs/react';
import { Checkbox, FormLayout, Modal, Segment, TextField } from '@xco-agency/corex-ui';

import { AmountField } from '@/components/amount-field';
import { ComboboxField } from '@/components/combobox-field';
import { DateField } from '@/components/date-field';
import { Form } from '@/components/form';
import { type Account, type AccountType, currencies, providers } from '@/lib/accounts';
import { parseAmount } from '@/lib/money';
import { findIn } from '@/lib/search';
import { useDialogFocus } from '@/lib/use-dialog-focus';

const types: { value: AccountType; label: string }[] = [
    { value: 'bank', label: 'Bank' },
    { value: 'processor', label: 'Payment processor' },
];

const currencyNames = new Intl.DisplayNames('en', { type: 'currency' });

const findCurrencies = findIn(
    currencies.map((currency) => ({ value: currency, label: `${currency}, ${currencyNames.of(currency)}` })),
);

const findProviders = findIn([
    { value: '', label: 'None' },
    ...Object.entries(providers).map(([value, { name, logo }]) => ({
        value,
        label: name,
        icon: <img src={logo} alt="" className="size-5 rounded-full" />,
    })),
]);

const toText = (cents?: number | null) => (typeof cents === 'number' ? (cents / 100).toFixed(2) : '');

/** The server tells about text that's no amount. */
const toCents = (text: string) => parseAmount(text) ?? 'invalid';

interface Props {
    /** The account to change, unless it's a new one. */
    account?: Account;
    open: boolean;
    onClose: () => void;
    onDelete: (account: Account) => void;
}

export function AccountDialog({ account, open, onClose, onDelete }: Props) {
    const nameField = useDialogFocus(open);
    const form = useForm({
        name: account?.name ?? '',
        type: account?.type ?? 'bank',
        provider: account?.provider ?? '',
        currency: account?.currency ?? 'USD',
        opening_balance: toText(account?.opening_balance),
        opened_on: account?.opened_on ?? '',
        statement_balance: toText(account?.statement_balance),
        statement_on: account?.statement_on ?? '',
        is_active: account?.is_active ?? true,
    });

    function submit() {
        form.transform((data) => ({
            ...data,
            opening_balance: toCents(data.opening_balance),
            statement_balance: data.statement_balance.trim() ? toCents(data.statement_balance) : null,
        }));
        form.submit(account ? 'patch' : 'post', `/settings/llc/accounts${account ? `/${account.id}` : ''}`, {
            preserveScroll: true,
            onSuccess: onClose,
        });
    }

    return (
        <Modal
            heading={account ? 'Edit account' : 'Add account'}
            open={open}
            onClose={onClose}
            primaryAction={{ content: account ? 'Save' : 'Add', loading: form.processing, onAction: submit }}
            secondaryActions={[
                { content: 'Cancel', onAction: onClose },
                ...(account ? [{ content: 'Delete', destructive: true, onAction: () => onDelete(account) }] : []),
            ]}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <Segment
                    accessibilityLabel="Type"
                    options={types}
                    value={form.data.type}
                    onChange={(type) => form.setData('type', type)}
                    inlineSize="fill"
                />
                <TextField
                    ref={nameField}
                    label="Name"
                    placeholder="e.g. Wise EUR"
                    value={form.data.name}
                    onChange={(name) => form.setData('name', name)}
                    error={form.errors.name}
                    maxLength={100}
                    autoComplete="off"
                    required
                />
                <FormLayout.Group>
                    <ComboboxField
                        label="Provider"
                        find={findProviders}
                        value={form.data.provider}
                        onChange={(provider) => form.setData('provider', provider)}
                        error={form.errors.provider}
                        details="Accounts of the same provider are shown together with their total."
                    />
                    <ComboboxField
                        label="Currency"
                        find={findCurrencies}
                        value={form.data.currency}
                        onChange={(currency) => form.setData('currency', currency)}
                        error={form.errors.currency}
                    />
                </FormLayout.Group>
                <FormLayout.Group>
                    <AmountField
                        label="Opening balance"
                        placeholder="0.00"
                        value={form.data.opening_balance}
                        onChange={(balance) => form.setData('opening_balance', balance)}
                        error={form.errors.opening_balance}
                        currency={form.data.currency}
                        signed
                    />
                    <DateField
                        label="Opening date"
                        value={form.data.opened_on}
                        onChange={(date) => form.setData('opened_on', date)}
                        error={form.errors.opened_on}
                    />
                </FormLayout.Group>
                <FormLayout.Group>
                    <AmountField
                        label="Last statement balance"
                        value={form.data.statement_balance}
                        onChange={(balance) => form.setData('statement_balance', balance)}
                        error={form.errors.statement_balance}
                        currency={form.data.currency}
                        signed
                    />
                    <DateField
                        label="Statement date"
                        value={form.data.statement_on}
                        onChange={(date) => form.setData('statement_on', date)}
                        error={form.errors.statement_on}
                    />
                </FormLayout.Group>
                <Checkbox
                    label="Active"
                    details="Turn it off for an account that you don't use anymore."
                    checked={form.data.is_active}
                    onChange={(active) => form.setData('is_active', active)}
                />
            </Form>
        </Modal>
    );
}
