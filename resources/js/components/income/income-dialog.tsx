import { useForm } from '@inertiajs/react';
import { Banner, Button, Drawer, TextField } from '@xco-agency/corex-ui';

import { AmountField } from '@/components/amount-field';
import { Form } from '@/components/form';
import { DetailsFields } from '@/components/invoices/details-fields';
import { LinesField } from '@/components/invoices/lines-field';
import type { Income, IncomeClient } from '@/lib/income';
import { currencyOfCountry, incomeCurrency } from '@/lib/income';
import { type IncomeData, incomeData, incomeInput, invoicelessInput, newIncomeData } from '@/lib/income-form';
import { useDialogFocus } from '@/lib/use-dialog-focus';

interface Props {
    /** The income to change, or the day of a new one. */
    of: Income | string;
    clients: IncomeClient[];
    open: boolean;
    onClose: () => void;
    onDelete: (income: Income) => void;
}

/** Income is usually the same as its invoice, which was paid already. Some income has no invoice. */
export function IncomeDialog({ of, clients, open, onClose, onDelete }: Props) {
    const income = typeof of === 'string' ? undefined : of;
    const invoiceless = income !== undefined && income.invoice === null;
    const firstField = useDialogFocus(open);
    const form = useForm<IncomeData>(
        income
            ? incomeData({
                  ...income,
                  // Income in euros counts on the day that the bank credited it, which isn't the day of its invoice...
                  issued_on:
                      income.foreign_amount === null
                          ? income.received_on
                          : (income.invoice?.issued_on ?? income.received_on),
                  lines: income.invoice?.lines ?? [],
              })
            : newIncomeData(of as string),
    );

    // A client in France pays in euros, which turn into dirhams once the bank credits them. Income that was saved keeps
    // the currency that it has.
    const chosen = clients.find(({ id }) => String(id) === form.data.client);
    const currency = income ? (income.foreign_currency ?? incomeCurrency) : currencyOfCountry(chosen?.country);
    const inEuros = currency !== incomeCurrency;

    function submit() {
        form.transform(invoiceless ? invoicelessInput : incomeInput);
        form.submit(income ? 'patch' : 'post', income ? `/income/${income.id}` : '/income', {
            preserveScroll: true,
            onSuccess: onClose,
        });
    }

    return (
        // Swiping would dismiss the changes, and keeps a phone from scrolling through the lines...
        <Drawer open={open} onOpenChange={(open) => !open && onClose()} swipeable={false}>
            <Drawer.Content width="large-200">
                <Drawer.Header separator="divider">
                    <Drawer.Title>{income ? 'Edit income' : 'Add income'}</Drawer.Title>
                </Drawer.Header>
                <Drawer.Body>
                    <Form processing={form.processing} onSubmit={submit}>
                        <DetailsFields
                            // The list of clients opens with the focus, which would be in the way of other changes...
                            clientRef={income ? undefined : firstField}
                            clients={clients}
                            data={form.data}
                            dateLabel={inEuros ? 'Invoice date' : 'Received on'}
                            onChange={(changes) => form.setData((data) => ({ ...data, ...changes }))}
                            errors={form.errors}
                        />
                        {inEuros && (
                            <Banner tone="info" heading={`Write the amounts in ${currency}`}>
                                {income && !income.pending
                                    ? 'The dirhams that the bank credited are what counts. Change them with the bank receipt.'
                                    : "This isn't in your revenue until the bank credits it. Then you write the dirhams that arrived."}
                            </Banner>
                        )}
                        {invoiceless ? (
                            <>
                                <AmountField
                                    ref={firstField}
                                    currency={incomeCurrency}
                                    label="Amount"
                                    value={form.data.amount}
                                    onChange={(amount) => form.setData('amount', amount)}
                                    error={form.errors.amount}
                                    required
                                />
                                <TextField
                                    label="Note (optional)"
                                    value={form.data.note}
                                    onChange={(note) => form.setData('note', note)}
                                    error={form.errors.note}
                                    maxLength={255}
                                    autoComplete="off"
                                />
                            </>
                        ) : (
                            <LinesField
                                currency={currency}
                                priceRef={income ? firstField : undefined}
                                lines={form.data.lines}
                                onChange={(lines) => form.setData('lines', lines)}
                                errors={form.errors}
                            />
                        )}
                    </Form>
                </Drawer.Body>
                <Drawer.Footer separator="divider">
                    <Button onClick={onClose}>Cancel</Button>
                    {income && (
                        <Button tone="critical" onClick={() => onDelete(income)}>
                            Delete
                        </Button>
                    )}
                    <Button variant="primary" loading={form.processing} onClick={submit}>
                        {income ? 'Save' : 'Add'}
                    </Button>
                </Drawer.Footer>
            </Drawer.Content>
        </Drawer>
    );
}
