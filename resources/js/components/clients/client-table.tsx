import { router } from '@inertiajs/react';
import { Avatar, Badge, EmptyState, IndexTable, Link, useIndexResourceState } from '@xco-agency/corex-ui';
import type { ComponentProps, ReactNode } from 'react';

import type { ClientColumn } from '@/lib/client-list';
import { type Client, type ClientStatus, clientStatuses, clientTypes } from '@/lib/clients';
import { countryName } from '@/lib/countries';
import { initials } from '@/lib/initials';
import { type ListColumn, type ListSort, tableColumns } from '@/lib/lists';

/** The rows that stand out. */
const rowTones: Partial<Record<ClientStatus, ComponentProps<typeof IndexTable.Row>['tone']>> = {
    flagged: 'critical',
    inactive: 'warning',
};

interface Props {
    clients: Client[];
    columns: ListColumn<ClientColumn>[];
    sort: ListSort<ClientColumn>;
    onSort: (sort: ListSort<ClientColumn>) => void;
    onShowAll: () => void;
}

export function ClientTable({ clients, columns, sort, onSort, onShowAll }: Props) {
    const { selectedResources, handleSelectionChange, clearSelection } = useIndexResourceState(clients);
    const visible = columns.filter((column) => column.visible);
    // Clients that a filter hides stay selected, but nothing should happen to them unseen...
    const selected = clients.filter(({ id }) => selectedResources.includes(String(id)));

    function setStatus(status: ClientStatus) {
        router.patch(
            '/clients/statuses',
            { clients: selected.map(({ id }) => id), status },
            { preserveScroll: true, onSuccess: clearSelection },
        );
    }

    return (
        <IndexTable
            resourceName={{ singular: 'client', plural: 'clients' }}
            // Right under the 52px header of the page, as Corex leaves 2px between them...
            stickyHeader={50}
            {...tableColumns(visible, sort, onSort)}
            itemCount={clients.length}
            selectedItemsCount={selected.length}
            onSelectionChange={handleSelectionChange}
            promotedBulkActions={[
                { content: 'Set as active', onAction: () => setStatus('active') },
                { content: 'Set as red flag', onAction: () => setStatus('flagged') },
            ]}
            bulkActions={[
                { content: 'Set as inactive', onAction: () => setStatus('inactive') },
                { content: 'Archive', onAction: () => setStatus('archived') },
            ]}
            emptyState={
                <EmptyState
                    heading="No clients found"
                    icon="search"
                    action={{ content: 'Show all clients', onAction: onShowAll }}
                >
                    Try another name, city or number, or change the filters.
                </EmptyState>
            }
        >
            {clients.map((client) => (
                <IndexTable.Row
                    key={client.id}
                    id={String(client.id)}
                    selected={selected.includes(client)}
                    tone={rowTones[client.status]}
                    onClick={() => router.visit(`/clients/${client.id}`)}
                >
                    {visible.map(({ key }) => (
                        <IndexTable.Cell key={key} sticky={key === 'client' ? 'left' : undefined}>
                            {cells[key](client)}
                        </IndexTable.Cell>
                    ))}
                </IndexTable.Row>
            ))}
        </IndexTable>
    );
}

const cells: Record<ClientColumn, (client: Client) => ReactNode> = {
    client: ({ id, name }) => (
        <div className="flex items-center gap-3">
            <div className="flex shrink-0">
                <Avatar name={name} initials={initials(name)} size="base" />
            </div>
            <Link href={`/clients/${id}`}>
                <span className="font-semibold text-neutral-950">{name}</span>
            </Link>
        </div>
    ),
    status: ({ status }) => {
        const { label, tone } = clientStatuses.find(({ value }) => value === status)!;

        return <Badge tone={tone}>{label}</Badge>;
    },
    type: ({ type }) => clientTypes.find(({ value }) => value === type)!.label,
    country: ({ country }) => countryName(country),
    email: ({ email }) => email,
    phone: ({ phone }) => phone,
    city: ({ city }) => city,
    added: ({ created_at }) => new Date(created_at).toLocaleDateString('en-US', { dateStyle: 'medium' }),
};
