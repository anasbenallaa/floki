import { Card, EmptyState } from '@xco-agency/corex-ui';
import { useState } from 'react';

import { ClientTable } from '@/components/clients/client-table';
import { ListFilters } from '@/components/list-filters';
import { Page } from '@/components/page';
import { type ClientColumn, clientColumns, type ClientView, compareClients, findClients } from '@/lib/client-list';
import { type Client, clientStatuses } from '@/lib/clients';
import { countryName } from '@/lib/countries';
import { type ListSort, sortList, useColumns } from '@/lib/lists';
import { useSaved } from '@/lib/use-saved';

const tabs = [
    { id: 'all', label: 'All' },
    { id: 'individual', label: 'Individuals' },
    { id: 'company', label: 'Companies' },
] satisfies { id: ClientView['tab']; label: string }[];

const everyone: ClientView = { tab: 'all', search: '', filters: [] };

export default function Clients({ clients }: { clients: Client[] }) {
    return (
        <Page heading="Clients" inlineSize="large" primaryAction={{ label: 'New client', href: '/clients/create' }}>
            {/* Large pages have room for a scrollbar on the right, which other ones are already next to... */}
            <div className="flex flex-col gap-2 max-md:pt-2 md:pr-3">
                {clients.length === 0 ? (
                    <Card>
                        <EmptyState heading="No clients yet">
                            Add the people and companies you work for, with the details that their invoices need.
                        </EmptyState>
                    </Card>
                ) : (
                    <ClientList clients={clients} />
                )}
            </div>
        </Page>
    );
}

function ClientList({ clients }: { clients: Client[] }) {
    const [view, setView] = useState(everyone);
    const [sort, setSort] = useState<ListSort<ClientColumn>>({ key: 'client', direction: 'ascending' });
    const [columns, setColumns] = useColumns('client-columns', clientColumns);
    const [hidesArchived, setHidesArchived] = useSaved('archived-clients-hidden', false);

    return (
        <>
            <ListFilters
                name="clients"
                tabs={tabs}
                filters={[
                    {
                        key: 'status',
                        label: 'Status',
                        options: clientStatuses.map(({ value, label }) => ({ value, label })),
                    },
                    { key: 'country', label: 'Country', options: countriesOf(clients) },
                ]}
                toggles={[
                    {
                        key: 'archived',
                        label: 'Hide archived',
                        icon: 'archive',
                        checked: hidesArchived,
                        onChange: setHidesArchived,
                    },
                ]}
                view={view}
                onViewChange={(changes) => setView((view) => ({ ...view, ...changes }))}
                sort={sort}
                onSort={setSort}
                columns={columns}
                onColumnsChange={setColumns}
            />
            <ClientTable
                clients={sortList(findClients(clients, view, hidesArchived), sort, compareClients)}
                columns={columns}
                sort={sort}
                onSort={setSort}
                onShowAll={() => {
                    setView(everyone);
                    setHidesArchived(false);
                }}
            />
        </>
    );
}

function countriesOf(clients: Client[]) {
    return [...new Set(clients.map(({ country }) => country))]
        .map((code) => ({ value: code, label: countryName(code) }))
        .sort((a, b) => a.label.localeCompare(b.label, 'en'));
}
