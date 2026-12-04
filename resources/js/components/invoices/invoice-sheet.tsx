import { useMemo } from 'react';

import { IssuedPaper } from '@/components/invoices/issued-paper';
import { Printed } from '@/components/invoices/printed';
import { type PaperSettings, paperSizes } from '@/lib/invoices/blocks';
import {
    designOf,
    fileNameOf,
    type InvoiceChoices,
    type InvoiceData,
    type IssuedInvoice,
    layoutOf,
    paperInvoice,
} from '@/lib/invoices/issued';
import { useWidth } from '@/lib/use-width';

interface Props {
    data: InvoiceData;
    choices: InvoiceChoices;
    invoice?: IssuedInvoice;
}

/** The invoice on its paper, which is also what gets printed. */
export function InvoiceSheet({ data, choices, invoice: issued }: Props) {
    const { organization } = choices;
    const { type } = organization;
    const [area, width] = useWidth();
    const design = designOf(data, organization);
    const layout = useMemo(() => layoutOf(design, type), [design, type]);
    const settings = layout.settings as PaperSettings;
    const invoice = paperInvoice(data, choices, settings, issued);
    const paper = <IssuedPaper layout={layout} organization={organization} invoice={invoice} />;

    return (
        <div className="rounded-xl bg-[#f1f1f1] p-3 md:p-6">
            <div ref={area} className="flex justify-center">
                {width > 0 && (
                    <div className="shadow-lg ring-1 ring-black/5">
                        <div style={{ zoom: Math.min(1, width / paperSizes[settings.size].width) }}>{paper}</div>
                    </div>
                )}
            </div>
            <Printed title={fileNameOf(invoice, settings)} size={settings.size}>
                {paper}
            </Printed>
        </div>
    );
}
