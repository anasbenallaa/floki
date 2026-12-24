import type { InertiaFormProps } from '@inertiajs/react';
import { Button, Card, FormLayout, TextField } from '@xco-agency/corex-ui';
import { useMemo } from 'react';

import { ComboboxField } from '@/components/combobox-field';
import { DetailsFields } from '@/components/invoices/details-fields';
import { LinesField } from '@/components/invoices/lines-field';
import { currencyOfInvoice } from '@/lib/income';
import {
    designOf,
    type InvoiceChoices,
    type InvoiceData,
    type IssuedInvoice,
    numbersOf,
    withDetails,
} from '@/lib/invoices/issued';
import type { InvoiceOrganization } from '@/lib/invoices/variables';
import { findIn } from '@/lib/search';

interface Props {
    form: InertiaFormProps<InvoiceData>;
    choices: InvoiceChoices;
    invoice?: IssuedInvoice;
}

/** What the invoice says comes first, as the rest is already filled in for a new one. */
export function InvoiceFields({ form, choices, invoice }: Props) {
    const { organization, clients } = choices;
    const numbers = numbersOf(choices.numbers, invoice);
    const isPaid = invoice && !invoice.proforma;
    const find = useMemo(() => findIn(designOptions(organization)), [organization]);
    const design = designOf(form.data, organization);
    const country = clients.find(({ id }) => String(id) === form.data.client)?.country;

    return (
        <div className="flex flex-col gap-4">
            <Card heading="Details">
                <FormLayout>
                    <DetailsFields
                        clients={clients}
                        data={form.data}
                        dateLabel={isPaid ? 'Paid on' : 'Date'}
                        onChange={(details) => form.setData((data) => withDetails(data, details, numbers, invoice))}
                        errors={form.errors}
                    />
                </FormLayout>
            </Card>
            <Card heading="Lines">
                <LinesField
                    currency={currencyOfInvoice(invoice, country)}
                    lines={form.data.lines}
                    onChange={(lines) => form.setData('lines', lines)}
                    errors={form.errors}
                />
            </Card>
            <Card heading={isPaid ? 'Invoice' : 'Proforma'}>
                <FormLayout>
                    <TextField
                        label="Number"
                        details="The next ones count on from it."
                        value={form.data.number}
                        onChange={(number) => form.setData('number', number)}
                        error={form.errors.number}
                        maxLength={30}
                        autoComplete="off"
                        required
                    />
                    {organization.designs.length > 1 && (
                        <ComboboxField
                            label="Design"
                            find={find}
                            value={form.data.invoice_design_id}
                            onChange={(design) => form.setData('invoice_design_id', design)}
                            error={form.errors.invoice_design_id}
                        />
                    )}
                    <TextField
                        label="Note (optional)"
                        details="Only printed on this invoice, like who paid it when the money came from another account."
                        value={form.data.note}
                        onChange={(note) => form.setData('note', note)}
                        error={form.errors.note}
                        maxLength={2000}
                        multiline={3}
                        autoComplete="off"
                    />
                    <Button
                        variant="tertiary"
                        icon="edit"
                        href={
                            design
                                ? `/settings/invoices/${design.id}`
                                : `/settings/invoices/create?organization=${organization.type}`
                        }
                    >
                        {design ? 'Edit design' : 'Create a design'}
                    </Button>
                </FormLayout>
            </Card>
        </div>
    );
}

const designOptions = ({ designs }: InvoiceOrganization) =>
    designs.map(({ id, name, is_default }) =>
        is_default ? { value: '', label: `${name} (default)` } : { value: String(id), label: name },
    );
