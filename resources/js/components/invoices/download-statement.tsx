import { Modal, Select, Text } from '@xco-agency/corex-ui';
import { useState } from 'react';

import type { IssuedInvoice } from '@/lib/invoices/issued';
import { paidIn, saveStatement } from '@/lib/invoices/statement';
import type { InvoiceOrganization } from '@/lib/invoices/variables';

interface Props {
    invoices: IssuedInvoice[];
    organization: InvoiceOrganization;
    /** The years that had a paid invoice, newest first. */
    years: string[];
    open: boolean;
    onClose: () => void;
}

/** Chooses the year of a statement of the invoices, which is saved as a PDF. */
export function DownloadStatement({ invoices, organization, years, open, onClose }: Props) {
    const [year, setYear] = useState(years[0]);
    const [saving, setSaving] = useState(false);
    const [problem, setProblem] = useState<string>();
    const count = paidIn(invoices, year).length;

    async function download() {
        setSaving(true);
        setProblem(undefined);
        try {
            await saveStatement(invoices, organization, year);
            onClose();
        } catch {
            setProblem("The statement couldn't be made. Try again.");
        } finally {
            setSaving(false);
        }
    }

    return (
        <Modal
            heading="Download a statement"
            open={open}
            onClose={onClose}
            primaryAction={{ content: 'Download PDF', loading: saving, onAction: download }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <div className="flex flex-col gap-3">
                <Select
                    label="Year"
                    options={years.map((year) => ({ value: year, label: year }))}
                    value={year}
                    onChange={setYear}
                />
                <Text color="subdued">
                    {count} paid {count === 1 ? 'invoice' : 'invoices'} by date, with the total so far after each one,
                    the total of every quarter, and the total of the year.
                </Text>
                {problem && <Text tone="critical">{problem}</Text>}
            </div>
        </Modal>
    );
}
