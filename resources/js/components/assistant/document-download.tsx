import { router } from '@inertiajs/react';
import { Button } from '@xco-agency/corex-ui';
import { type RefObject, useRef, useState } from 'react';
import { createPortal, flushSync } from 'react-dom';

import {
    canDownloadElectricityReceipt,
    ElectricityPrintedReceipt,
    receiptFileName,
    receiptFromStatement,
} from '@/components/electricity/printed-receipt';
import { IssuedPaper } from '@/components/invoices/issued-paper';
import type { FlokiDocument } from '@/lib/assistant-documents';
import type { ElectricityStatement } from '@/lib/electricity';
import type { PaperSettings } from '@/lib/invoices/blocks';
import { designOf, fileNameOf, invoiceData, type IssuedInvoice, layoutOf, paperInvoice } from '@/lib/invoices/issued';
import type { Layout } from '@/lib/invoices/layout';
import { savePdf } from '@/lib/invoices/pdf';
import type { InvoiceOrganization } from '@/lib/invoices/variables';

/** Reads the props of one of Floki's pages, which the page carries as JSON. */
async function pageProps<T>(path: string): Promise<T> {
    const response = await fetch(path, { credentials: 'same-origin', headers: { Accept: 'text/html' } });
    if (response.status === 404) throw new Error("It couldn't be found");
    if (!response.ok || new URL(response.url).pathname !== path) throw new Error("It couldn't be loaded");

    const html = new DOMParser().parseFromString(await response.text(), 'text/html');
    const page = html.querySelector('script[data-page][type="application/json"]')?.textContent;
    if (!page) throw new Error("It couldn't be loaded");

    return (JSON.parse(page) as { props: T }).props;
}

/** Saves a stored file, such as a document or a declaration paper, with the name the server gives it. */
async function saveFile(path: string) {
    const response = await fetch(path, { credentials: 'same-origin' });
    if (!response.ok || new URL(response.url).pathname !== path) throw new Error("The file couldn't be loaded");

    const disposition = response.headers.get('Content-Disposition') ?? '';
    const encoded = disposition.match(/filename\*=(?:UTF-8'')?([^;]+)/i)?.[1];
    const plain = disposition.match(/filename="?([^";]+)"?/i)?.[1];
    const name = encoded ? decodeURIComponent(encoded) : (plain ?? path.split('/').pop() ?? 'document');

    const url = URL.createObjectURL(await response.blob());
    const link = Object.assign(document.createElement('a'), { href: url, download: name });
    document.body.append(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 10_000);
}

type Paper =
    | { kind: 'invoice'; layout: Layout; organization: InvoiceOrganization; invoice: ReturnType<typeof paperInvoice> }
    | { kind: 'receipt'; statement: ElectricityStatement; accountName: string };

const labels: Record<FlokiDocument['kind'], string> = {
    invoice: 'Download invoice',
    receipt: 'Download receipt',
    file: 'Download document',
};

/** A button in an answer of Floki AI that downloads the document the answer links to. */
export function DocumentDownload({ document: target }: { document: FlokiDocument }) {
    const paper = useRef<HTMLDivElement>(null);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState<string>();
    const [shown, setShown] = useState<Paper>();

    const label = target.kind === 'file' ? target.label : labels[target.kind];

    /** Draws the paper off screen, saves it as a PDF, and takes it away again. */
    async function save(next: Paper, name: string) {
        flushSync(() => setShown(next));
        try {
            await savePdf(paper.current!, name);
        } finally {
            setShown(undefined);
        }
    }

    async function download() {
        if (busy) return;
        setBusy(true);
        setError(undefined);

        try {
            if (target.kind === 'file') {
                await saveFile(target.path);
            } else if (target.kind === 'invoice') {
                const { invoice: issued, organization } = await pageProps<{
                    invoice: IssuedInvoice;
                    organization: InvoiceOrganization;
                }>(target.path);
                const data = invoiceData(issued);
                const layout = layoutOf(designOf(data, organization), organization.type);
                const settings = layout.settings as PaperSettings;
                const invoice = paperInvoice(data, { organization, clients: [] }, settings, issued);

                await save({ kind: 'invoice', layout, organization, invoice }, fileNameOf(invoice, settings));
            } else {
                const { statement, accountName } = await pageProps<{
                    statement: ElectricityStatement | null;
                    accountName: string;
                }>(target.path);
                if (!statement || !canDownloadElectricityReceipt(statement)) {
                    throw new Error("The receipt isn't confirmed yet");
                }

                await save({ kind: 'receipt', statement, accountName }, receiptFileName(statement.reference));
            }
        } catch (problem) {
            const message = problem instanceof Error ? problem.message : "The PDF couldn't be made";
            setError(message);
            router.flash('toast', message);
        } finally {
            setBusy(false);
        }
    }

    return (
        <span className="my-1 inline-flex max-w-full flex-col items-start gap-1 align-middle">
            <Button variant="secondary" icon="download" loading={busy} onClick={download}>
                {label}
            </Button>
            {error && (
                <span role="alert" className="text-xs text-red-700">
                    {error}
                </span>
            )}
            {shown && createPortal(<Offscreen paper={paper} shown={shown} />, document.body)}
        </span>
    );
}

function Offscreen({ paper, shown }: { paper: RefObject<HTMLDivElement | null>; shown: Paper }) {
    if (shown.kind === 'invoice') {
        return (
            <div ref={paper} inert className="fixed top-0 left-full">
                <IssuedPaper layout={shown.layout} organization={shown.organization} invoice={shown.invoice} />
            </div>
        );
    }

    return (
        <div inert className="fixed top-0 left-full w-fit">
            <ElectricityPrintedReceipt ref={paper} {...receiptFromStatement(shown.statement, shown.accountName)} />
        </div>
    );
}
