import { useForm } from '@inertiajs/react';

import { EditForm } from '@/components/edit-form';
import { InvoiceFields } from '@/components/invoices/invoice-fields';
import { InvoiceSheet } from '@/components/invoices/invoice-sheet';
import { Page } from '@/components/page';
import { type InvoiceChoices, type InvoiceData, invoiceInput, newInvoiceData } from '@/lib/invoices/issued';

export default function CreateInvoice(choices: InvoiceChoices) {
    const form = useForm<InvoiceData>(newInvoiceData(choices.numbers));

    function save() {
        form.transform(invoiceInput);
        form.post('/invoices');
    }

    return (
        <Page heading="New proforma" inlineSize="large">
            {/* Large pages have room for a scrollbar on the right, which other ones are already next to... */}
            <div className="grid items-start gap-4 max-md:pt-2 md:pr-3 lg:grid-cols-[minmax(0,1fr)_22rem]">
                <div className="lg:order-last">
                    <EditForm form={form} onSave={save}>
                        <InvoiceFields form={form} choices={choices} />
                    </EditForm>
                </div>
                <InvoiceSheet data={form.data} choices={choices} />
            </div>
        </Page>
    );
}
