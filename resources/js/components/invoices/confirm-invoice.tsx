import { useForm } from '@inertiajs/react';
import { Text } from '@xco-agency/corex-ui';

import { ConfirmDialog } from '@/components/confirm-dialog';
import { DateField } from '@/components/date-field';
import { Form } from '@/components/form';
import { today } from '@/lib/dates';
import { currencyOfInvoice, incomeCurrency } from '@/lib/income';
import { type IssuedInvoice, type Numbers, yearOf } from '@/lib/invoices/issued';
import { formatMoney } from '@/lib/money';

interface Props {
    proforma: IssuedInvoice;
    /** The next ones of invoices. */
    numbers: Numbers;
    open: boolean;
    onClose: () => void;
}

/** Once the client pays, the proforma becomes an invoice of that day. */
export function ConfirmInvoice({ proforma, numbers, open, onClose }: Props) {
    const form = useForm({ paid_on: today() });
    const number = numbers[yearOf(form.data.paid_on)];
    const currency = currencyOfInvoice({ ...proforma, proforma: false });

    function submit() {
        form.post(`/invoices/${proforma.id}/confirmation`, { preserveScroll: true, onSuccess: onClose });
    }

    return (
        <ConfirmDialog
            title="Confirm proforma"
            open={open}
            onClose={onClose}
            confirmLabel="Confirm"
            loading={form.processing}
            onConfirm={submit}
        >
            <Form processing={form.processing} onSubmit={submit}>
                <Text>
                    Once {proforma.customer.name} has paid, the proforma becomes
                    {number ? ` invoice ${number}` : ' an invoice'}, and its {formatMoney(proforma.total, currency)}{' '}
                    {currency === incomeCurrency
                        ? 'is added to your income on that day.'
                        : 'waits for the bank. It counts as income once you say how many dirhams were credited.'}
                </Text>
                <DateField
                    label="Paid on"
                    value={form.data.paid_on}
                    onChange={(paid_on) => form.setData('paid_on', paid_on)}
                    error={form.errors.paid_on}
                    required
                />
            </Form>
        </ConfirmDialog>
    );
}
