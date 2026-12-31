import { Modal, Select, Text } from '@xco-agency/corex-ui';
import { type ComponentProps, useRef, useState } from 'react';
import { createPortal, flushSync } from 'react-dom';

import { IssuedPaper } from '@/components/invoices/issued-paper';
import type { PaperSettings } from '@/lib/invoices/blocks';
import { designOf, invoiceData, type IssuedInvoice, layoutOf, paperInvoice } from '@/lib/invoices/issued';
import { savePdfs } from '@/lib/invoices/pdf';
import type { InvoiceOrganization } from '@/lib/invoices/variables';

interface Props {
    year: number;
    open: boolean;
    onClose: () => void;
}

interface Export {
    invoices: IssuedInvoice[];
    organization: InvoiceOrganization | null;
    filename: string;
}

type Shown = ComponentProps<typeof IssuedPaper>;

const periods = [
    { value: 'all', label: 'Whole year' },
    { value: '1', label: 'Q1' },
    { value: '2', label: 'Q2' },
    { value: '3', label: 'Q3' },
    { value: '4', label: 'Q4' },
];

/** Draws an invoice the way its own download does. */
function shownOf(issued: IssuedInvoice, organization: InvoiceOrganization): Shown {
    const data = invoiceData(issued);
    const layout = layoutOf(designOf(data, organization), organization.type);
    const settings = layout.settings as PaperSettings;

    return { layout, organization, invoice: paperInvoice(data, { organization, clients: [] }, settings, issued) };
}

/** Saves the self-employed invoices of the year, or of one quarter, as one PDF with each invoice on its own page. */
export function ExportInvoices({ year, open, onClose }: Props) {
    const papers = useRef<HTMLDivElement>(null);
    const [period, setPeriod] = useState('all');
    const [saving, setSaving] = useState(false);
    const [problem, setProblem] = useState<string>();
    const [shown, setShown] = useState<Shown[]>();

    async function download() {
        setSaving(true);
        setProblem(undefined);

        try {
            const query = period === 'all' ? '' : `?quarter=${period}`;
            const response = await fetch(`/income/self-employed/${year}/invoice-export${query}`, {
                headers: { Accept: 'application/json' },
            });
            if (!response.ok) throw new Error(String(response.status));

            const { invoices, organization, filename } = (await response.json()) as Export;
            if (invoices.length === 0 || !organization) {
                setProblem(
                    period === 'all'
                        ? `There are no invoices in ${year}. Proformas aren't exported.`
                        : `There are no invoices in Q${period} ${year}. Proformas aren't exported.`,
                );
                return;
            }

            flushSync(() => setShown(invoices.map((invoice) => shownOf(invoice, organization))));

            try {
                await savePdfs(Array.from(papers.current!.children) as HTMLElement[], filename);
                onClose();
            } finally {
                setShown(undefined);
            }
        } catch {
            setProblem("The PDF couldn't be made. Try again.");
        } finally {
            setSaving(false);
        }
    }

    return (
        <>
            <Modal
                heading="Export invoices (PDF)"
                open={open}
                onClose={onClose}
                primaryAction={{ content: 'Download PDF', loading: saving, onAction: download }}
                secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
            >
                <div className="flex flex-col gap-3">
                    <Select
                        label="Period"
                        options={periods}
                        value={period}
                        onChange={(value) => {
                            setPeriod(value);
                            setProblem(undefined);
                        }}
                    />
                    <Text color="subdued">
                        One PDF of {year}, with each invoice on its own page, as it looks when you download it alone.
                        Proformas aren't included.
                    </Text>
                    {problem && <Text tone="critical">{problem}</Text>}
                </div>
            </Modal>
            {shown &&
                createPortal(
                    <div ref={papers} inert className="fixed top-0 left-full flex flex-col items-start">
                        {shown.map((paper, index) => (
                            <div key={index}>
                                <IssuedPaper {...paper} />
                            </div>
                        ))}
                    </div>,
                    document.body,
                )}
        </>
    );
}
