import { useEffect, useRef } from 'react';

import { IssuedPaper } from '@/components/invoices/issued-paper';
import type { PaperSettings } from '@/lib/invoices/blocks';
import { designOf, invoiceData, type IssuedInvoice, layoutOf, paperInvoice } from '@/lib/invoices/issued';
import { pdfOfPapers } from '@/lib/invoices/pdf';
import type { InvoiceOrganization } from '@/lib/invoices/variables';

interface Props {
    invoices: IssuedInvoice[];
    organization: InvoiceOrganization;
    filename: string;
    /** Where the PDF is sent once it's drawn. */
    upload: string;
}

/**
 * The invoices of an export, drawn by a headless browser on the server the way the invoice pages draw them, and sent
 * back as one PDF with each invoice on its own page.
 */
export default function ExportPrint({ invoices, organization, filename, upload }: Props) {
    const papers = useRef<HTMLDivElement>(null);
    const started = useRef(false);

    useEffect(() => {
        if (started.current) return;
        started.current = true;

        void (async () => {
            try {
                const pdf = await pdfOfPapers(Array.from(papers.current!.children) as HTMLElement[], filename);
                const response = await fetch(upload, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/pdf' },
                    body: pdf.output('blob'),
                });
                if (!response.ok) throw new Error(String(response.status));
            } catch {
                await fetch(`${upload}&failed=1`, { method: 'POST' }).catch(() => undefined);
            }
        })();
    }, [filename, upload]);

    return (
        <div ref={papers} className="flex flex-col items-start">
            {invoices.map((issued) => {
                const data = invoiceData(issued);
                const layout = layoutOf(designOf(data, organization), organization.type);
                const settings = layout.settings as PaperSettings;
                const invoice = paperInvoice(data, { organization, clients: [] }, settings, issued);

                return (
                    <div key={issued.id}>
                        <IssuedPaper layout={layout} organization={organization} invoice={invoice} />
                    </div>
                );
            })}
        </div>
    );
}
