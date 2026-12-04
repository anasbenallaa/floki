import { InvoicePaper } from '@/components/invoices/invoice-paper';
import { type PaperSettings, paperSizes } from '@/lib/invoices/blocks';
import { sampleInvoice } from '@/lib/invoices/invoice';
import type { Layout } from '@/lib/invoices/layout';
import { type InvoiceOrganization, variablesOf } from '@/lib/invoices/variables';
import { useWidth } from '@/lib/use-width';

/** A small picture of a design, which is as wide as there's room. */
export function DesignPreview({ layout, organization }: { layout: Layout; organization: InvoiceOrganization }) {
    const [area, width] = useWidth();
    const settings = layout.settings as PaperSettings;
    const paper = paperSizes[settings.size];
    const invoice = sampleInvoice(organization.type, settings);

    return (
        <div
            ref={area}
            aria-hidden
            inert
            style={{ aspectRatio: '1 / 1.3' }}
            className="relative w-full overflow-hidden bg-white select-none"
        >
            <div style={{ scale: width / paper.width }} className="absolute top-0 left-0 origin-top-left">
                <InvoicePaper
                    layout={layout}
                    organization={organization}
                    invoice={invoice}
                    variables={variablesOf(organization, invoice, layout)}
                />
            </div>
        </div>
    );
}
