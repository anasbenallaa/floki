import { useForm } from '@inertiajs/react';
import { Badge, Banner } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { EditForm } from '@/components/edit-form';
import { ConfirmInvoice } from '@/components/invoices/confirm-invoice';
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

type Props = InvoiceChoices & { invoice: IssuedInvoice };

export default function EditInvoice(props: Props) {
    // Once it's confirmed, it has another number and day than the form...
    return <InvoiceEditor key={String(props.invoice.proforma)} {...props} />;
}

function InvoiceEditor({ invoice, ...choices }: Props) {
    const [deleting, setDeleting] = useState(false);
    const [confirming, setConfirming] = useState(false);
    const form = useForm<InvoiceData>(invoiceData(invoice));
    const { proforma, locked } = invoice;

    function save() {
        form.transform(invoiceInput);
        form.patch(`/invoices/${invoice.id}`, { preserveScroll: true });
    }

    const print = {
        label: 'Print or PDF',
        icon: 'print',
        disabled: form.isDirty,
        onClick: () => window.print(),
    } as const;
    const remove = { label: 'Delete', tone: 'critical', onClick: () => setDeleting(true) } as const;

    return (
        <Page
            heading={invoice.number}
            accessory={<Badge tone={proforma ? 'attention' : 'success'}>{proforma ? 'Proforma' : 'Invoice'}</Badge>}
            inlineSize="large"
            primaryAction={
                proforma
                    ? { label: 'Confirm', icon: 'check', disabled: form.isDirty, onClick: () => setConfirming(true) }
                    : print
            }
            secondaryActions={
                proforma
                    ? [print, ...(locked ? [] : [remove])]
                    : [{ label: 'Show in income', href: incomeUrl(invoice.issued_on) }, ...(locked ? [] : [remove])]
            }
        >
            {/* Large pages have room for a scrollbar on the right, which other ones are already next to... */}
            <div className="grid items-start gap-4 max-md:pt-2 md:pr-3 lg:grid-cols-[minmax(0,1fr)_22rem]">
                <InvoiceSheet data={form.data} choices={choices} invoice={invoice} />
                {locked ? (
                    <Banner tone="warning">
                        This quarter is declared. Remove the declaration on the income page to change or delete this
                        invoice.
                    </Banner>
                ) : (
                    <EditForm form={form} onSave={save}>
                        <InvoiceFields form={form} choices={choices} invoice={invoice} />
                    </EditForm>
                )}
            </div>
            <DeleteInvoice invoice={invoice} open={deleting} onClose={() => setDeleting(false)} />
            {proforma && (
                <ConfirmInvoice
                    proforma={invoice}
                    numbers={choices.numbers.invoice}
                    open={confirming}
                    onClose={() => setConfirming(false)}
                />
            )}
        </Page>
    );
}
