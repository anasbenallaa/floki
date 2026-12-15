import { useForm } from '@inertiajs/react';
import { Button, Drawer, Text } from '@xco-agency/corex-ui';

import { AmountField } from '@/components/amount-field';
import { DateField } from '@/components/date-field';
import { Form } from '@/components/form';
import { formatDate, today } from '@/lib/dates';
import { formatRate, type Income, incomeCurrency } from '@/lib/income';
import { formatAmount, formatMoney, parseAmount } from '@/lib/money';
import { useDialogFocus } from '@/lib/use-dialog-focus';

interface Props {
    income: Income | undefined;
    open: boolean;
    onClose: () => void;
}

/** The dirhams that the bank credited for income in euros, which are what counts, on the day that they came in. */
export function ReceiptDialog({ income, open, onClose }: Props) {
    const firstField = useDialogFocus(open);
    const form = useForm({
        received_on: income?.converted_on ?? today(),
        amount: income && !income.pending ? String(income.amount / 100) : '',
    });
    const dirhams = parseAmount(form.data.amount) ?? 0;
    const euros = income?.foreign_amount ?? 0;
    const currency = income?.foreign_currency ?? 'EUR';

    function submit() {
        if (!income) return;

        form.transform((data) => ({ ...data, amount: parseAmount(data.amount) ?? 0 }));
        form.put(`/income/${income.id}/receipt`, { preserveScroll: true, onSuccess: onClose });
    }

    return (
        <Drawer open={open} onOpenChange={(open) => !open && onClose()} swipeable={false}>
            <Drawer.Content width="large-200">
                <Drawer.Header separator="divider">
                    <Drawer.Title>Bank receipt</Drawer.Title>
                </Drawer.Header>
                <Drawer.Body>
                    {income && (
                        <Form processing={form.processing} onSubmit={submit}>
                            <Text>
                                {income.name} paid {formatMoney(euros, currency)}
                                {income.invoice ? ` for invoice ${income.invoice.number}` : ''} on{' '}
                                {formatDate(income.invoice?.issued_on ?? income.received_on)}. Write the dirhams that
                                the bank credited, and the day they came in. That day and those dirhams are what your
                                revenue counts.
                            </Text>
                            <DateField
                                label="Credited on"
                                value={form.data.received_on}
                                onChange={(received_on) => form.setData('received_on', received_on)}
                                error={form.errors.received_on}
                                required
                            />
                            <AmountField
                                ref={firstField}
                                currency={incomeCurrency}
                                label="Dirhams credited"
                                value={form.data.amount}
                                onChange={(amount) => form.setData('amount', amount)}
                                error={form.errors.amount}
                                details={
                                    dirhams > 0 && euros > 0
                                        ? `${formatAmount(dirhams)} ${incomeCurrency} for ${formatMoney(euros, currency)} is ${formatRate(dirhams / euros)} ${incomeCurrency} for 1 ${currency}.`
                                        : undefined
                                }
                                required
                            />
                        </Form>
                    )}
                </Drawer.Body>
                <Drawer.Footer separator="divider">
                    <Button onClick={onClose}>Cancel</Button>
                    <Button variant="primary" loading={form.processing} onClick={submit}>
                        Save
                    </Button>
                </Drawer.Footer>
            </Drawer.Content>
        </Drawer>
    );
}
