import { Card, EmptyState } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { DownloadStatement } from '@/components/invoices/download-statement';
import { InvoiceTable } from '@/components/invoices/invoice-table';
import { ListFilters } from '@/components/list-filters';
import { Page } from '@/components/page';
import type { IssuedInvoice } from '@/lib/invoices/issued';
import {
    compareInvoices,
    findInvoices,
    type InvoiceColumn,
    invoiceColumns,
    type InvoiceView,
    type QuarterTab,
    statusOf,
    yearOf,
} from '@/lib/invoices/list';
import type { InvoiceOrganization } from '@/lib/invoices/variables';
import { type ListSort, sortList, useColumns } from '@/lib/lists';

const tabs: { id: QuarterTab; label: string }[] = [
    { id: 'all', label: 'All' },
    { id: '1', label: 'Q1' },
    { id: '2', label: 'Q2' },
    { id: '3', label: 'Q3' },
    { id: '4', label: 'Q4' },
];

const everything: InvoiceView = { tab: 'all', search: '', filters: [] };

interface Props {
    invoices: IssuedInvoice[];
    organization: InvoiceOrganization;
}

export default function Invoices({ invoices, organization }: Props) {
    const [isDownloading, setIsDownloading] = useState(false);
    const paidYears = [...new Set(invoices.filter(({ proforma }) => !proforma).map(yearOf))].sort().reverse();

    return (
        <Page
            heading="Invoices"
            inlineSize="large"
            primaryAction={{ label: 'New proforma', href: '/invoices/create' }}
            secondaryActions={
                paidYears.length > 0
                    ? [{ label: 'Download statement', icon: 'download', onClick: () => setIsDownloading(true) }]
                    : []
            }
        >
            {/* Large pages have room for a scrollbar on the right, which other ones are already next to... */}
            <div className="flex flex-col gap-2 max-md:pt-2 md:pr-3">
                {invoices.length === 0 ? (
                    <Card>
                        <EmptyState heading="No invoices yet">
                            A proforma becomes an invoice once its client pays it. Income that you add gets its invoice
                            here too.
                        </EmptyState>
                    </Card>
                ) : (
                    <InvoiceList invoices={invoices} organization={organization} />
                )}
            </div>
            {paidYears.length > 0 && (
                <DownloadStatement
                    invoices={invoices}
                    organization={organization}
                    years={paidYears}
                    open={isDownloading}
                    onClose={() => setIsDownloading(false)}
                />
            )}
        </Page>
    );
}

function InvoiceList({ invoices, organization }: Props) {
    const [view, setView] = useState(everything);
    const [sort, setSort] = useState<ListSort<InvoiceColumn>>({ key: 'date', direction: 'descending' });
    const [columns, setColumns] = useColumns('invoice-columns', invoiceColumns);

    return (
        <>
            <ListFilters
                name="invoices"
                tabs={tabs}
                filters={[
                    { key: 'year', label: 'Year', options: optionsOf(invoices.map(yearOf)) },
                    {
                        key: 'client',
                        label: 'Client',
                        options: optionsOf(invoices.map(({ customer }) => customer.name)),
                    },
                    { key: 'status', label: 'Status', options: optionsOf(invoices.map(statusOf)) },
                ]}
                view={view}
                onViewChange={(changes) => setView((view) => ({ ...view, ...changes }))}
                sort={sort}
                onSort={setSort}
                columns={columns}
                onColumnsChange={setColumns}
            />
            <InvoiceTable
                invoices={sortList(findInvoices(invoices, view), sort, compareInvoices)}
                organization={organization}
                columns={columns}
                sort={sort}
                onSort={setSort}
                onShowAll={() => setView(everything)}
            />
        </>
    );
}

const optionsOf = (values: string[]) =>
    [...new Set(values)].sort((a, b) => a.localeCompare(b, 'en')).map((value) => ({ value, label: value }));
