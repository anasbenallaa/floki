import { withForeignCustomer, withForeignMentions } from '@/lib/invoices/foreign';
import { InvoicePaper } from '@/components/invoices/invoice-paper';
import type { Invoice } from '@/lib/invoices/invoice';
import type { Layout } from '@/lib/invoices/layout';
import { hints } from '@/lib/invoices/presets';
import { fillVariables, type InvoiceOrganization, variablesOf } from '@/lib/invoices/variables';

interface Props {
    layout: Layout;
    organization: InvoiceOrganization;
    invoice: Invoice;
}

/** An invoice as customers get it, without what is still to fill in. */
export function IssuedPaper({ layout: designed, organization, invoice: issued }: Props) {
    const invoice = withForeignCustomer(issued);
    const layout = withForeignMentions(designed, invoice);

    return (
        <InvoicePaper
            layout={layout}
            organization={organization}
            invoice={invoice}
            variables={variablesOf(organization, invoice, layout)}
            fill={(text, variables) => (hints.includes(text) ? '' : fillVariables(text, variables))}
        />
    );
}
