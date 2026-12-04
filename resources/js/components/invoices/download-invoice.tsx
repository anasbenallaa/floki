import { router } from '@inertiajs/react';
import { Button } from '@xco-agency/corex-ui';
import { type ComponentProps, useRef, useState } from 'react';
import { createPortal, flushSync } from 'react-dom';

import { IssuedPaper } from '@/components/invoices/issued-paper';
import type { PaperSettings } from '@/lib/invoices/blocks';
import { designOf, fileNameOf, invoiceData, type IssuedInvoice, layoutOf, paperInvoice } from '@/lib/invoices/issued';
import { savePdf } from '@/lib/invoices/pdf';
import type { InvoiceOrganization } from '@/lib/invoices/variables';

interface Props {
    invoice: IssuedInvoice;
    organization: InvoiceOrganization;
}

export function DownloadInvoice({ invoice: issued, organization }: Props) {
    const paper = useRef<HTMLDivElement>(null);
    const [shown, setShown] = useState<ComponentProps<typeof IssuedPaper>>();

    async function download() {
        const data = invoiceData(issued);
        const layout = layoutOf(designOf(data, organization), organization.type);
        const settings = layout.settings as PaperSettings;
        const invoice = paperInvoice(data, { organization, clients: [] }, settings, issued);

        flushSync(() => setShown({ layout, organization, invoice }));

        try {
            await savePdf(paper.current!, fileNameOf(invoice, settings));
        } catch {
            router.flash('toast', "The PDF couldn't be made");
        } finally {
            setShown(undefined);
        }
    }

    return (
        <>
            <Button
                variant="tertiary"
                icon="download"
                accessibilityLabel={`Download invoice ${issued.number}`}
                loading={shown !== undefined}
                onClick={download}
            />
            {shown &&
                createPortal(
                    <div ref={paper} inert className="fixed top-0 left-full">
                        <IssuedPaper {...shown} />
                    </div>,
                    document.body,
                )}
        </>
    );
}
