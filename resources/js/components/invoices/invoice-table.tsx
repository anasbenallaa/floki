import { router } from '@inertiajs/react';
import { Badge, EmptyState, IndexTable, Link } from '@xco-agency/corex-ui';
import type { ReactNode } from 'react';

import { DownloadInvoice } from '@/components/invoices/download-invoice';
import { formatDate } from '@/lib/dates';
import { currencyOfInvoice, quarterOf } from '@/lib/income';
import type { IssuedInvoice } from '@/lib/invoices/issued';
import { descriptionOf, type InvoiceColumn, statusOf, yearOf } from '@/lib/invoices/list';
import type { InvoiceOrganization } from '@/lib/invoices/variables';
import { type ListColumn, type ListSort, tableColumns } from '@/lib/lists';
import { formatMoney, sum } from '@/lib/money';

interface Props {
    invoices: IssuedInvoice[];
    organization: InvoiceOrganization;
    columns: ListColumn<InvoiceColumn>[];
    sort: ListSort<InvoiceColumn>;
    onSort: (sort: ListSort<InvoiceColumn>) => void;
    onShowAll: () => void;
}

export function InvoiceTable({ invoices, organization, columns, sort, onSort, onShowAll }: Props) {
    const visible = columns.filter((column) => column.visible);
    const { headings, ...sorting } = tableColumns(visible, sort, onSort);
    const count = `${invoices.length} ${invoices.length === 1 ? 'invoice' : 'invoices'}`;

    return (
        <IndexTable
            resourceName={{ singular: 'invoice', plural: 'invoices' }}
            selectable={false}
            // Right under the 52px header of the page, as Corex leaves 2px between them...
            stickyHeader={50}
            {...sorting}
            headings={[
                ...headings,
                { id: 'download', title: 'Download', hidden: true, width: '52px', sticky: 'right' },
            ]}
            itemCount={invoices.length}
            footerContent={`${count}, ${totalsOf(invoices)}`}
            emptyState={
                <EmptyState
                    heading="No invoices found"
                    icon="search"
                    action={{ content: 'Show all invoices', onAction: onShowAll }}
                >
                    Try another number, client or date, or change the filters.
                </EmptyState>
            }
        >
            {invoices.map((invoice) => (
                <IndexTable.Row
                    key={invoice.id}
                    id={String(invoice.id)}
                    onClick={() => router.visit(`/invoices/${invoice.id}`)}
                >
                    {visible.map(({ key, format }) => (
                        <IndexTable.Cell key={key} format={format} sticky={key === 'number' ? 'left' : undefined}>
                            {cells[key](invoice)}
                        </IndexTable.Cell>
                    ))}
                    <IndexTable.Cell sticky="right">
                        {/* The row opens the invoice instead... */}
                        <span onClick={(event) => event.stopPropagation()}>
                            <DownloadInvoice invoice={invoice} organization={organization} />
                        </span>
                    </IndexTable.Cell>
                </IndexTable.Row>
            ))}
        </IndexTable>
    );
}

const cells: Record<InvoiceColumn, (invoice: IssuedInvoice) => ReactNode> = {
    number: ({ id, number }) => (
        <Link href={`/invoices/${id}`}>
            <span className="font-semibold text-neutral-950">{number}</span>
        </Link>
    ),
    client: ({ customer }) => customer.name,
    status: (invoice) => <Badge tone={invoice.proforma ? 'attention' : 'success'}>{statusOf(invoice)}</Badge>,
    date: ({ issued_on }) => formatDate(issued_on),
    quarter: (invoice) => `Q${quarterOf(invoice.issued_on)} ${yearOf(invoice)}`,
    // Without a width of its own, it doesn't make every column wider. Corex lets spans wrap...
    description: (invoice) => (
        <div title={descriptionOf(invoice)} className="min-w-0 flex-1 truncate [contain:inline-size]">
            {descriptionOf(invoice)}
        </div>
    ),
    amount: (invoice) => formatMoney(invoice.total, currencyOfInvoice(invoice)),
};

/** The total of each currency, as euros aren't added to dirhams. */
function totalsOf(invoices: IssuedInvoice[]) {
    const currencies = [...new Set(invoices.map((invoice) => currencyOfInvoice(invoice)))];

    return currencies
        .map((currency) =>
            formatMoney(
                sum(invoices.filter((invoice) => currencyOfInvoice(invoice) === currency).map(({ total }) => total)),
                currency,
            ),
        )
        .join(' + ');
}
