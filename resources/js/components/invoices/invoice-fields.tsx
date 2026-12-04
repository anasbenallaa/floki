import type { InertiaFormProps } from '@inertiajs/react';
import { Button, Card, FormLayout, TextField } from '@xco-agency/corex-ui';
import { useMemo } from 'react';

import { ComboboxField } from '@/components/combobox-field';
import { IncomeFields } from '@/components/income/income-fields';
import { designOf, type InvoiceChoices, type InvoiceData, type IssuedInvoice, withIncome } from '@/lib/invoices/issued';
import type { InvoiceOrganization } from '@/lib/invoices/variables';
import { findIn } from '@/lib/search';

interface Props {
    form: InertiaFormProps<InvoiceData>;
    choices: InvoiceChoices;
    invoice?: IssuedInvoice;
}

/** The income comes first, as the rest is already filled in for a new invoice. */
export function InvoiceFields({ form, choices, invoice }: Props) {
    const { organization, clients, numbers } = choices;
    const find = useMemo(() => findIn(designOptions(organization)), [organization]);
    const design = designOf(form.data, organization);

    return (
        <div className="flex flex-col gap-4">
            <Card heading="Income">
                <FormLayout>
                    <IncomeFields
                        clients={clients}
                        data={form.data}
                        onChange={(income) => form.setData((data) => withIncome(data, income, numbers, invoice))}
                        errors={form.errors}
                    />
                </FormLayout>
            </Card>
            <Card heading="Invoice">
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
