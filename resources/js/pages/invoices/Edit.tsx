import { useForm } from '@inertiajs/react';
import { useState } from 'react';

import { EditForm } from '@/components/edit-form';
import { DeleteInvoice } from '@/components/invoices/delete-invoice';
import { InvoiceFields } from '@/components/invoices/invoice-fields';
import { InvoiceSheet } from '@/components/invoices/invoice-sheet';
import { Page } from '@/components/page';
import { incomeUrl } from '@/lib/income';
import {
    type InvoiceChoices,
    type InvoiceData,
    invoiceData,
    invoiceInput,
    type IssuedInvoice,
} from '@/lib/invoices/issued';

export default function EditInvoice({ invoice, ...choices }: InvoiceChoices & { invoice: IssuedInvoice }) {
    const [deleting, setDeleting] = useState(false);
    const form = useForm<InvoiceData>(invoiceData(invoice));

    function save() {
        form.transform(invoiceInput);
        form.patch(`/invoices/${invoice.id}`, { preserveScroll: true });
    }

    return (
        <Page
            heading={invoice.number}
            inlineSize="large"
            primaryAction={{
                label: 'Print or PDF',
                icon: 'print',
                disabled: form.isDirty,
                onClick: () => window.print(),
            }}
            secondaryActions={[
                { label: 'Show in income', href: incomeUrl(invoice.received_on) },
                { label: 'Delete', tone: 'critical', onClick: () => setDeleting(true) },
            ]}
        >
            {/* Large pages have room for a scrollbar on the right, which other ones are already next to... */}
            <div className="grid items-start gap-4 max-md:pt-2 md:pr-3 lg:grid-cols-[minmax(0,1fr)_22rem]">
                <InvoiceSheet data={form.data} choices={choices} invoice={invoice} />
                <EditForm form={form} onSave={save}>
                    <InvoiceFields form={form} choices={choices} invoice={invoice} />
                </EditForm>
            </div>
            <DeleteInvoice invoice={invoice} open={deleting} onClose={() => setDeleting(false)} />
        </Page>
    );
}
