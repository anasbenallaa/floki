import { router } from '@inertiajs/react';
import { Modal, Select, Text } from '@xco-agency/corex-ui';
import { useState } from 'react';

interface Props {
    year: number;
    open: boolean;
    onClose: () => void;
}

const periods = [
    { value: 'all', label: 'Whole year' },
    { value: '1', label: 'Q1' },
    { value: '2', label: 'Q2' },
    { value: '3', label: 'Q3' },
    { value: '4', label: 'Q4' },
];

/**
 * Asks for the self-employed invoices of the year, or of one quarter, as one PDF with each invoice on its own page.
 * The PDF is made in the background, and a notification tells when it's ready to download.
 */
export function ExportInvoices({ year, open, onClose }: Props) {
    const [period, setPeriod] = useState('all');
    const [sending, setSending] = useState(false);

    function download() {
        const query = period === 'all' ? '' : `?quarter=${period}`;
        router.post(
            `/income/self-employed/${year}/invoice-export${query}`,
            {},
            {
                preserveScroll: true,
                preserveState: true,
                onStart: () => setSending(true),
                onFinish: () => setSending(false),
                onSuccess: onClose,
            },
        );
    }

    return (
        <Modal
            heading="Export invoices (PDF)"
            open={open}
            onClose={onClose}
            primaryAction={{ content: 'Download PDF', loading: sending, onAction: download }}
            secondaryActions={[{ content: 'Cancel', onAction: onClose }]}
        >
            <div className="flex flex-col gap-3">
                <Select label="Period" options={periods} value={period} onChange={setPeriod} />
                <Text color="subdued">
                    One PDF of {year}, with each invoice on its own page, as it looks when you download it alone.
                    Proformas aren't included. We'll notify you when it's ready to download.
                </Text>
            </div>
        </Modal>
    );
}
